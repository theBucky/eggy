//go:build e2e

package install_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
)

func TestStageTakesTheInstalledAppOutOfADiskImage(t *testing.T) {
	folder, wrapped := t.TempDir(), t.TempDir()
	image, archive := filepath.Join(wrapped, "release.dmg"), filepath.Join(folder, "release.crx3")

	appstest.Must(t, exec.Command("/usr/bin/hdiutil", "makehybrid", "-hfs", "-o", image, makeRelease(t)).Run())
	appstest.Zip(t, wrapped, archive)

	content, err := os.ReadFile(archive)
	appstest.Must(t, err)
	appstest.Must(t, os.WriteFile(archive, append([]byte("Cr24\x03\x00\x00\x00\x04\x00\x00\x00sign"), content...), 0o644))

	_, _, err = stage(t, folder, "release.crx3")
	appstest.Must(t, err)

	attached, err := exec.Command("/usr/bin/hdiutil", "info").Output()
	appstest.Must(t, err)

	if strings.Contains(string(attached), os.TempDir()) {
		t.Fatalf("left an image attached:\n%s", attached)
	}
}
