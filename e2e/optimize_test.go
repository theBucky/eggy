//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/theBucky/eggy/internal/apps/appstest"
)

func TestOptimizeTrashesOldSavedStates(t *testing.T) {
	volume := appstest.MakeVolume(t)
	states := filepath.Join(volume.Path, "Library/Saved Application State")
	old, recent := filepath.Join(states, "old.savedState"), filepath.Join(states, "recent.savedState")
	aged := time.Now().Add(-31 * 24 * time.Hour)

	appstest.Must(t, os.MkdirAll(old, 0o755))
	appstest.Must(t, os.MkdirAll(recent, 0o755))
	appstest.Must(t, os.Chtimes(old, aged, aged))

	page := openEggy(t, volume)

	page.navigate(t, "Optimize")
	page.click(t, "Run")
	page.see(t, "text", "Moved 1 saved state to the Trash.")
	page.see(t, "heading", "Applied 1 optimization")

	for path, want := range map[string]bool{old: false, recent: true, volume.Trashed("old.savedState"): true} {
		if _, err := os.Stat(path); (err == nil) != want {
			t.Errorf("%s exists: %t, want %t", path, !want, want)
		}
	}
}
