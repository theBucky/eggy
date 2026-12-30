//go:build e2e

package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/theBucky/eggy/internal/testutil"
)

const brew = `#!/bin/sh
cd "$(dirname "$0")" || exit
if [ "$*" = "info --json=v2 --installed" ]; then exec cat installed.json; fi
echo "$*" >> calls
mkdir lock 2>/dev/null || { echo "Error: Another brew upgrade is running" >&2; exit 1; }
trap 'rmdir lock' EXIT
case "$*" in
  update) cp outdated.json installed.json ;;
  "upgrade --formula alpha")
    echo "==> Upgrading alpha and beta"
    read -r reply < gate || exit 1
    cp upgraded.json installed.json ;;
  "upgrade --formula gamma")
    if [ -f failed ]; then cp current.json installed.json; exit; fi
    touch failed
    echo "==> Upgrading" >&2; echo "Error: The bottle is gone" >&2; exit 1 ;;
  *) exit 2 ;;
esac
`

func installBrew(t *testing.T, bin string) {
	t.Helper()

	testutil.Must(t, os.Mkdir(bin, 0o755))
	testutil.Must(t, os.WriteFile(filepath.Join(bin, "brew"), []byte(brew), 0o755))

	inventory := func(file, latest, alpha, beta, gamma string) {
		formula := func(name, version string) string {
			return fmt.Sprintf(`{
				"name": %q, "full_name": %q, "versions": {"stable": %q},
				"installed": [{"version": %q, "installed_on_request": %t}],
				"pinned": false, "outdated": %t
			}`, name, name, latest, version, name != "beta", version != latest)
		}
		data := fmt.Appendf(nil, `{"formulae": [%s, %s, %s], "casks": []}`,
			formula("alpha", alpha), formula("beta", beta), formula("gamma", gamma))
		testutil.Must(t, os.WriteFile(filepath.Join(bin, file), data, 0o644))
	}

	inventory("installed.json", "1.0", "1.0", "1.0", "1.0")
	inventory("outdated.json", "2.0", "1.0", "1.0", "1.0")
	inventory("upgraded.json", "2.0", "2.0", "2.0", "1.0")
	inventory("current.json", "2.0", "2.0", "2.0", "2.0")
}

func TestUpgradeAllSkipsUpdatedDependenciesAndRetriesOnlyTheFailure(t *testing.T) {
	t.Parallel()
	home := testutil.Home(t)
	bin := filepath.Join(home, "bin")
	installBrew(t, bin)
	gate := testutil.Gate(t, bin)
	page := openEggy(t, home)

	page.click(t, "Check")
	page.see(t, "heading", "3 upgrades waiting")
	page.click(t, "Upgrade all")
	page.see(t, "text", "Queued")
	page.click(t, "alpha")
	page.see(t, "text", "Upgrading alpha and beta")
	_, err := gate.WriteString("continue\n")
	testutil.Must(t, err)
	page.navigate(t, "Home")
	page.see(t, "text", "The bottle is gone")
	page.see(t, "heading", "1 item needs attention")
	page.click(t, "Retry")
	page.see(t, "heading", "Everything is up to date")

	const want = "update\nupgrade --formula alpha\nupgrade --formula gamma\nupgrade --formula gamma\n"
	testutil.ExpectFile(t, filepath.Join(bin, "calls"), want)
}
