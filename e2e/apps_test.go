//go:build e2e

package e2e

import (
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
	volume, zip := appstest.MakeVolume(t), appstest.Release(t, "")
	app := offering(appstest.Sample, zip, "Fixes everything.").Install(t, volume)
	page := openEggy(t, volume)

	check(t, page)
	page.click(t, "Sample")
	page.see(t, "text", "Fixes everything.")
	page.click(t, "Upgrade")
	page.see(t, "text", "Upgraded")

	appstest.ExpectVersion(t, app, "2.0.0")
	appstest.ExpectVersion(t, volume.Trashed("Sample.app"), "1.0.0")
	appstest.ExpectAlone(t, app)
}

func TestUpgradeRefusesAReleaseThatTheAppKeyDidNotSign(t *testing.T) {
	forged := offering(appstest.Sample, appstest.Release(t, ""), "")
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

func TestUpgradeForceQuitsARunningAppOnlyAfterConfirmation(t *testing.T) {
	recorder, volume := appstest.MakeRecorder(t), appstest.MakeVolume(t)
	app := offering(appstest.Sleeper, appstest.Release(t, recorder.Executable), "").Install(t, volume)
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

	page.click(t, "Upgrade")
	page.click(t, "Quit and upgrade")
	page.see(t, "heading", "Everything is up to date")

	<-exited

	appstest.ExpectVersion(t, app, "2.0.0")

	// Detaching the volume while macOS still launches the release from it hangs every later mount.
	poll(t, func() error { return recorder.Launched(app) })
}

// The page can call every service of the app, so markup from a feed must never act there.
func TestReleaseNotesKeepOnlyPlainMarkup(t *testing.T) {
	const notes = `<p onclick="alert()" style="position: fixed">Safe notes.</p>` +
		`<img src="x" onerror="alert()"><script>alert()</script><style>main { display: none }</style>` +
		`<iframe src="https://example.com"></iframe><form action="https://example.com"><input></form>` +
		`<a href="javascript:alert()">Run</a> <a href="https://example.com">Read more</a>`

	volume := appstest.MakeVolume(t)
	offering(appstest.Sample, appstest.Release(t, ""), notes).Install(t, volume)
	page := openEggy(t, volume)

	check(t, page)
	page.click(t, "Sample")
	page.see(t, "text", "Safe notes.")

	var shown string
	appstest.Must(t, page.eval("page.find('text', 'Safe notes.').parentElement.innerHTML", &shown))

	if want := `<p>Safe notes.</p><a target="_blank">Run</a> <a href="https://example.com" target="_blank">Read more</a>`; shown != want {
		t.Fatalf("the page shows\n%s\nwant\n%s", shown, want)
	}
}
