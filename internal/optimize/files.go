package optimize

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/egoist/mygo"
)

func library(path string) string {
	return filepath.Join(os.Getenv("HOME"), "Library", path)
}

func readable(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}

	return file.Close()
}

func entries(folder string) ([]fs.DirEntry, error) {
	found, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	return found, err
}

func exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return false, nil
	}

	return err == nil, err
}

func trash(paths []string) error {
	for _, path := range paths {
		if err := mygo.Shell.TrashItem(path); err != nil {
			return err
		}
	}

	return nil
}
