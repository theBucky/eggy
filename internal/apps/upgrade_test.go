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
	"github.com/theBucky/eggy/internal/apps"
	"github.com/theBucky/eggy/internal/apps/appstest"
)

func nothingStaged() error {
	if entries, err := os.ReadDir(os.TempDir()); err != nil || len(entries) > 0 {
		return fmt.Errorf("staged work is left behind: %v, %v", entries, err)
	}

	return nil
}

func expect(t *testing.T, app, version string) {
	t.Helper()
	appstest.ExpectVersion(t, app, version)
	appstest.ExpectAlone(t, app)
	appstest.Must(t, nothingStaged())
}

func upgrade(ctx context.Context, service *apps.Service, path string) (*apps.Installed, error) {
	return service.Upgrade(ctx, path, &mygo.Channel[apps.Progress]{})
}

func TestUpgradeRefusesAReleaseItCannotTrust(t *testing.T) {
	const stranger = "The update isn't signed by the app's developer."

	release, altered := appstest.Release(t, ""), appstest.Release(t, "", "payload")

	certified := appstest.Sample
	certified.Requirement = fmt.Sprintf("identifier %q and anchor apple generic", certified.ID)

	for _, test := range []struct {
		name string
		app  interface {
			Install(testing.TB, string) string
		}
		message string
	}{
		{"signature of another release", appstest.Sparkle{App: appstest.Sample, Archive: appstest.Content(release), Signed: []byte("another release")}, "The update's signature doesn't match the app's key."},
		{"no signature", appstest.Sparkle{App: appstest.Sample, Archive: appstest.Content(release)}, "The update is unsigned, but the app expects a signature."},
		{"checksum of another release", appstest.Electron{App: appstest.Sample, Zip: release, Summed: []byte("another release")}, "The download doesn't match the update's checksum."},
		{"another developer", appstest.Electron{App: certified, Zip: release, Summed: release}, stranger},
		{"altered after signing", appstest.Electron{App: appstest.Sample, Zip: altered, Summed: altered}, stranger},
	} {
		t.Run(test.name, func(t *testing.T) {
			app := test.app.Install(t, appstest.MakeHome(t))

			if _, err := upgrade(t.Context(), &apps.Service{}, app); err == nil || err.Error() != test.message {
				t.Fatalf("got %v, want %q", err, test.message)
			}

			expect(t, app, "1.0.0")
		})
	}
}

func TestUpgradeStopsDownloadingWhenItsPageGoesAway(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())

	app := appstest.Sparkle{App: appstest.Sample, Archive: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		w.Write([]byte("half"))
		w.(http.Flusher).Flush()
		cancel()

		select {
		case <-r.Context().Done():
		case <-time.After(10 * time.Second):
		}
	})}.Install(t, appstest.MakeHome(t))

	if _, err := upgrade(ctx, &apps.Service{}, app); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}

	expect(t, app, "1.0.0")
}

func TestDiscardWaitingRemovesTheStagedRelease(t *testing.T) {
	release := appstest.Release(t, "")
	downloading := make(chan struct{})

	app := appstest.Sparkle{App: appstest.Sleeper, Signed: release, Archive: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(downloading)
		w.Write(release)
	})}.Install(t, appstest.MakeHome(t))
	appstest.Launch(t, app)

	ctx, cancel := context.WithCancel(t.Context())
	service, result := &apps.Service{}, make(chan error, 1)

	go func() {
		_, err := upgrade(ctx, service, app)
		result <- err
	}()

	<-downloading

	appstest.Poll(t, func() error {
		apps.DiscardWaiting(service)

		return nothingStaged()
	})

	cancel()

	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}

	expect(t, app, "1.0.0")
}
