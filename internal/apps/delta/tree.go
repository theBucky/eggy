package delta

import (
	"crypto/sha1"
	"encoding/binary"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/text/unicode/norm"
)

// Sparkle hashes the numbers that fts(3) gives the types of entries.
const (
	ftsDirectory = 1
	ftsFile      = 8
	ftsLink      = 12
)

func (f format) hashTree(root string) ([]byte, error) {
	tree := f.newSum()

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		// Sparkle leaves out a custom folder icon.
		relative := strings.TrimPrefix(path, root)
		if err != nil || relative == "" || relative == "/Icon\r" {
			return err
		}

		mode, err := modeOf(path)
		if err != nil {
			return err
		}

		var kind uint16

		contents := f.folderSum

		switch mode & syscall.S_IFMT {
		case syscall.S_IFDIR:
			kind = ftsDirectory
		case syscall.S_IFREG:
			kind = ftsFile

			if contents, err = f.hashFile(path); err != nil {
				return err
			}
		case syscall.S_IFLNK:
			kind, mode = ftsLink, 0o755

			link, err := os.Readlink(path)
			if err != nil {
				return err
			}

			target := f.newSum()
			io.WriteString(target, link)
			contents = target.Sum(nil)
		default:
			return nil
		}

		tree.Write(contents)
		tree.Write(norm.NFD.Bytes([]byte(relative)))
		tree.Write(binary.LittleEndian.AppendUint16(nil, kind))
		tree.Write(binary.LittleEndian.AppendUint16(nil, mode&permissions))

		return nil
	})

	digest := make([]byte, sha1.Size)
	copy(digest, tree.Sum(nil))

	return digest, err
}

func (f format) hashFile(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	contents := f.newSum()

	if f.hashesSize {
		stat, err := file.Stat()
		if err != nil {
			return nil, err
		}

		contents.Write(binary.LittleEndian.AppendUint64(nil, uint64(stat.Size())))
	}

	if _, err := io.Copy(contents, file); err != nil {
		return nil, err
	}

	return contents.Sum(nil), nil
}
