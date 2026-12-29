package appstest

import (
	"cmp"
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
)

var (
	Sample  = App{ID: "com.example.sample", Version: "1.0.0"}
	Sleeper = App{ID: Sample.ID, Version: Sample.Version, Executable: "/bin/sleep"}
)

const released = "2.0.0"

func Release(t testing.TB, executable, extension string, unsigned ...string) []byte {
	t.Helper()

	folder, archive := t.TempDir(), filepath.Join(t.TempDir(), "Sample"+extension)
	app := filepath.Join(folder, "Sample.app")
	App{ID: Sample.ID, Version: released, Executable: executable}.Make(t, app)

	for _, name := range unsigned {
		Must(t, os.WriteFile(filepath.Join(app, "Contents", name), []byte("added after signing"), 0o644))
	}

	if extension == ".dmg" {
		DiskImage(t, folder, archive)
	} else {
		Zip(t, folder, archive)
	}

	content, err := os.ReadFile(archive)
	Must(t, err)

	return content
}

type Sparkle struct {
	App
	Archive   http.Handler
	Extension string
	Signed    []byte
	Notes     string
}

func (s Sparkle) Install(t testing.TB, volume Volume) string {
	t.Helper()

	signer, archive := MakeSigner(t), "Sample"+cmp.Or(s.Extension, ".zip")
	origin := serve(t, archive, s.Archive, "appcast.xml", fmt.Appendf(nil,
		`<rss xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"><channel><item>
<sparkle:version>%s</sparkle:version>
<description><![CDATA[%s]]></description>
<enclosure url="%s" sparkle:edSignature="%s"/>
</item></channel></rss>`, released, s.Notes, archive, signer.Sign(s.Signed)))

	app, path := s.App, volume.app()
	app.Info = map[string]string{"SUFeedURL": origin + "/appcast.xml", "SUPublicEDKey": signer.Key}
	app.Make(t, path)
	Must(t, os.MkdirAll(filepath.Join(path, "Contents/Frameworks/Sparkle.framework"), 0o755))

	return path
}

type Electron struct {
	App
	Zip    []byte
	Summed []byte
}

func (e Electron) Install(t testing.TB, volume Volume) string {
	t.Helper()

	digest := sha512.Sum512(e.Summed)
	origin := serve(t, "Sample.zip", Content(e.Zip), "latest-mac.yml", fmt.Appendf(nil,
		"version: %s\nfiles:\n  - url: Sample.zip\n    sha512: %s\n", released, base64.StdEncoding.EncodeToString(digest[:])))

	path := volume.app()
	e.App.Make(t, path)
	Must(t, os.Mkdir(filepath.Join(path, "Contents/Resources"), 0o755))
	Must(t, os.WriteFile(filepath.Join(path, "Contents/Resources/app-update.yml"),
		fmt.Appendf(nil, "provider: generic\nurl: %s\n", origin), 0o644))

	return path
}

func Content(content []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write(content) })
}

func serve(t testing.TB, archiveName string, archive http.Handler, feedName string, feed []byte) string {
	t.Helper()

	mux := http.NewServeMux()
	mux.Handle("/"+archiveName, archive)
	mux.Handle("/"+feedName, Content(feed))

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server.URL
}

func Launch(t testing.TB, app string) (*exec.Cmd, <-chan struct{}) {
	t.Helper()

	running, exited := exec.Command(executableOf(app), "300"), make(chan struct{})
	Must(t, running.Start())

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
	Must(t, os.WriteFile(recorder.Executable, fmt.Appendf(nil, "#!/bin/sh\necho \"$0\" > '%s'\n", recorder.record), 0o755))

	return recorder
}

func (r Recorder) Launched(app string) error {
	if path, err := os.ReadFile(r.record); err != nil || string(path) != executableOf(app)+"\n" {
		return fmt.Errorf("the app was not launched: %q, %v", path, err)
	}

	return nil
}

func ExpectVersion(t testing.TB, app, want string) {
	t.Helper()

	read, err := bundle.Read(app)
	Must(t, err)

	if read.Version != want {
		t.Fatalf("%s has version %s, want %s", app, read.Version, want)
	}
}

func ExpectAlone(t testing.TB, app string) {
	t.Helper()

	entries, err := os.ReadDir(filepath.Dir(app))
	Must(t, err)

	if len(entries) != 1 {
		t.Fatalf("%s holds %v, want only the app", filepath.Dir(app), entries)
	}
}
