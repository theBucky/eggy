package install_test

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/apptest"
	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/feeds"
	"github.com/theBucky/eggy/internal/apps/install"
	"github.com/theBucky/eggy/internal/apps/verify"
	"github.com/theBucky/eggy/internal/testutil"
)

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

func installedApp(t *testing.T) bundle.Bundle {
	t.Helper()
	path := filepath.Join(appstest.ScratchHome(t), "Installed.app")
	appstest.Sample.Make(t, path)

	installed, err := bundle.Read(path)
	testutil.Must(t, err)

	return installed
}

func stage(t *testing.T, app bundle.Bundle, folder string, archives ...string) (*install.Staged, error) {
	t.Helper()

	files := http.FileServer(http.Dir(folder))
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.URL.Path[1:])
		files.ServeHTTP(w, r)
	}))

	var updates []feeds.Update
	for _, archive := range archives {
		updates = append(updates, feeds.Update{
			Release: feeds.Release{URL: server.URL + "/" + archive},
			Verify: func(ctx context.Context, _, replacement string) error {
				return verify.Signer(ctx, app.Path, replacement)
			},
		})
	}

	var percents []int
	var attempts int
	staged, err := install.Stage(t.Context(), app, updates, install.Progress{
		Downloading: func(percent *int) {
			if percent == nil {
				t.Error("archive of known size has no progress")
				return
			}
			percents = append(percents, *percent)
		},
		Installing: func() {
			attempts++
			if len(percents) < 2 || percents[0] != 0 || percents[len(percents)-1] != 100 || !slices.IsSorted(percents) {
				t.Errorf("download %d: progress %v, want 0 through 100", attempts, percents)
			}
			percents = nil
		},
	})
	server.Close()
	if !slices.Equal(requests, archives) || attempts != len(archives) {
		t.Errorf("requested %q, unpacked %d; want %q in order", requests, attempts, archives)
	}
	if staged != nil {
		t.Cleanup(staged.Discard)
	}
	if (err == nil) != (staged != nil) {
		t.Fatalf("stage returned %+v, %v", staged, err)
	}
	appstest.ExpectInstalled(t, app.Path, app.Version)

	return staged, err
}

func TestStageRefusesALinkToTheInstalledApp(t *testing.T) {
	app := installedApp(t)
	release, folder := t.TempDir(), t.TempDir()
	testutil.Must(t, os.Symlink(app.Path, filepath.Join(release, "Renamed.app")))
	appstest.Zip(t, release, filepath.Join(folder, "release.zip"))

	_, err := stage(t, app, folder, "release.zip")
	if err == nil || err.Error() != "The download holds no app with the identifier com.example.sample." {
		t.Fatalf("got %v", err)
	}
}

func TestStageFallsBackToTheNextUpdate(t *testing.T) {
	folder := t.TempDir()
	testutil.Must(t, os.WriteFile(filepath.Join(folder, "corrupt.delta"), []byte("spk!\x05\x00corrupt"), 0o644))
	appstest.Zip(t, makeRelease(t), filepath.Join(folder, "release.zip"))

	_, err := stage(t, installedApp(t), folder, "corrupt.delta", "release.zip")
	testutil.Must(t, err)
	left, err := os.ReadDir(os.TempDir())
	testutil.Must(t, err)
	if len(left) != 1 {
		t.Fatalf("staged %v, want only the full release", left)
	}
}

func TestSwapKeepsTheAppWhenTheReleaseIsGone(t *testing.T) {
	folder := t.TempDir()
	appstest.Zip(t, makeRelease(t), filepath.Join(folder, "release.zip"))

	apptest.Reset()
	app := installedApp(t)
	staged, err := stage(t, app, folder, "release.zip")
	testutil.Must(t, err)
	staged.Discard()

	if _, err := staged.Swap(t.Context()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got %v", err)
	}

	appstest.ExpectInstalled(t, app.Path, app.Version)

	if trashed := apptest.Trashed(); len(trashed) > 0 {
		t.Fatalf("trashed %q", trashed)
	}
}
