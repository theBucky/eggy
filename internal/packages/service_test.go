package packages

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
)

var bin string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	home, err := os.MkdirTemp("", "eggy-packages-")
	if err != nil {
		log.Print(err)
		return 1
	}
	defer os.RemoveAll(home)

	bin = filepath.Join(home, "bin")
	// The app asks the login shell for the PATH, and this one leaves out the real Homebrew.
	shell := filepath.Join(home, "shell.sh")

	if err := errors.Join(
		os.Mkdir(bin, 0o755),
		os.WriteFile(shell, fmt.Appendf(nil, "#!/bin/sh\nprintf %%s '%s:/usr/bin:/bin'\n", bin), 0o755),
		os.Setenv("HOME", home),
		os.Setenv("SHELL", shell),
	); err != nil {
		log.Print(err)
		return 1
	}

	return m.Run()
}

func installBrew(t *testing.T, script string) {
	t.Helper()

	brew := filepath.Join(bin, "brew")
	if err := os.WriteFile(brew, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { os.Remove(brew) })
}

func upgrade(ctx context.Context) error {
	return (&Service{}).Upgrade(ctx, Formula, "ffmpeg", &mygo.Channel[string]{})
}

func TestCheckWithoutHomebrewFindsNoInventory(t *testing.T) {
	if inventory, err := (&Service{}).Check(t.Context()); inventory != nil || err != nil {
		t.Fatalf("got %+v, %v", inventory, err)
	}
}

func TestUpgradeFailsWithTheErrorThatBrewPrints(t *testing.T) {
	installBrew(t, `echo "==> Fetching ffmpeg" >&2; echo "Error: ffmpeg is broken" >&2; exit 1`)

	if err := upgrade(t.Context()); err == nil || err.Error() != "ffmpeg is broken" {
		t.Fatalf("got %v", err)
	}
}

// A brew that is killed halfway leaves the package broken.
func TestUpgradeFinishesWhenItsPageIsGone(t *testing.T) {
	record := filepath.Join(t.TempDir(), "upgraded")
	installBrew(t, fmt.Sprintf(`echo "$*" > '%s'`, record))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := upgrade(ctx); err != nil {
		t.Fatal(err)
	}

	if ran, err := os.ReadFile(record); err != nil || string(ran) != "upgrade --formula ffmpeg\n" {
		t.Fatalf("brew ran with %q, %v", ran, err)
	}
}
