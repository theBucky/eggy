//go:build e2e

package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
)

// Like the real one, this brew upgrades outdated dependencies along with a package, and refuses to
// run two upgrades at once.
const brew = `#!/bin/sh
cd "$(dirname "$0")" || exit
case "$*" in
  "info --json=v2 --installed") cat installed.json; exit ;;
esac
echo "$*" >> calls
mkdir lock 2>/dev/null || { echo "Error: Another brew upgrade is running" >&2; exit 1; }
trap 'rmdir lock' EXIT
sleep 0.2
case "$*" in
  update) cp outdated.json installed.json ;;
  "upgrade --formula alpha") echo "==> Upgrading alpha and beta"; cp upgraded.json installed.json ;;
  *) echo "==> Upgrading" >&2; echo "Error: The bottle is gone" >&2; exit 1 ;;
esac
`

func installBrew(t *testing.T, home string) (calls string) {
	t.Helper()

	folder := filepath.Join(home, "bin")
	appstest.Must(t, os.Mkdir(folder, 0o755))
	appstest.Must(t, os.WriteFile(filepath.Join(folder, "brew"), []byte(brew), 0o755))

	for file, outdated := range map[string]map[string]bool{
		"installed.json": {},
		"outdated.json":  {"alpha": true, "beta": true, "gamma": true},
		"upgraded.json":  {"gamma": true},
	} {
		var formulae []map[string]any
		for _, name := range []string{"alpha", "beta", "gamma"} {
			formulae = append(formulae, map[string]any{
				"name": name, "full_name": name, "versions": map[string]string{"stable": "2.0"},
				"installed": []map[string]any{{"version": "1.0", "installed_on_request": true}},
				"pinned":    false, "outdated": outdated[name],
			})
		}

		inventory, err := json.Marshal(map[string]any{"formulae": formulae, "casks": []any{}})
		appstest.Must(t, err)
		appstest.Must(t, os.WriteFile(filepath.Join(folder, file), inventory, 0o644))
	}

	return filepath.Join(folder, "calls")
}

func TestUpgradeEverythingRunsBrewOnceForEachPackageStillOutdated(t *testing.T) {
	volume := appstest.MakeVolume(t)
	calls := installBrew(t, volume.Path)
	page := openEggy(t, volume)

	page.click(t, "Check")
	page.see(t, "heading", "3 upgrades waiting")
	page.click(t, "Upgrade everything")
	page.see(t, "text", "The bottle is gone")
	page.see(t, "heading", "1 upgrade waiting")

	const want = "update\nupgrade --formula alpha\nupgrade --formula gamma\n"
	if ran, err := os.ReadFile(calls); err != nil || string(ran) != want {
		t.Fatalf("brew ran with\n%s%v, want\n%s", ran, err, want)
	}
}
