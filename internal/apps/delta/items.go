package delta

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/theBucky/eggy/internal/command"
)

const (
	deletes = 1 << iota
	extracts
	setsPermissions
	diffs
	clones
)

const permissions = 0o7777

type item struct {
	path     string
	commands uint64
	mode     uint16
	length   uint64
	source   string
}

func readItems(r *reader) ([]item, error) {
	length, err := r.uint(8)
	if err != nil {
		return nil, err
	}

	list, err := r.take(length)
	if err != nil {
		return nil, err
	}

	paths := strings.Split(string(list), "\x00")
	paths = paths[:len(paths)-1]

	for _, path := range paths {
		if slices.Contains(strings.Split(path, "/"), "..") {
			return nil, errors.New("The delta reaches outside the app.")
		}
	}

	if len(paths) == 0 {
		return nil, nil
	}

	var items []item

	for {
		commands, err := r.uint(1)
		if err != nil {
			return nil, err
		}

		if commands == 0 {
			return items, nil
		}

		if len(items) == len(paths) {
			return nil, errCorrupt
		}

		path := paths[len(items)]
		next := item{path: path, commands: commands, source: path}
		writes := commands & (clones | diffs)

		if commands&setsPermissions != 0 || writes == 0 && commands&extracts != 0 {
			mode, err := r.uint(2)
			if err != nil {
				return nil, err
			}

			next.mode = uint16(mode)
		}

		if commands&clones != 0 {
			index, err := r.uint(4)
			if err != nil {
				return nil, err
			}

			if index >= uint64(len(paths)) {
				return nil, errCorrupt
			}

			next.source = paths[index]
		}

		var lengthSize uint64

		switch {
		case commands&diffs != 0:
			lengthSize = 8
		case writes != 0 || commands&extracts == 0:
		case next.mode&syscall.S_IFMT == syscall.S_IFREG:
			lengthSize = 8
		case next.mode&syscall.S_IFMT == syscall.S_IFLNK:
			lengthSize = 2
		}

		if next.length, err = r.uint(lengthSize); err != nil {
			return nil, err
		}

		items = append(items, next)
	}
}

func applyItems(ctx context.Context, r *reader, installed, destination string) error {
	items, err := readItems(r)
	if err != nil {
		return err
	}

	for _, item := range items {
		if err := item.apply(ctx, r, installed, destination); err != nil {
			return err
		}
	}

	return nil
}

func (i item) apply(ctx context.Context, r *reader, installed, destination string) error {
	if err := i.refuseLinks(destination); err != nil {
		return err
	}

	path := filepath.Join(destination, i.path)
	source := filepath.Join(installed, i.source)

	if i.commands&(deletes|diffs|clones) != 0 {
		if err := os.RemoveAll(path); err != nil {
			return err
		}
	}

	switch {
	case i.commands&diffs != 0:
		if err := i.patch(r, source, path); err != nil {
			return err
		}
	case i.commands&clones != 0:
		if _, err := (command.Command{Path: "/usr/bin/ditto", Args: []string{source, path}}).Output(ctx); err != nil {
			return err
		}
	case i.commands&extracts != 0:
		if err := i.extract(r, path); err != nil {
			return err
		}
	}

	if i.commands&setsPermissions == 0 {
		return nil
	}

	mode, err := modeOf(path)
	if err != nil || mode&syscall.S_IFMT == syscall.S_IFLNK {
		return err
	}

	return syscall.Chmod(path, uint32(i.mode&permissions))
}

func (i item) refuseLinks(destination string) error {
	folder := destination

	for name := range strings.SplitSeq(filepath.Dir(i.path), "/") {
		folder = filepath.Join(folder, name)

		mode, err := modeOf(folder)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}

		if err != nil {
			return err
		}

		if mode&syscall.S_IFMT == syscall.S_IFLNK {
			return fmt.Errorf("The delta writes through a link at %s.", i.path)
		}
	}

	return nil
}

func (i item) patch(r *reader, source, path string) error {
	patch, err := r.take(i.length)
	if err != nil {
		return err
	}

	old, err := os.ReadFile(source)
	if err != nil {
		return err
	}

	patched, err := bspatch(old, patch)
	if err != nil {
		return err
	}

	mode, err := modeOf(source)
	if err != nil {
		return err
	}

	return write(path, patched, mode)
}

func (i item) extract(r *reader, path string) error {
	content, err := r.take(i.length)
	if err != nil {
		return err
	}

	switch i.mode & syscall.S_IFMT {
	case syscall.S_IFLNK:
		if err := os.RemoveAll(path); err != nil {
			return err
		}

		return os.Symlink(string(content), path)
	case syscall.S_IFDIR:
		if err := os.Mkdir(path, 0o755); err != nil {
			return err
		}

		return syscall.Chmod(path, uint32(i.mode&permissions))
	case syscall.S_IFREG:
		if err := os.RemoveAll(path); err != nil {
			return err
		}

		return write(path, content, i.mode)
	}

	return nil
}

func write(path string, content []byte, mode uint16) error {
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return err
	}

	return syscall.Chmod(path, uint32(mode&permissions))
}

// modeOf keeps the mode as the file system and Sparkle encode it, which fs.FileMode does not.
func modeOf(path string) (uint16, error) {
	var stat syscall.Stat_t
	if err := syscall.Lstat(path, &stat); err != nil {
		return 0, &fs.PathError{Op: "lstat", Path: path, Err: err}
	}

	return stat.Mode, nil
}
