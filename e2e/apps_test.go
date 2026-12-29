//go:build e2e

package e2e

import (
	"math"
	"strings"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
)

func offering(app appstest.App, zip []byte, notes string) appstest.Sparkle {
	return appstest.Sparkle{App: app, Archive: appstest.Content(zip), Signed: zip, Notes: notes}
}

func check(t *testing.T, page *page) {
	t.Helper()
	page.click(t, "Check")
	page.see(t, "heading", "1 upgrade waiting")
}

func TestUpgradeSwapsInTheSignedReleaseAndTrashesTheOldOne(t *testing.T) {
	volume, zip := appstest.MakeVolume(t), appstest.Release(t, "", ".zip")
	app := offering(appstest.Sample, zip, "Fixes everything.").Install(t, volume)
	page := openEggy(t, volume)

	check(t, page)
	page.click(t, "Sample")
	page.see(t, "text", "Fixes everything.")
	page.click(t, "Upgrade")
	page.see(t, "text", "Upgraded")

	appstest.ExpectVersion(t, app, "2.0.0")
	appstest.ExpectVersion(t, volume.Trashed(), "1.0.0")
	appstest.ExpectAlone(t, app)
}

func TestUpgradeRefusesAReleaseThatTheAppKeyDidNotSign(t *testing.T) {
	forged := offering(appstest.Sample, appstest.Release(t, "", ".zip"), "")
	forged.Signed = []byte("another release")

	volume := appstest.MakeVolume(t)
	app := forged.Install(t, volume)
	page := openEggy(t, volume)

	check(t, page)
	page.click(t, "Upgrade")
	page.see(t, "text", "The update's signature doesn't match the app's key.")

	appstest.ExpectVersion(t, app, "1.0.0")
	appstest.ExpectAlone(t, app)
}

func TestUpgradeRefusesAnElectronReleaseAlteredAfterSigning(t *testing.T) {
	volume, zip := appstest.MakeVolume(t), appstest.Release(t, "", ".zip", "payload")
	app := appstest.Electron{App: appstest.Sample, Zip: zip, Summed: zip}.Install(t, volume)
	page := openEggy(t, volume)

	check(t, page)
	page.click(t, "Upgrade")
	page.see(t, "text", "The update isn't signed by the app's developer.")

	appstest.ExpectVersion(t, app, "1.0.0")
	appstest.ExpectAlone(t, app)
}

func TestUpgradeForceQuitsARunningAppOnlyAfterConfirmation(t *testing.T) {
	recorder, volume := appstest.MakeRecorder(t), appstest.MakeVolume(t)
	app := offering(appstest.Sleeper, appstest.Release(t, recorder.Executable, ".zip"), "").Install(t, volume)
	running, exited := appstest.Launch(t, app)
	page := openEggy(t, volume)

	check(t, page)
	page.click(t, "Upgrade")
	page.see(t, "heading", "Sample is running")
	page.click(t, "Cancel")
	page.see(t, "button", "Upgrade")

	select {
	case <-exited:
		t.Fatalf("canceling quit the app: %v", running.ProcessState)
	default:
	}

	appstest.ExpectVersion(t, app, "1.0.0")
	appstest.ExpectAlone(t, app)

	page.click(t, "Upgrade")
	page.see(t, "heading", "Sample is running")
	page.click(t, "Quit and upgrade")
	page.see(t, "heading", "Everything is up to date")

	<-exited

	appstest.ExpectKilled(t, running)
	appstest.ExpectVersion(t, app, "2.0.0")

	// Detaching the volume while macOS still launches the release from it hangs every later mount.
	poll(t, func() error { return recorder.Launched(app) })
}

func TestScrollbarOfATallCodeBlockWaitsBelowThePageAndScrollsTheCode(t *testing.T) {
	volume, zip := appstest.MakeVolume(t), appstest.Release(t, "", ".zip")
	code := strings.Repeat(strings.Repeat("wide ", 100)+"\n", 80)
	offering(appstest.Sample, zip, "<p>Wide code.</p><pre>"+code+"</pre>").Install(t, volume)
	page := openEggy(t, volume)

	check(t, page)
	page.click(t, "Sample")
	page.see(t, "text", "Wide code.")

	var press struct{ Gap, Moved float64 }
	appstest.Must(t, page.eval("page.pressTrack(200)", &press))

	if math.Abs(press.Gap) > 0.5 {
		t.Errorf("the scrollbar is %gpx away from the bottom edge of the page", press.Gap)
	}

	if math.Abs(press.Moved-200) > 0.5 {
		t.Errorf("pressing 200px away from the thumb moved it by %gpx", press.Moved)
	}
}
