//go:build e2e

package apps_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/apptest"
	"github.com/theBucky/eggy/internal/apps"
	"github.com/theBucky/eggy/internal/apps/appstest"
)

func TestMain(m *testing.M) {
	os.Exit(apptest.Run(m))
}

func TestUpgradeFinishesWhenItsPageGoesAwayDuringTheQuit(t *testing.T) {
	recorder, home := appstest.MakeRecorder(t), appstest.MakeHome(t)
	t.Setenv("HOME", home)

	release := appstest.Release(t, recorder.Executable)
	app := appstest.Sparkle{App: appstest.Sleeper, Archive: appstest.Content(release), Signed: release}.Install(t, home)
	_, exited := appstest.Launch(t, app)

	ctx, cancel := context.WithCancel(t.Context())
	service := &apps.Service{}

	go func() {
		<-exited
		cancel()
	}()

	go func() {
		for ctx.Err() == nil {
			service.AnswerQuit(app, true)
			time.Sleep(10 * time.Millisecond)
		}
	}()

	_, err := upgrade(ctx, service, app)
	appstest.Must(t, err)

	expect(t, app, "2.0.0")
	appstest.Poll(t, func() error { return recorder.Launched(app) })
}
