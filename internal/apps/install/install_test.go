package install_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/feeds"
	"github.com/theBucky/eggy/internal/apps/install"
	"github.com/theBucky/eggy/internal/apps/verify"
)

func must(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

// makeRelease puts the release of the sample beside another app, under a name of its own.
func makeRelease(t *testing.T) string {
	t.Helper()

	folder := t.TempDir()
	appstest.App{ID: "com.example.helper", Version: "2.0"}.Make(t, filepath.Join(folder, "Helper.app"))
	appstest.App{ID: "com.example.sample", Version: "2.0"}.Make(t, filepath.Join(folder, "Renamed.app"))

	return folder
}

// stage offers the archives of a folder in turn and returns the version of the app it unpacked.
func stage(t *testing.T, folder string, archives ...string) (string, error) {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())

	path := filepath.Join(t.TempDir(), "Installed.app")
	appstest.App{ID: "com.example.sample", Version: "1.0"}.Make(t, path)

	installed, err := bundle.Read(path)
	must(t, err)

	server := httptest.NewServer(http.FileServer(http.Dir(folder)))
	defer server.Close()

	var version string

	verifySigner := func(ctx context.Context, _, replacement string) error {
		release, err := bundle.Read(replacement)
		must(t, err)
		version = release.Version

		return verify.Signer(ctx, path, replacement)
	}

	var updates []feeds.Update
	for _, archive := range archives {
		updates = append(updates, feeds.Update{Release: feeds.Release{URL: server.URL + "/" + archive}, Verify: verifySigner})
	}

	staged, err := install.Stage(t.Context(), installed, updates, install.Progress{Downloading: func(*int) {}, Installing: func() {}})
	if err == nil {
		staged.Discard()
	}

	left, readErr := os.ReadDir(os.TempDir())
	must(t, readErr)

	if len(left) > 0 {
		t.Fatalf("left %v behind", left)
	}

	mounts, mountErr := exec.Command("/sbin/mount").Output()
	must(t, mountErr)

	if strings.Contains(string(mounts), os.TempDir()) {
		t.Fatalf("left an image attached:\n%s", mounts)
	}

	return version, err
}

func TestStageTakesTheInstalledAppOutOfTheArchive(t *testing.T) {
	release := makeRelease(t)
	folder := t.TempDir()
	image, crx := filepath.Join(folder, "release.dmg"), filepath.Join(folder, "release.crx3")

	appstest.Zip(t, release, filepath.Join(folder, "release.zip"))
	appstest.DiskImage(t, release, image)

	// Google's updater wraps the image in a zip behind a signed header.
	wrapped := t.TempDir()
	must(t, os.Link(image, filepath.Join(wrapped, "release.dmg")))
	appstest.Zip(t, wrapped, crx)

	content, err := os.ReadFile(crx)
	must(t, err)
	must(t, os.WriteFile(crx, append([]byte("Cr24\x03\x00\x00\x00\x04\x00\x00\x00sign"), content...), 0o644))

	for _, archive := range []string{"release.zip", "release.dmg", "release.crx3"} {
		t.Run(archive, func(t *testing.T) {
			if version, err := stage(t, folder, archive); err != nil || version != "2.0" {
				t.Fatalf("got %q, %v", version, err)
			}
		})
	}
}

func TestStageRefusesAnArchiveWithoutTheInstalledApp(t *testing.T) {
	release := makeRelease(t)
	folder := t.TempDir()
	// The signature of an app behind a link says nothing about what the link points to later.
	elsewhere := filepath.Join(t.TempDir(), "Renamed.app")
	must(t, os.Rename(filepath.Join(release, "Renamed.app"), elsewhere))
	must(t, os.Symlink(elsewhere, filepath.Join(release, "Renamed.app")))
	appstest.Zip(t, release, filepath.Join(folder, "release.zip"))
	appstest.DiskImage(t, release, filepath.Join(folder, "release.dmg"))

	for _, archive := range []string{"release.zip", "release.dmg"} {
		t.Run(archive, func(t *testing.T) {
			_, err := stage(t, folder, archive)
			if err == nil || err.Error() != "The download holds no app with the identifier com.example.sample." {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestStageFallsBackToTheNextUpdate(t *testing.T) {
	folder := t.TempDir()
	must(t, os.WriteFile(filepath.Join(folder, "corrupt.delta"), []byte("spk!\x05\x00corrupt"), 0o644))
	appstest.Zip(t, makeRelease(t), filepath.Join(folder, "release.zip"))

	if version, err := stage(t, folder, "corrupt.delta", "release.zip"); err != nil || version != "2.0" {
		t.Fatalf("got %q, %v", version, err)
	}
}
