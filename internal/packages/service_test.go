package packages

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/theBucky/eggy/internal/testutil"
)

func TestMain(m *testing.M) {
	testutil.RunWithLogin(m)
}

func installBrew(t *testing.T, script string) {
	t.Helper()

	bin := filepath.Join(os.Getenv("HOME"), "bin")
	testutil.Must(t, os.Mkdir(bin, 0o755))
	t.Cleanup(func() { os.RemoveAll(bin) })
	testutil.Must(t, os.WriteFile(filepath.Join(bin, "brew"), []byte("#!/bin/sh\n"+script), 0o755))
}

func TestCheckWithoutHomebrewFindsNoInventory(t *testing.T) {
	if inventory, err := (&Service{}).Check(t.Context()); inventory != nil || err != nil {
		t.Fatalf("got %+v, %v", inventory, err)
	}
}

func TestUpgradeFailsWithTheErrorThatBrewPrints(t *testing.T) {
	installBrew(t, `echo "==> Fetching ffmpeg" >&2; echo "Error: ffmpeg is broken" >&2; exit 1`)

	if err := (&Service{}).Upgrade(t.Context(), Formula, "ffmpeg", &mygo.Channel[string]{}); err == nil || err.Error() != "ffmpeg is broken" {
		t.Fatalf("got %v", err)
	}
}

func TestUpgradeFinishesWhenItsPageIsGone(t *testing.T) {
	record := filepath.Join(t.TempDir(), "upgraded")
	installBrew(t, fmt.Sprintf(`test -x "$SUDO_ASKPASS" || exit 1
printf '%%s\n' "$@" >> '%s'`, record))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var service Service
	for _, pkg := range []Package{{Kind: Formula, FullName: "ffmpeg"}, {Kind: Cask, FullName: "team/tools/app"}} {
		testutil.Must(t, service.Upgrade(ctx, pkg.Kind, pkg.FullName, &mygo.Channel[string]{}))
	}
	const want = "upgrade\n--formula\nffmpeg\nupgrade\n--cask\nteam/tools/app\n"
	testutil.ExpectFile(t, record, want)
}
