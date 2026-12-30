package testutil

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"testing"
)

// ps reports resolved paths, but the temporary directory can be a symlink.
func Home(t testing.TB) string {
	t.Helper()

	home, err := filepath.EvalSymlinks(t.TempDir())
	Must(t, err)

	return home
}

func Trashed(home, name string) string {
	return filepath.Join(home, ".Trash", name)
}

func LoginShell(home string) (string, error) {
	const script = `#!/bin/sh
printf %s "$HOME/bin:/usr/bin:/bin:/usr/sbin:/sbin"
`
	shell := filepath.Join(home, "shell.sh")
	return shell, os.WriteFile(shell, []byte(script), 0o755)
}

func RunWithLogin(m *testing.M) {
	home, err := os.MkdirTemp("", "eggy-login-")
	if err != nil {
		log.Panic(err)
	}
	defer os.RemoveAll(home)

	shell, err := LoginShell(home)
	if err != nil {
		log.Panic(err)
	}
	if err := errors.Join(
		os.Setenv("HOME", home),
		os.Setenv("SHELL", shell),
		os.Setenv("GIT_CONFIG_GLOBAL", "/dev/null"),
		os.Setenv("GIT_CONFIG_SYSTEM", "/dev/null"),
	); err != nil {
		log.Panic(err)
	}

	m.Run()
}
