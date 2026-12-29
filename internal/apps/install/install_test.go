package install_test

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/apptest"
	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/feeds"
	"github.com/theBucky/eggy/internal/apps/install"
	"github.com/theBucky/eggy/internal/apps/verify"
)

// The Trash needs a running app.
func TestMain(m *testing.M) {
	os.Exit(apptest.Run(m))
}

func makeRelease(t *testing.T) string {
	t.Helper()

	folder := t.TempDir()
	appstest.App{ID: "com.example.helper", Version: "2.0.0"}.Make(t, filepath.Join(folder, "Helper.app"))
	appstest.App{ID: appstest.Sample.ID, Version: "2.0.0"}.Make(t, filepath.Join(folder, "Renamed.app"))

	return folder
}

func stage(t *testing.T, folder string, archives ...string) (string, *install.Staged, error) {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())

	path := filepath.Join(t.TempDir(), "Installed.app")
	appstest.Sample.Make(t, path)

	installed, err := bundle.Read(path)
	appstest.Must(t, err)

	server := httptest.NewServer(http.FileServer(http.Dir(folder)))
	defer server.Close()

	var updates []feeds.Update
	for _, archive := range archives {
		updates = append(updates, feeds.Update{
			Release: feeds.Release{URL: server.URL + "/" + archive},
			Verify: func(ctx context.Context, _, replacement string) error {
				return verify.Signer(ctx, path, replacement)
			},
		})
	}

	staged, err := install.Stage(t.Context(), installed, updates, install.Progress{Downloading: func(*int) {}, Installing: func() {}})

	t.Cleanup(func() {
		if staged != nil {
			staged.Discard()
		}

		left, err := os.ReadDir(os.TempDir())
		appstest.Must(t, err)

		if len(left) > 0 {
			t.Fatalf("left %v behind", left)
		}

		mounts, err := exec.Command("/sbin/mount").Output()
		appstest.Must(t, err)

		if strings.Contains(string(mounts), os.TempDir()) {
			t.Fatalf("left an image attached:\n%s", mounts)
		}
	})

	return path, staged, err
}

func TestStageTakesTheInstalledAppOutOfTheArchive(t *testing.T) {
	release := makeRelease(t)
	folder := t.TempDir()
	image, crx := filepath.Join(folder, "release.dmg"), filepath.Join(folder, "release.crx3")

	appstest.Zip(t, release, filepath.Join(folder, "release.zip"))
	appstest.DiskImage(t, release, image)

	// Google's updater wraps the image in a zip behind a signed header.
	wrapped := t.TempDir()
	appstest.Must(t, os.Link(image, filepath.Join(wrapped, "release.dmg")))
	appstest.Zip(t, wrapped, crx)

	content, err := os.ReadFile(crx)
	appstest.Must(t, err)
	appstest.Must(t, os.WriteFile(crx, append([]byte("Cr24\x03\x00\x00\x00\x04\x00\x00\x00sign"), content...), 0o644))

	for _, archive := range []string{"release.zip", "release.dmg", "release.crx3"} {
		t.Run(archive, func(t *testing.T) {
			_, _, err := stage(t, folder, archive)
			appstest.Must(t, err)
		})
	}
}

func TestStageRefusesAnArchiveWithoutTheInstalledApp(t *testing.T) {
	release := makeRelease(t)
	folder := t.TempDir()
	// The signature of an app behind a link says nothing about what the link points to later.
	elsewhere := filepath.Join(t.TempDir(), "Renamed.app")
	appstest.Must(t, os.Rename(filepath.Join(release, "Renamed.app"), elsewhere))
	appstest.Must(t, os.Symlink(elsewhere, filepath.Join(release, "Renamed.app")))
	appstest.Zip(t, release, filepath.Join(folder, "release.zip"))
	appstest.DiskImage(t, release, filepath.Join(folder, "release.dmg"))

	for _, archive := range []string{"release.zip", "release.dmg"} {
		t.Run(archive, func(t *testing.T) {
			_, _, err := stage(t, folder, archive)
			if err == nil || err.Error() != "The download holds no app with the identifier com.example.sample." {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestStageFallsBackToTheNextUpdate(t *testing.T) {
	folder := t.TempDir()
	appstest.Must(t, os.WriteFile(filepath.Join(folder, "corrupt.delta"), []byte("spk!\x05\x00corrupt"), 0o644))
	appstest.Zip(t, makeRelease(t), filepath.Join(folder, "release.zip"))

	_, _, err := stage(t, folder, "corrupt.delta", "release.zip")
	appstest.Must(t, err)
}

func TestSwapKeepsTheAppWhenTheReleaseIsGone(t *testing.T) {
	folder := t.TempDir()
	appstest.Zip(t, makeRelease(t), filepath.Join(folder, "release.zip"))

	app, staged, err := stage(t, folder, "release.zip")
	appstest.Must(t, err)
	appstest.Must(t, os.RemoveAll(os.TempDir()))
	appstest.Must(t, os.Mkdir(os.TempDir(), 0o700))

	if _, err := staged.Swap(t.Context()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got %v", err)
	}

	appstest.ExpectVersion(t, app, "1.0.0")
	appstest.ExpectAlone(t, app)

	if trashed := apptest.Trashed(); len(trashed) > 0 {
		t.Fatalf("trashed %q", trashed)
	}
}
