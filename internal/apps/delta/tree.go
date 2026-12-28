package delta

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"hash"
	"hash/crc32"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/text/unicode/norm"
)

// The numbers that fts(3) gives the types of entries, which Sparkle hashes.
const (
	ftsDirectory = 1
	ftsFile      = 8
	ftsLink      = 12
)

// crcSum pads a CRC-32 to the 8 little-endian bytes that Sparkle hashes.
type crcSum struct {
	hash.Hash32
}

func (c crcSum) Sum(b []byte) []byte {
	return binary.LittleEndian.AppendUint64(b, uint64(c.Sum32()))
}

func newSum(version uint64) hash.Hash {
	if version == 4 {
		return crcSum{crc32.NewIEEE()}
	}

	return sha1.New()
}

// hashTree returns the 20 bytes that identify the contents of an app in a delta of the version.
func hashTree(root string, version uint64) ([]byte, error) {
	tree := newSum(version)

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		// Sparkle leaves out a custom folder icon.
		if relative := strings.TrimPrefix(path, root); err != nil || relative == "" || relative == "/Icon\r" {
			return err
		}

		mode, err := modeOf(path)
		if err != nil {
			return err
		}

		contents := newSum(version)
		var kind uint16

		switch mode & syscall.S_IFMT {
		case syscall.S_IFDIR:
			kind = ftsDirectory
		case syscall.S_IFREG:
			kind = ftsFile

			if err := hashFile(contents, path, version); err != nil {
				return err
			}
		case syscall.S_IFLNK:
			kind, mode = ftsLink, 0o755

			link, err := os.Readlink(path)
			if err != nil {
				return err
			}

			io.WriteString(contents, link)
		default:
			return nil
		}

		switch {
		case kind != ftsDirectory:
			tree.Write(contents.Sum(nil))
		case version == 3:
			tree.Write(bytes.Repeat([]byte{0xdd}, sha1.Size))
		}

		tree.Write(norm.NFD.Bytes([]byte(strings.TrimPrefix(path, root))))
		tree.Write(binary.LittleEndian.AppendUint16(nil, kind))
		tree.Write(binary.LittleEndian.AppendUint16(nil, mode&permissions))

		return nil
	})

	digest := make([]byte, sha1.Size)
	copy(digest, tree.Sum(nil))

	return digest, err
}

func hashFile(contents hash.Hash, path string, version uint64) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	if version == 4 {
		stat, err := file.Stat()
		if err != nil {
			return err
		}

		contents.Write(binary.LittleEndian.AppendUint64(nil, uint64(stat.Size())))
	}

	_, err = io.Copy(contents, file)

	return err
}
