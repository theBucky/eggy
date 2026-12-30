//go:build e2e

package install_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/testutil"
)

func TestStageTakesTheInstalledAppOutOfADiskImage(t *testing.T) {
	folder, wrapped := t.TempDir(), t.TempDir()
	image, archive := filepath.Join(wrapped, "release.dmg"), filepath.Join(folder, "release.crx3")

	testutil.Must(t, exec.Command("/usr/bin/hdiutil", "makehybrid", "-hfs", "-o", image, makeRelease(t)).Run())
	appstest.Zip(t, wrapped, archive)

	content, err := os.ReadFile(archive)
	testutil.Must(t, err)
	testutil.Must(t, os.WriteFile(archive, append([]byte("Cr24\x03\x00\x00\x00\x04\x00\x00\x00sign"), content...), 0o644))

	app := installedApp(t)
	work := os.TempDir()
	t.Cleanup(func() {
		attached, err := exec.Command("/usr/bin/hdiutil", "info").Output()
		testutil.Must(t, err)

		if strings.Contains(string(attached), work) {
			t.Fatalf("left an image attached in %s", work)
		}
	})

	_, err = stage(t, app, folder, "release.crx3")
	testutil.Must(t, err)
}
