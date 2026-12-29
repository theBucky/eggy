package optimize

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/theBucky/eggy/internal/trash"
)

func library(path string) string {
	return filepath.Join(os.Getenv("HOME"), "Library", path)
}

func readable(path string) (fs.FileInfo, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return file.Stat()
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

func moveToTrash(paths []string, none, moved string) (Outcome, error) {
	if len(paths) == 0 {
		return Outcome{Status: Unchanged, Message: none}, nil
	}

	for _, path := range paths {
		if err := trash.Move(path); err != nil {
			return Outcome{}, err
		}
	}

	return Outcome{Status: Applied, Message: moved}, nil
}
