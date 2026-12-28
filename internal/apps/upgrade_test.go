package apps_test

import (
	"context"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/theBucky/eggy/internal/apps"
	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/apps/bundle"
)

const id = "com.example.eggy-upgrade"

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

func must(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func makeRelease(t *testing.T, release appstest.App, extension string) []byte {
	t.Helper()

	folder, archive := t.TempDir(), filepath.Join(t.TempDir(), "Sample"+extension)
	release.Make(t, filepath.Join(folder, "Sample.app"))

	if extension == ".zip" {
		appstest.Zip(t, folder, archive)
	} else {
		appstest.DiskImage(t, folder, archive)
	}

	content, err := os.ReadFile(archive)
	must(t, err)

	return content
}

type sample struct {
	volume appstest.Volume
	path   string
}

// installSparkle installs version 1.0.0, whose feed offers the archive with a signature of `signed`.
func installSparkle(t *testing.T, executable, extension string, archive http.HandlerFunc, signed []byte) sample {
	t.Helper()

	volume, signer := appstest.MakeVolume(t), appstest.MakeSigner(t)

	mux := http.NewServeMux()
	mux.HandleFunc("/Sample"+extension, archive)
	mux.HandleFunc("/appcast.xml", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `<rss xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"><channel><item>
<sparkle:version>2.0.0</sparkle:version>
<enclosure url="Sample%s" sparkle:edSignature="%s"/>
</item></channel></rss>`, extension, signer.Sign(signed))
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	path := filepath.Join(volume.Path, "Applications/Sample.app")
	appstest.App{
		ID:         id,
		Version:    "1.0.0",
		Executable: executable,
		Info:       map[string]string{"SUFeedURL": server.URL + "/appcast.xml", "SUPublicEDKey": signer.Key},
	}.Make(t, path)
	must(t, os.MkdirAll(filepath.Join(path, "Contents/Frameworks/Sparkle.framework"), 0o755))

	return sample{volume: volume, path: path}
}

// installElectron installs version 1.0.0, whose feed offers the zip with the checksum of `summed`.
func installElectron(t *testing.T, requirement string, zip, summed []byte) sample {
	t.Helper()

	volume, digest := appstest.MakeVolume(t), sha512.Sum512(summed)

	mux := http.NewServeMux()
	mux.HandleFunc("/Sample.zip", serve(zip))
	mux.HandleFunc("/latest-mac.yml", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "version: 2.0.0\nfiles:\n  - url: Sample.zip\n    sha512: %s\n", base64.StdEncoding.EncodeToString(digest[:]))
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	path := filepath.Join(volume.Path, "Applications/Sample.app")
	appstest.App{ID: id, Version: "1.0.0", Requirement: requirement}.Make(t, path)
	must(t, os.Mkdir(filepath.Join(path, "Contents/Resources"), 0o755))
	must(t, os.WriteFile(filepath.Join(path, "Contents/Resources/app-update.yml"), fmt.Appendf(nil, "provider: generic\nurl: %s\n", server.URL), 0o644))

	return sample{volume: volume, path: path}
}

func serve(content []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.Write(content) }
}

func (s sample) expect(t *testing.T, version string) {
	t.Helper()

	installed, err := bundle.Read(s.path)
	must(t, err)

	if installed.Version != version {
		t.Fatalf("%s is installed, want %s", installed.Version, version)
	}

	// The replacement is staged on the volume of the app, beside it.
	entries, err := os.ReadDir(filepath.Dir(s.path))
	must(t, err)

	if len(entries) != 1 {
		t.Fatalf("staged work is left behind: %v", entries)
	}
}

func (s sample) expectTrashed(t *testing.T) {
	t.Helper()

	trashed, err := bundle.Read(filepath.Join(s.volume.Trash, "Sample.app"))
	must(t, err)

	if trashed.Version != "1.0.0" {
		t.Fatalf("version %s is in the Trash", trashed.Version)
	}
}

func upgrade(ctx context.Context, service *apps.Service, path string) (*apps.Installed, error) {
	return service.Upgrade(ctx, path, &mygo.Channel[apps.Progress]{})
}

// upgradeAnswering repeats the answer, since it only counts once the upgrade waits for one.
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
			release := makeRelease(t, appstest.App{ID: id, Version: "2.0.0"}, extension)
			app := installSparkle(t, "", extension, serve(release), release)

			installed, err := upgrade(t.Context(), &apps.Service{}, app.path)
			must(t, err)

			if want := (apps.Installed{Version: "2.0.0", Build: "2.0.0"}); *installed != want {
				t.Fatalf("got %v, want %v", *installed, want)
			}

			app.expect(t, "2.0.0")
			app.expectTrashed(t)
		})
	}
}

