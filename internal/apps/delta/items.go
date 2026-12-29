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

	"github.com/theBucky/eggy/internal/apps/bundle"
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
	source   string
	content  []byte
}

func readItems(r *reader) ([]item, error) {
	list := string(r.take(r.uint(8)))
	paths := strings.Split(list, "\x00")
	paths = paths[:len(paths)-1]

	for _, path := range paths {
		if slices.Contains(strings.Split(path, "/"), "..") {
			return nil, errors.New("The delta reaches outside the app.")
		}
	}

	if len(paths) == 0 {
		return nil, r.err
	}

	var (
		items   []item
		lengths []uint64
	)

	for {
		commands := r.uint(1)
		if commands == 0 {
			break
		}

		if len(items) == len(paths) {
			return nil, errCorrupt
		}

		path := paths[len(items)]
		next := item{path: path, commands: commands, source: path}
		writes := commands & (clones | diffs)

		if commands&setsPermissions != 0 || writes == 0 && commands&extracts != 0 {
			next.mode = uint16(r.uint(2))
		}

		if commands&clones != 0 {
			index := r.uint(4)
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

		items, lengths = append(items, next), append(lengths, r.uint(lengthSize))
	}

	for index, length := range lengths {
		items[index].content = r.take(length)
	}

	return items, r.err
}

func (i item) apply(ctx context.Context, installed, destination string) error {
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
		if err := i.patch(source, path); err != nil {
			return err
		}
	case i.commands&clones != 0:
		if err := bundle.Copy(ctx, source, path); err != nil {
			return err
		}
	case i.commands&extracts != 0:
		if err := i.extract(path); err != nil {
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

func (i item) patch(source, path string) error {
	old, err := os.ReadFile(source)
	if err != nil {
		return err
	}

	patched, err := bspatch(old, i.content)
	if err != nil {
		return err
	}

	mode, err := modeOf(source)
	if err != nil {
		return err
	}

	return write(path, patched, mode)
}

func (i item) extract(path string) error {
	switch i.mode & syscall.S_IFMT {
	case syscall.S_IFLNK:
		if err := os.RemoveAll(path); err != nil {
			return err
		}

		return os.Symlink(string(i.content), path)
	case syscall.S_IFDIR:
		if err := os.Mkdir(path, 0o755); err != nil {
			return err
		}

		return syscall.Chmod(path, uint32(i.mode&permissions))
	case syscall.S_IFREG:
		if err := os.RemoveAll(path); err != nil {
			return err
		}

		return write(path, i.content, i.mode)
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
