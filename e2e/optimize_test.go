//go:build e2e

package e2e

import (
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
)

func TestOptimizeReportsWhatATaskFound(t *testing.T) {
	page := openEggy(t, appstest.MakeVolume(t))

	page.navigate(t, "Optimize")
	page.see(t, "heading", "Not optimized yet")
	page.see(t, "text", "Move window states saved over 30 days ago to the Trash.")
	page.click(t, "Run")
	page.see(t, "text", "No saved states older than 30 days.")
	page.see(t, "heading", "Nothing to optimize")
}