func TestUpgradeRefusesAForgedRelease(t *testing.T) {
	release := makeRelease(t, appstest.App{ID: id, Version: "2.0.0"}, ".zip")

	for _, test := range []struct {
		name    string
		install func(t *testing.T) sample
		message string
	}{
		{"signature", func(t *testing.T) sample {
			return installSparkle(t, "", ".zip", serve(release), []byte("another release"))
		}, "The update's signature doesn't match the app's key."},
		{"checksum", func(t *testing.T) sample {
			return installElectron(t, "", release, []byte("another release"))
		}, "The download doesn't match the update's checksum."},
		{"signer", func(t *testing.T) sample {
			// The release has the identifier of the app, though not the developer's certificate.
			return installElectron(t, fmt.Sprintf("identifier %q and anchor apple generic", id), release, release)
		}, "The update isn't signed by the app's developer."},
	} {
		t.Run(test.name, func(t *testing.T) {
			app := test.install(t)

			if _, err := upgrade(t.Context(), &apps.Service{}, app.path); err == nil || err.Error() != test.message {
				t.Fatalf("got %v, want %q", err, test.message)
			}

			app.expect(t, "1.0.0")
		})
	}
}

// launch starts an app that runs /bin/sleep.
func launch(t *testing.T, executable string) (*exec.Cmd, <-chan struct{}) {
	t.Helper()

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

	return running, exited
}

func TestUpgradeQuitsARunningAppOnlyAfterTheAnswer(t *testing.T) {
	// The release says that it was launched, and by its presence at the path of the app that the swap
	// came first.
	launched := filepath.Join(t.TempDir(), "launched")
	script := filepath.Join(t.TempDir(), "script")
	must(t, os.WriteFile(script, fmt.Appendf(nil, "#!/bin/sh\necho \"$0\" > '%s'\n", launched), 0o755))

	release := makeRelease(t, appstest.App{ID: id, Version: "2.0.0", Executable: script}, ".zip")
	app := installSparkle(t, "/bin/sleep", ".zip", serve(release), release)
	executable := filepath.Join(app.path, "Contents/MacOS/Sample")

	running, exited := launch(t, executable)

	if installed, err := upgradeAnswering(t.Context(), app.path, false); installed != nil || err != nil {
		t.Fatalf("got %v, %v after declining", installed, err)
	}

	app.expect(t, "1.0.0")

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

	installed, err := upgradeAnswering(ctx, app.path, true)
	must(t, err)

	if installed.Version != "2.0.0" {
		t.Fatalf("got %v", installed)
	}

	<-exited

	if status := running.ProcessState.Sys().(syscall.WaitStatus); status.Signal() != syscall.SIGKILL {
		t.Fatalf("the app ended with %v", running.ProcessState)
	}

	app.expect(t, "2.0.0")
	app.expectTrashed(t)

	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if path, err := os.ReadFile(launched); err == nil && slices.Equal(path, []byte(executable+"\n")) {
			return
		} else if time.Now().After(deadline) {
			t.Fatalf("the release was not launched: %q, %v", path, err)
		}
	}
}

func TestUpgradeStopsDownloadingWhenItsPageGoesAway(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())

	app := installSparkle(t, "", ".zip", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		w.Write([]byte("half"))
		w.(http.Flusher).Flush()
		cancel()
		<-r.Context().Done()
	}, nil)

	if _, err := upgrade(ctx, &apps.Service{}, app.path); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}

	app.expect(t, "1.0.0")
}

func TestDiscardWaitingRemovesTheStagedRelease(t *testing.T) {
	release := makeRelease(t, appstest.App{ID: id, Version: "2.0.0"}, ".zip")
	downloading := make(chan struct{})

	app := installSparkle(t, "/bin/sleep", ".zip", func(w http.ResponseWriter, _ *http.Request) {
		close(downloading)
		w.Write(release)
	}, release)
	launch(t, filepath.Join(app.path, "Contents/MacOS/Sample"))

	ctx, cancel := context.WithCancel(t.Context())
	service, result := &apps.Service{}, make(chan error, 1)

	go func() {
		_, err := upgrade(ctx, service, app.path)
		result <- err
	}()

	<-downloading

	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		apps.DiscardWaiting(service)

		if entries, err := os.ReadDir(filepath.Dir(app.path)); err == nil && len(entries) == 1 {
			break
		} else if time.Now().After(deadline) {
			t.Fatalf("staged work is left behind: %v, %v", entries, err)
		}
	}

	cancel()

	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}

	app.expect(t, "1.0.0")
}
