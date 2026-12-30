package apps_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/theBucky/eggy/internal/apps"
	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/testutil"
)

func TestMain(m *testing.M) {
	os.Exit(apptest.Run(m))
}

func upgrade(ctx context.Context, service *apps.Service, path string) (*apps.Installed, error) {
	return service.Upgrade(ctx, path, &mygo.Channel[apps.Progress]{})
}

type upgradeResult struct {
	installed *apps.Installed
	err       error
}

func startUpgrade(ctx context.Context, service *apps.Service, path string) <-chan upgradeResult {
	done := make(chan upgradeResult, 1)
	go func() {
		installed, err := upgrade(ctx, service, path)
		done <- upgradeResult{installed, err}
	}()
	return done
}

func TestUpgradeRejectsUntrustedReleasesBeforeReplacingTheApp(t *testing.T) {
	const stranger = "The update isn't signed by the app's developer."

	release, altered := appstest.Release(t, ""), appstest.Release(t, "", "payload")

	certified := appstest.Sample
	certified.Requirement = fmt.Sprintf("identifier %q and anchor apple generic", certified.ID)

	forged := appstest.Sample.Sparkle(release, "")
	forged.Signed = []byte("another release")
	unsigned := appstest.Sample.Sparkle(release, "")
	unsigned.Signed = nil

	for _, test := range []struct {
		name    string
		install func(testing.TB, string) string
		message string
	}{
		{"signature of another release", forged.Install, "The update's signature doesn't match the app's key."},
		{"no signature", unsigned.Install, "The update is unsigned, but the app expects a signature."},
		{
			"checksum of another release",
			appstest.Electron{App: appstest.Sample, Zip: release, Summed: []byte("another release")}.Install,
			"The download doesn't match the update's checksum.",
		},
		{"another developer", appstest.Electron{App: certified, Zip: release, Summed: release}.Install, stranger},
		{"altered after signing", appstest.Electron{App: appstest.Sample, Zip: altered, Summed: altered}.Install, stranger},
	} {
		t.Run(test.name, func(t *testing.T) {
			apptest.Reset()
			app := test.install(t, appstest.ScratchHome(t))

			var service apps.Service
			release, err := service.Check(t.Context(), app)
			testutil.Must(t, err)
			if release == nil || release.Version != "2.0.0" || release.Build != "2.0.0" {
				t.Fatalf("expected upgrade to 2.0.0 before verification, got %+v", release)
			}
			if installed, err := upgrade(t.Context(), &service, app); installed != nil || err == nil || err.Error() != test.message {
				t.Fatalf("got %+v, %v; want rejection %q", installed, err, test.message)
			}

			appstest.ExpectInstalled(t, app, "1.0.0")
			if paths := apptest.Trashed(); len(paths) > 0 {
				t.Fatalf("untrusted release trashed %q", paths)
			}
		})
	}
}

func TestUpgradeStopsDownloadingWhenItsPageGoesAway(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	download := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		w.Write([]byte("half"))
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Error(err)
		}
		cancel()

		select {
		case <-r.Context().Done():
		case <-time.After(10 * time.Second):
			t.Error("download still connected after cancellation")
		}
	})
	app := appstest.Sparkle{App: appstest.Sample, Archive: download}.Install(t, appstest.ScratchHome(t))

	if _, err := upgrade(ctx, &apps.Service{}, app); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}

	appstest.ExpectInstalled(t, app, "1.0.0")
}

func TestDiscardWaitingRemovesTheStagedRelease(t *testing.T) {
	release := appstest.Release(t, "")
	downloading := make(chan struct{})

	download := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(downloading)
		w.Write(release)
	})
	app := appstest.Sparkle{App: appstest.Sleeper, Signed: release, Archive: download}.Install(t, appstest.ScratchHome(t))
	appstest.Launch(t, app)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var service apps.Service
	done := startUpgrade(ctx, &service, app)

	select {
	case <-downloading:
	case result := <-done:
		t.Fatalf("upgrade ended before staging: %v", result.err)
	case <-time.After(10 * time.Second):
		t.Fatal("download never started")
	}

	testutil.Poll(t, func() error {
		apps.DiscardWaiting(&service)
		return appstest.NothingStaged()
	})

	cancel()
	result := testutil.Await(t, done)
	if result.installed != nil || !errors.Is(result.err, context.Canceled) {
		t.Fatalf("upgrade returned %+v, %v; want cancellation", result.installed, result.err)
	}
	appstest.ExpectInstalled(t, app, "1.0.0")
}
