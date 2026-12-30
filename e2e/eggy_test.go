//go:build e2e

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

	"github.com/theBucky/eggy/internal/testutil"
)

// macOS limits Unix socket paths to 104 bytes.
var scratch string

func TestMain(m *testing.M) {
	var err error
	if scratch, err = os.MkdirTemp("", "eggy-e2e-"); err != nil {
		log.Panic(err)
	}
	defer os.RemoveAll(scratch)

	if output, err := exec.Command("go", "build", "-tags", "e2e", "-o", filepath.Join(scratch, "eggy"), "..").CombinedOutput(); err != nil {
		log.Panicf("%v\n%s", err, output)
	}

	m.Run()
}

//go:embed page.js
var script string

type page struct {
	conn    net.Conn
	answers *bufio.Reader
}

func openEggy(t *testing.T, home string) *page {
	t.Helper()

	root, err := filepath.Abs("..")
	testutil.Must(t, err)

	shell, err := testutil.LoginShell(home)
	testutil.Must(t, err)

	sockets, err := os.MkdirTemp(scratch, "")
	testutil.Must(t, err)
	socket := filepath.Join(sockets, "s")

	app := exec.CommandContext(t.Context(), "/usr/bin/sandbox-exec",
		"-f", filepath.Join(root, "tools/test.sb"), "-D", "APP=1", filepath.Join(scratch, "eggy"))
	app.Dir = home
	app.Env = []string{
		"HOME=" + home,
		// WebKit and AppKit consult CFFIXED_USER_HOME.
		"CFFIXED_USER_HOME=" + home,
		"TMPDIR=" + t.TempDir(),
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_SYSTEM=/dev/null",
		"SHELL=" + shell,
		"MYGO_AUTOMATION=" + socket,
		"MYGO_DEV_BACKGROUND=1",
		"MYGO_FRONTEND_DIST=" + filepath.Join(root, "out"),
	}
	app.Stdout, app.Stderr = t.Output(), t.Output()
	app.Cancel = func() error { return app.Process.Signal(syscall.SIGTERM) }
	app.WaitDelay = 5 * time.Second

	testutil.Must(t, app.Start())
	t.Cleanup(func() { app.Wait() })

	var conn net.Conn
	testutil.Poll(t, func() (err error) {
		conn, err = net.Dial("unix", socket)
		return err
	})
	t.Cleanup(func() { conn.Close() })

	return &page{conn: conn, answers: bufio.NewReader(conn)}
}

func (p *page) eval(expression string, value any) error {
	request, err := json.Marshal(map[string]any{
		"id":     1,
		"method": "eval",
		"params": map[string]any{"script": script + "return " + expression},
	})
	if err != nil {
		return err
	}

	if err := p.conn.SetDeadline(time.Now().Add(20 * time.Second)); err != nil {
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

func (p *page) until(t *testing.T, method, role, text string) {
	t.Helper()

	action := fmt.Sprintf("page.%s(%q, %q) ? null : page.scope().innerText", method, role, text)
	testutil.Poll(t, func() error {
		var shown *string
		if err := p.eval(action, &shown); err != nil {
			return err
		}
		if shown != nil {
			return fmt.Errorf("no %s %q to %s in:\n%s", role, text, method, *shown)
		}
		return nil
	})
}

func (p *page) click(t *testing.T, button string) {
	t.Helper()
	p.until(t, "click", "button", button)
}

func (p *page) clickRow(t *testing.T, text string) {
	t.Helper()
	p.until(t, "clickRow", "text", text)
}

func (p *page) navigate(t *testing.T, button string) {
	t.Helper()
	p.until(t, "navigate", "button", button)
}

func (p *page) see(t *testing.T, role, text string) {
	t.Helper()
	p.until(t, "find", role, text)
}

func (p *page) checkOneUpgrade(t *testing.T) {
	t.Helper()
	p.click(t, "Check")
	p.see(t, "heading", "1 upgrade waiting")
}
