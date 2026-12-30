//go:build e2e

package apps_test

import (
	"context"
	"testing"
	"time"

	"github.com/theBucky/eggy/internal/apps"
	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/testutil"
)

func TestUpgradeFinishesWhenItsPageGoesAwayDuringTheQuit(t *testing.T) {
	recorder, home := appstest.MakeRecorder(t), appstest.ScratchHome(t)

	release := appstest.Release(t, recorder.Executable)
	app := appstest.Sleeper.Sparkle(release, "").Install(t, home)
	_, exited := appstest.Launch(t, app)

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	var service apps.Service
	done := startUpgrade(ctx, &service, app)
	retry := time.NewTicker(10 * time.Millisecond)
	defer retry.Stop()

waiting:
	for {
		select {
		case <-retry.C:
			service.AnswerQuit(app, true)
		case <-exited:
			break waiting
		case result := <-done:
			t.Fatalf("upgrade ended before quit: %+v, %v", result.installed, result.err)
		case <-ctx.Done():
			t.Fatal("app never quit")
		}
	}

	cancel()
	result := testutil.Await(t, done)
	testutil.Must(t, result.err)
	if want := (apps.Installed{Version: "2.0.0", Build: "2.0.0"}); result.installed == nil || *result.installed != want {
		t.Fatalf("upgrade returned %+v, want %+v despite cancellation", result.installed, want)
	}
	appstest.ExpectInstalled(t, app, "2.0.0")
	recorder.ExpectLaunch(t, app)
}

func TestVerifiedElectronArchiveReplacesTheApp(t *testing.T) {
	home := appstest.ScratchHome(t)
	zip := appstest.Release(t, "")
	app := appstest.Electron{App: appstest.Sample, Zip: zip, Summed: zip}.Install(t, home)
	_, err := upgrade(t.Context(), &apps.Service{}, app)
	testutil.Must(t, err)

	appstest.ExpectInstalled(t, app, "2.0.0")
	appstest.ExpectVersion(t, testutil.Trashed(home, "Sample.app"), "1.0.0")
}
