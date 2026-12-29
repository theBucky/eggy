//go:build !e2e

package trash

import "github.com/egoist/mygo"

func Move(path string) error {
	return mygo.Shell.TrashItem(path)
}
