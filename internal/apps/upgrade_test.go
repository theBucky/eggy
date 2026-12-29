package apps_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/theBucky/eggy/internal/apps"
	"github.com/theBucky/eggy/internal/apps/appstest"
)

// Moving an app to the Trash takes the main thread of a running mygo app.
func TestMain(m *testing.M) {
	code := 1

	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.WhenReady(func() {
		go func() {
			code = m.Run()
			mygo.App.Quit()
		}()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}

	os.Exit(code)
}

func expect(t *testing.T, app, version string) {
	t.Helper()
	appstest.ExpectVersion(t, app, version)
	appstest.ExpectAlone(t, app)
}

func upgrade(ctx context.Context, service *apps.Service, path string) (*apps.Installed, error) {
	return service.Upgrade(ctx, path, &mygo.Channel[apps.Progress]{})
}

func upgradeAnswering(ctx context.Context, path string, quit bool) (*apps.Installed, error) {
	service, done := &apps.Service{}, make(chan struct{})
	defer close(done)

	go func() {
		for {
			select {
			case <-done:
				return
			case <-time.After(10 * time.Millisecond):
				service.AnswerQuit(path, quit)
			}
		}
	}()

	return upgrade(ctx, service, path)
}

func TestUpgradeSwapsInTheRelease(t *testing.T) {
	for _, extension := range []string{".zip", ".dmg"} {
		t.Run(extension, func(t *testing.T) {
			release := appstest.Release(t, "", extension)
			volume := appstest.MakeVolume(t)
			app := appstest.Sparkle{App: appstest.Sample, Extension: extension, Archive: appstest.Content(release), Signed: release}.Install(t, volume)

			installed, err := upgrade(t.Context(), &apps.Service{}, app)
			appstest.Must(t, err)

			if want := (apps.Installed{Version: "2.0.0", Build: "2.0.0"}); *installed != want {
				t.Fatalf("got %v, want %v", *installed, want)
			}

			expect(t, app, "2.0.0")
			appstest.ExpectVersion(t, volume.Trashed(), "1.0.0")
		})
	}
}

func TestUpgradeRefusesAForgedRelease(t *testing.T) {
	release := appstest.Release(t, "", ".zip")

	certified := appstest.Sample
	certified.Requirement = fmt.Sprintf("identifier %q and anchor apple generic", certified.ID)

	for _, test := range []struct {
		name string
		app  interface {
			Install(testing.TB, appstest.Volume) string
		}
		message string
	}{
		{"signature", appstest.Sparkle{App: appstest.Sample, Archive: appstest.Content(release), Signed: []byte("another release")}, "The update's signature doesn't match the app's key."},
		{"checksum", appstest.Electron{App: appstest.Sample, Zip: release, Summed: []byte("another release")}, "The download doesn't match the update's checksum."},
		{"signer", appstest.Electron{App: certified, Zip: release, Summed: release}, "The update isn't signed by the app's developer."},
	} {
		t.Run(test.name, func(t *testing.T) {
			app := test.app.Install(t, appstest.MakeVolume(t))

			if _, err := upgrade(t.Context(), &apps.Service{}, app); err == nil || err.Error() != test.message {
				t.Fatalf("got %v, want %q", err, test.message)
			}

			expect(t, app, "1.0.0")
		})
	}
}

func TestUpgradeQuitsARunningAppOnlyAfterTheAnswer(t *testing.T) {
	recorder, volume := appstest.MakeRecorder(t), appstest.MakeVolume(t)
	release := appstest.Release(t, recorder.Executable, ".zip")
	app := appstest.Sparkle{App: appstest.Sleeper, Archive: appstest.Content(release), Signed: release}.Install(t, volume)

	running, exited := appstest.Launch(t, app)

	if installed, err := upgradeAnswering(t.Context(), app, false); installed != nil || err != nil {
		t.Fatalf("got %v, %v after declining", installed, err)
	}

	expect(t, app, "1.0.0")

	select {
	case <-exited:
		t.Fatal("declining quit the app")
	default:
	}

	// The page may go away as soon as the app quit, which must not leave the swap half done.
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	go func() {
		<-exited
		cancel()
	}()

	installed, err := upgradeAnswering(ctx, app, true)
	appstest.Must(t, err)

	if installed.Version != "2.0.0" {
		t.Fatalf("got %v", installed)
	}

	<-exited

	appstest.ExpectKilled(t, running)
	expect(t, app, "2.0.0")
	appstest.ExpectVersion(t, volume.Trashed(), "1.0.0")

	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if err := recorder.Launched(app); err == nil {
			return
		} else if time.Now().After(deadline) {
			t.Fatal(err)
		}
	}
}

func TestUpgradeStopsDownloadingWhenItsPageGoesAway(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())

	app := appstest.Sparkle{App: appstest.Sample, Archive: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		w.Write([]byte("half"))
		w.(http.Flusher).Flush()
		cancel()
		<-r.Context().Done()
	})}.Install(t, appstest.MakeVolume(t))

	if _, err := upgrade(ctx, &apps.Service{}, app); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}

	expect(t, app, "1.0.0")
}

func TestDiscardWaitingRemovesTheStagedRelease(t *testing.T) {
	release := appstest.Release(t, "", ".zip")
	downloading := make(chan struct{})

	app := appstest.Sparkle{App: appstest.Sleeper, Signed: release, Archive: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(downloading)
		w.Write(release)
	})}.Install(t, appstest.MakeVolume(t))
	appstest.Launch(t, app)

	ctx, cancel := context.WithCancel(t.Context())
	service, result := &apps.Service{}, make(chan error, 1)

	go func() {
		_, err := upgrade(ctx, service, app)
		result <- err
	}()

	<-downloading

	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		apps.DiscardWaiting(service)

		if entries, err := os.ReadDir(filepath.Dir(app)); err == nil && len(entries) == 1 {
			break
		} else if time.Now().After(deadline) {
			t.Fatalf("staged work is left behind: %v, %v", entries, err)
		}
	}

	cancel()

	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}

	expect(t, app, "1.0.0")
}
