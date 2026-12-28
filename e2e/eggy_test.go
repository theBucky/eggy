//go:build e2e

// Package e2e drives the real app on a scratch volume.
package e2e

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/theBucky/eggy/internal/apps/appstest"
)

const timeout = 20 * time.Second

// scratch holds the app's executable and sockets, whose paths macOS limits to 104 bytes.
var scratch string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	var err error
	if scratch, err = os.MkdirTemp("", "eggy-e2e-"); err != nil {
		log.Print(err)
		return 1
	}
	defer os.RemoveAll(scratch)

	if output, err := exec.Command("go", "build", "-o", filepath.Join(scratch, "eggy"), "..").CombinedOutput(); err != nil {
		log.Printf("%v\n%s", err, output)
		return 1
	}

	return m.Run()
}

// The profile hides the real applications, and keeps a mistake here from reaching the real Trash.
// Preferences are written by a daemon that ignores the home folder of the app. A sandbox refuses setuid programs such as ps by default.
const profile = `(version 1)
(allow default)
(deny file-read* (subpath "/Applications"))
(deny file-write* (subpath "%s/.Trash"))
(deny user-preference-write)
(allow process-exec* (with no-sandbox) (literal "/bin/ps"))`

//go:embed page.js
var script string

type page struct {
	conn    net.Conn
	answers *bufio.Reader
}

// openEggy starts the app with the volume as its home folder.
func openEggy(t *testing.T, volume appstest.Volume) *page {
	t.Helper()

	home, err := os.UserHomeDir()
	must(t, err)

	frontend, err := filepath.Abs("../out")
	must(t, err)

	// eggy asks the login shell for the PATH, and this one leaves out Homebrew.
	shell := filepath.Join(volume.Path, "shell.sh")
	must(t, os.WriteFile(shell, []byte("#!/bin/sh\nprintf %s /usr/bin:/bin:/usr/sbin:/sbin\n"), 0o755))

	sockets, err := os.MkdirTemp(scratch, "")
	must(t, err)
	socket := filepath.Join(sockets, "s")

	app := exec.CommandContext(t.Context(), "/usr/bin/sandbox-exec", "-p", fmt.Sprintf(profile, home), filepath.Join(scratch, "eggy"))
	app.Dir = volume.Path
	app.Env = []string{
		"HOME=" + volume.Path,
		// WebKit and AppKit look for the home folder here.
		"CFFIXED_USER_HOME=" + volume.Path,
		"TMPDIR=" + os.TempDir(),
		"SHELL=" + shell,
		"MYGO_AUTOMATION=" + socket,
		"MYGO_FRONTEND_DIST=" + frontend,
	}
	app.Stdout, app.Stderr = t.Output(), t.Output()
	app.Cancel = func() error { return app.Process.Signal(syscall.SIGTERM) }
	app.WaitDelay = 5 * time.Second

	must(t, app.Start())
	t.Cleanup(func() { app.Wait() })

	var conn net.Conn
	poll(t, func() (err error) {
		conn, err = net.Dial("unix", socket)
		return err
	})
	t.Cleanup(func() { conn.Close() })

	return &page{conn: conn, answers: bufio.NewReader(conn)}
}

// eval evaluates a JavaScript expression, in which `page` is the object of page.js.
func (p *page) eval(expression string, value any) error {
	request, err := json.Marshal(map[string]any{
		"id":     1,
		"method": "eval",
		"params": map[string]any{"script": script + "return " + expression},
	})
	if err != nil {
		return err
	}

	if err := p.conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}

	if _, err := p.conn.Write(append(request, '\n')); err != nil {
		return err
	}

	line, err := p.answers.ReadBytes('\n')
	if err != nil {
		return err
	}

	var answer struct {
		Result struct{ Value json.RawMessage }
		Error  *struct{ Message string }
	}
	if err := json.Unmarshal(line, &answer); err != nil {
		return err
	}

	if answer.Error != nil {
		return errors.New(answer.Error.Message)
	}

	return json.Unmarshal(answer.Result.Value, value)
}

// until waits for a call of page.js to return true.
func (p *page) until(t *testing.T, method, role, text string) {
	t.Helper()

	poll(t, func() error {
		var done bool

		if err := p.eval(fmt.Sprintf("Boolean(page.%s(%q, %q))", method, role, text), &done); err != nil {
			return err
		}

		if !done {
			var shown string
			if err := p.eval("page.scope().innerText", &shown); err != nil {
				return err
			}

			return fmt.Errorf("no %s %q to %s in:\n%s", role, text, method, shown)
		}

		return nil
	})
}

func (p *page) click(t *testing.T, button string) {
	t.Helper()
	p.until(t, "click", "button", button)
}

func (p *page) see(t *testing.T, role, text string) {
	t.Helper()
	p.until(t, "find", role, text)
}

func poll(t *testing.T, attempt func() error) {
	t.Helper()

	for deadline := time.Now().Add(timeout); ; time.Sleep(50 * time.Millisecond) {
		if err := attempt(); err == nil {
			return
		} else if time.Now().After(deadline) {
			t.Fatal(err)
		}
	}
}

func must(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}
