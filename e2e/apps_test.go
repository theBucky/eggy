//go:build e2e

package e2e

import (
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/apps/bundle"
)

const id = "com.example.eggy-e2e"

func serve(t *testing.T, files map[string][]byte) string {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if file, ok := files[r.URL.Path]; ok {
			w.Write(file)
		} else {
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	return server.URL
}

// zipRelease archives version 2.0.0, which runs the executable, with the files added after signing.
func zipRelease(t *testing.T, executable string, added ...string) []byte {
	t.Helper()

	folder, archive := t.TempDir(), filepath.Join(t.TempDir(), "Sample.zip")
	app := filepath.Join(folder, "Sample.app")
	appstest.App{ID: id, Version: "2.0.0", Executable: executable}.Make(t, app)

	for _, name := range added {
		must(t, os.WriteFile(filepath.Join(app, "Contents", name), []byte("added after signing"), 0o644))
	}

	appstest.Zip(t, folder, archive)

	zip, err := os.ReadFile(archive)
	must(t, err)

	return zip
}

type sparkle struct {
	zip        []byte
	signed     []byte
	notes      string
	executable string
}

// install installs version 1.0.0, whose feed offers the zip with a signature of `signed`.
func (s sparkle) install(t *testing.T, volume appstest.Volume) string {
	t.Helper()

	signer := appstest.MakeSigner(t)
	origin := serve(t, map[string][]byte{
		"/Sample.zip": s.zip,
		"/appcast.xml": fmt.Appendf(nil, `<rss xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"><channel><item>
<sparkle:version>2.0.0</sparkle:version>
<description><![CDATA[%s]]></description>
<enclosure url="Sample.zip" sparkle:edSignature="%s"/>
</item></channel></rss>`, s.notes, signer.Sign(s.signed)),
	})

	app := filepath.Join(volume.Path, "Applications/Sample.app")
	appstest.App{
		ID:         id,
		Version:    "1.0.0",
		Executable: s.executable,
		Info:       map[string]string{"SUFeedURL": origin + "/appcast.xml", "SUPublicEDKey": signer.Key},
	}.Make(t, app)
	must(t, os.MkdirAll(filepath.Join(app, "Contents/Frameworks/Sparkle.framework"), 0o755))

	return app
}

func expectVersion(t *testing.T, app, want string) {
	t.Helper()

	installed, err := bundle.Read(app)
	must(t, err)

	if installed.Version != want {
		t.Fatalf("%s has version %s, want %s", app, installed.Version, want)
	}
}

// expectAlone fails when staged work is left beside the app.
func expectAlone(t *testing.T, app string) {
	t.Helper()

	entries, err := os.ReadDir(filepath.Dir(app))
	must(t, err)

	if len(entries) != 1 {
		t.Fatalf("%s holds %v, want only the app", filepath.Dir(app), entries)
	}
}

func check(t *testing.T, page *page) {
	t.Helper()
	page.click(t, "Check")
	page.see(t, "heading", "1 upgrade waiting")
}

func TestUpgradeSwapsInTheSignedReleaseAndTrashesTheOldOne(t *testing.T) {
	volume, zip := appstest.MakeVolume(t), zipRelease(t, "")
	app := sparkle{zip: zip, signed: zip, notes: "Fixes everything."}.install(t, volume)
	page := openEggy(t, volume)

	check(t, page)
	page.click(t, "Sample")
	page.see(t, "text", "Fixes everything.")
	page.click(t, "Upgrade")
	page.see(t, "text", "Upgraded")

	expectVersion(t, app, "2.0.0")
	expectVersion(t, filepath.Join(volume.Trash, "Sample.app"), "1.0.0")
	expectAlone(t, app)
}

func TestUpgradeRefusesAReleaseThatTheAppKeyDidNotSign(t *testing.T) {
	volume := appstest.MakeVolume(t)
	app := sparkle{zip: zipRelease(t, ""), signed: []byte("another release")}.install(t, volume)
	page := openEggy(t, volume)

	check(t, page)
	page.click(t, "Upgrade")
	page.see(t, "text", "The update's signature doesn't match the app's key.")

	expectVersion(t, app, "1.0.0")
	expectAlone(t, app)
}

func TestUpgradeRefusesAnElectronReleaseAlteredAfterSigning(t *testing.T) {
	volume, zip := appstest.MakeVolume(t), zipRelease(t, "", "payload")
	digest := sha512.Sum512(zip)
	origin := serve(t, map[string][]byte{
		"/Sample.zip":     zip,
		"/latest-mac.yml": fmt.Appendf(nil, "version: 2.0.0\nfiles:\n  - url: Sample.zip\n    sha512: %s\n", base64.StdEncoding.EncodeToString(digest[:])),
	})

	app := filepath.Join(volume.Path, "Applications/Sample.app")
	appstest.App{ID: id, Version: "1.0.0"}.Make(t, app)
	must(t, os.Mkdir(filepath.Join(app, "Contents/Resources"), 0o755))
	must(t, os.WriteFile(filepath.Join(app, "Contents/Resources/app-update.yml"), fmt.Appendf(nil, "provider: generic\nurl: %s\n", origin), 0o644))

	page := openEggy(t, volume)

	check(t, page)
	page.click(t, "Upgrade")
	page.see(t, "text", "The update isn't signed by the app's developer.")

	expectVersion(t, app, "1.0.0")
	expectAlone(t, app)
}

func TestUpgradeForceQuitsARunningAppOnlyAfterConfirmation(t *testing.T) {
	launched, script := filepath.Join(t.TempDir(), "launched"), filepath.Join(t.TempDir(), "script")
	must(t, os.WriteFile(script, fmt.Appendf(nil, "#!/bin/sh\necho \"$0\" > '%s'\n", launched), 0o755))

	volume, zip := appstest.MakeVolume(t), zipRelease(t, script)
	app := sparkle{zip: zip, signed: zip, executable: "/bin/sleep"}.install(t, volume)

	executable := filepath.Join(app, "Contents/MacOS/Sample")
	running, exited := exec.Command(executable, "300"), make(chan struct{})
	must(t, running.Start())
	go func() {
		defer close(exited)
		running.Wait()
	}()
	t.Cleanup(func() {
		running.Process.Kill()
		<-exited
	})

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

	expectVersion(t, app, "1.0.0")
	expectAlone(t, app)

	page.click(t, "Upgrade")
	page.see(t, "heading", "Sample is running")
	page.click(t, "Quit and upgrade")
	page.see(t, "heading", "Everything is up to date")

	<-exited

	if status := running.ProcessState.Sys().(syscall.WaitStatus); status.Signal() != syscall.SIGKILL {
		t.Fatalf("the app ended with %v, want a forced quit", running.ProcessState)
	}

	expectVersion(t, app, "2.0.0")

	// Detaching the volume while macOS still launches the release from it hangs every later mount.
	poll(t, func() error {
		if path, err := os.ReadFile(launched); err != nil || string(path) != executable+"\n" {
			return fmt.Errorf("the release was not reopened: %q, %v", path, err)
		}

		return nil
	})
}

func TestScrollbarOfATallCodeBlockWaitsBelowThePageAndScrollsTheCode(t *testing.T) {
	volume, zip := appstest.MakeVolume(t), zipRelease(t, "")
	code := strings.Repeat(strings.Repeat("wide ", 100)+"\n", 80)
	sparkle{zip: zip, signed: zip, notes: "<p>Wide code.</p><pre>" + code + "</pre>"}.install(t, volume)
	page := openEggy(t, volume)

	check(t, page)
	page.click(t, "Sample")
	page.see(t, "text", "Wide code.")

	var press struct{ Gap, Moved float64 }
	must(t, page.eval("page.pressTrack(200)", &press))

	if math.Abs(press.Gap) > 0.5 {
		t.Errorf("the scrollbar is %gpx away from the bottom edge of the page", press.Gap)
	}

	if math.Abs(press.Moved-200) > 0.5 {
		t.Errorf("pressing 200px away from the thumb moved it by %gpx", press.Moved)
	}
}
