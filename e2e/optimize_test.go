//go:build e2e

package e2e

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/theBucky/eggy/internal/testutil"
)

func TestOptimizeTrashesOldSavedStates(t *testing.T) {
	t.Parallel()
	home := testutil.Home(t)
	states := filepath.Join(home, "Library/Saved Application State")
	old, recent := filepath.Join(states, "old.savedState"), filepath.Join(states, "recent.savedState")
	aged := time.Now().Add(-31 * 24 * time.Hour)

	testutil.Must(t, os.MkdirAll(old, 0o755))
	testutil.Must(t, os.WriteFile(filepath.Join(old, "data"), []byte("windows"), 0o644))
	testutil.Must(t, os.MkdirAll(recent, 0o755))
	testutil.Must(t, os.Chtimes(old, aged, aged))

	page := openEggy(t, home)

	page.navigate(t, "Optimize")
	page.click(t, "Run")
	page.see(t, "text", "Moved 1 saved state to the Trash.")
	page.see(t, "heading", "Applied 1 optimization")

	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old state still present: %v", err)
	}
	if _, err := os.Stat(recent); err != nil {
		t.Fatal(err)
	}
	trashed := testutil.Trashed(home, "old.savedState")
	testutil.ExpectFile(t, filepath.Join(trashed, "data"), "windows")
}
