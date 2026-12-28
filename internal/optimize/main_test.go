package optimize

import (
	"os"
	"testing"

	"github.com/egoist/mygo/apptest"
)

// The Trash needs a running app.
func TestMain(m *testing.M) {
	os.Exit(apptest.Run(m))
}
