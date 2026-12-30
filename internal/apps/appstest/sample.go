package appstest

import (
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/testutil"
)

var (
	Sample  = App{ID: "com.example.sample", Version: "1.0.0"}
	Sleeper = App{ID: Sample.ID, Version: Sample.Version, Executable: "/bin/sleep"}
)

const released = "2.0.0"

func Release(t testing.TB, executable string, unsigned ...string) []byte {
	t.Helper()

	folder, archive := t.TempDir(), filepath.Join(t.TempDir(), "Sample.zip")
	app := filepath.Join(folder, "Sample.app")
	App{ID: Sample.ID, Version: released, Executable: executable}.Make(t, app)

	for _, name := range unsigned {
		testutil.Must(t, os.WriteFile(filepath.Join(app, "Contents", name), []byte("added after signing"), 0o644))
	}

	Zip(t, folder, archive)

	content, err := os.ReadFile(archive)
	testutil.Must(t, err)

	return content
}

func ScratchHome(t testing.TB) string {
	t.Helper()

	home := testutil.Home(t)
	t.Setenv("HOME", home)
	t.Setenv("TMPDIR", t.TempDir())
	t.Cleanup(func() { testutil.Must(t, NothingStaged()) })
	return home
}

func NothingStaged() error {
	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		return fmt.Errorf("staged work left behind: %v", entries)
	}
	return nil
}

func installedIn(home string) string {
	return filepath.Join(home, "Applications/Sample.app")
}

type Sparkle struct {
	App
	Archive http.Handler
	Signed  []byte
	Notes   string
}

func (a App) Sparkle(zip []byte, notes string) Sparkle {
	return Sparkle{App: a, Archive: content(zip), Signed: zip, Notes: notes}
}

func (s Sparkle) Install(t testing.TB, home string) string {
	t.Helper()

	signer, signature := MakeSigner(t), ""
	if s.Signed != nil {
		signature = signer.Sign(s.Signed)
	}

	origin := serve(t, s.Archive, "appcast.xml", fmt.Appendf(nil,
		`<rss xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"><channel><item>
<sparkle:version>%s</sparkle:version>
<description><![CDATA[%s]]></description>
<enclosure url="Sample.zip" sparkle:edSignature="%s"/>
</item></channel></rss>`, released, s.Notes, signature))

	app, path := s.App, installedIn(home)
	app.info = map[string]string{"SUFeedURL": origin + "/appcast.xml", "SUPublicEDKey": signer.Key}
	app.Make(t, path)
	testutil.Must(t, os.MkdirAll(filepath.Join(path, "Contents/Frameworks/Sparkle.framework"), 0o755))

	return path
}

type Electron struct {
	App
	Zip    []byte
	Summed []byte
}

func (e Electron) Install(t testing.TB, home string) string {
	t.Helper()

	digest := sha512.Sum512(e.Summed)
	origin := serve(t, content(e.Zip), "latest-mac.yml", fmt.Appendf(nil,
		"version: %s\nfiles:\n  - url: Sample.zip\n    sha512: %s\n", released, base64.StdEncoding.EncodeToString(digest[:])))

	path := installedIn(home)
	e.App.Make(t, path)
	testutil.Must(t, os.Mkdir(filepath.Join(path, "Contents/Resources"), 0o755))
	testutil.Must(t, os.WriteFile(filepath.Join(path, "Contents/Resources/app-update.yml"),
		fmt.Appendf(nil, "provider: generic\nurl: %s\n", origin), 0o644))

	return path
}

func content(data []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write(data) })
}

func serve(t testing.TB, archive http.Handler, feedName string, feed []byte) string {
	t.Helper()

	mux := http.NewServeMux()
	mux.Handle("/Sample.zip", archive)
	mux.Handle("/"+feedName, content(feed))

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server.URL
}

func Launch(t testing.TB, app string) (*exec.Cmd, <-chan struct{}) {
	t.Helper()

	running, exited := exec.Command(executableOf(app), "300"), make(chan struct{})
	testutil.Must(t, running.Start())

	go func() {
		defer close(exited)
		running.Wait()
	}()
	t.Cleanup(func() {
		running.Process.Kill()
		<-exited
	})

	return running, exited
}

func ExpectKilled(t testing.TB, running *exec.Cmd) {
	t.Helper()

	if status := running.ProcessState.Sys().(syscall.WaitStatus); status.Signal() != syscall.SIGKILL {
		t.Fatalf("the app ended with %v, want a forced quit", running.ProcessState)
	}
}

type Recorder struct {
	Executable string
	record     string
}

func MakeRecorder(t testing.TB) Recorder {
	t.Helper()

	folder := t.TempDir()
	recorder := Recorder{Executable: filepath.Join(folder, "script"), record: filepath.Join(folder, "launched")}
	testutil.Must(t, os.WriteFile(recorder.Executable, fmt.Appendf(nil, "#!/bin/sh\necho \"$0\" > '%s'\n", recorder.record), 0o755))

	return recorder
}

func (r Recorder) ExpectLaunch(t testing.TB, app string) {
	t.Helper()

	testutil.Poll(t, func() error {
		path, err := os.ReadFile(r.record)
		if err != nil {
			return err
		}
		if string(path) != executableOf(app)+"\n" {
			return fmt.Errorf("expected %s to launch, got %q", app, path)
		}
		return nil
	})
}

func ExpectVersion(t testing.TB, app, want string) {
	t.Helper()

	read, err := bundle.Read(app)
	testutil.Must(t, err)

	if read.Version != want {
		t.Fatalf("%s has version %s, want %s", app, read.Version, want)
	}
}

func ExpectInstalled(t testing.TB, app, want string) {
	t.Helper()
	ExpectVersion(t, app, want)

	entries, err := os.ReadDir(filepath.Dir(app))
	testutil.Must(t, err)

	if len(entries) != 1 {
		t.Fatalf("%s holds %v, want only the app", filepath.Dir(app), entries)
	}
}
