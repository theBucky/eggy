//go:build e2e

package trash

import (
	"os"
	"path/filepath"
)

// macOS ignores HOME and uses the Trash of the logged-in user.
func Move(path string) error {
	folder := filepath.Join(os.Getenv("HOME"), ".Trash")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}

	return os.Rename(path, filepath.Join(folder, filepath.Base(path)))
}
