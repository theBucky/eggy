//go:build e2e

package e2e

import (
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/testutil"
)

func TestUpgradeSwapsInTheSignedReleaseAndTrashesTheOldOne(t *testing.T) {
	t.Parallel()
	home, zip := testutil.Home(t), appstest.Release(t, "")
	app := appstest.Sample.Sparkle(zip, "Fixes everything.").Install(t, home)
	page := openEggy(t, home)

	page.checkOneUpgrade(t)
	page.click(t, "Sample")
	page.see(t, "text", "Fixes everything.")
	page.click(t, "Upgrade")
	page.see(t, "text", "Upgraded")

	appstest.ExpectInstalled(t, app, "2.0.0")
	appstest.ExpectVersion(t, testutil.Trashed(home, "Sample.app"), "1.0.0")
}

func TestUpgradeRefusesAReleaseThatTheAppKeyDidNotSign(t *testing.T) {
	t.Parallel()
	forged := appstest.Sample.Sparkle(appstest.Release(t, ""), "")
	forged.Signed = []byte("another release")

	home := testutil.Home(t)
	app := forged.Install(t, home)
	page := openEggy(t, home)

	page.checkOneUpgrade(t)
	page.click(t, "Upgrade")
	page.see(t, "text", "The update's signature doesn't match the app's key.")

	appstest.ExpectInstalled(t, app, "1.0.0")
}

func TestUpgradeForceQuitsARunningAppOnlyAfterConfirmation(t *testing.T) {
	t.Parallel()
	recorder, home := appstest.MakeRecorder(t), testutil.Home(t)
	app := appstest.Sleeper.Sparkle(appstest.Release(t, recorder.Executable), "").Install(t, home)
	running, exited := appstest.Launch(t, app)
	page := openEggy(t, home)

	page.checkOneUpgrade(t)
	page.click(t, "Upgrade")
	page.see(t, "heading", "Sample is running")
	page.click(t, "Cancel")
	page.see(t, "button", "Upgrade")
	appstest.ExpectInstalled(t, app, "1.0.0")

	select {
	case <-exited:
		t.Fatalf("canceling quit the app: %v", running.ProcessState)
	default:
	}

	page.click(t, "Upgrade")
	page.click(t, "Quit and upgrade")
	page.see(t, "heading", "Everything is up to date")

	testutil.Await(t, exited)
	appstest.ExpectKilled(t, running)
	appstest.ExpectInstalled(t, app, "2.0.0")
	recorder.ExpectLaunch(t, app)
}

func TestReleaseNotesKeepOnlyPlainMarkup(t *testing.T) {
	t.Parallel()
	const notes = `<p onclick="alert()" style="position: fixed">Safe notes.</p>` +
		`<img src="x" onerror="alert()"><script>alert()</script><style>main { display: none }</style>` +
		`<iframe src="https://example.com"></iframe><form action="https://example.com"><input></form>` +
		`<a href="javascript:alert()">Run</a> <a href="https://example.com">Read more</a>`

	home := testutil.Home(t)
	appstest.Sample.Sparkle(appstest.Release(t, ""), notes).Install(t, home)
	page := openEggy(t, home)

	page.navigate(t, "Applications")
	page.navigate(t, "Sample")
	page.click(t, "Check")
	page.see(t, "text", "Safe notes.")

	var shown string
	testutil.Must(t, page.eval("page.find('text', 'Safe notes.').parentElement.innerHTML", &shown))

	if want := `<p>Safe notes.</p><a target="_blank">Run</a> <a href="https://example.com" target="_blank">Read more</a>`; shown != want {
		t.Fatalf("the page shows\n%s\nwant\n%s", shown, want)
	}
}
