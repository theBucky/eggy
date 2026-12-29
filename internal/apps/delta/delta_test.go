package delta_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/apps/delta"
)

type entry struct {
	content []byte
	mode    uint32
	link    string
}

type tree map[string]entry

func noise(seed string, length int) []byte {
	var content []byte

	for index := 0; len(content) < length; index++ {
		block := sha256.Sum256(fmt.Appendf(nil, "%s%d", seed, index))
		content = append(content, block[:]...)
	}

	return content[:length]
}

func edited(content []byte) []byte {
	content = slices.Clone(content)
	copy(content[1000:], "patched in place")

	return slices.Insert(content, 9000, []byte("inserted")...)
}

var (
	executable = noise("executable", 40_000)
	framework  = noise("framework", 20_000)
	moved      = noise("moved", 8000)
)

// `BinaryDelta create` from Sparkle 2.11.0 made the deltas in testdata from these two trees.
var before = tree{
	"Contents/Info.plist":                                    {content: []byte("<plist>1.0</plist>"), mode: 0o644},
	"Contents/MacOS/Sample":                                  {content: executable, mode: 0o755},
	"Contents/Resources/kept.txt":                            {content: []byte("kept"), mode: 0o644},
	"Contents/Resources/deleted.txt":                         {content: []byte("deleted"), mode: 0o644},
	"Contents/Resources/deleted/nested.txt":                  {content: []byte("nested"), mode: 0o644},
	"Contents/Resources/script.sh":                           {content: []byte("#!/bin/sh"), mode: 0o644},
	"Contents/Resources/becomes-link":                        {content: []byte("file"), mode: 0o644},
	"Contents/Resources/e\u0301.txt":                         {content: []byte("accent"), mode: 0o644},
	"Contents/Frameworks/Kit.framework/Versions/A/Kit":       {content: framework, mode: 0o755},
	"Contents/Frameworks/Kit.framework/Versions/A/moved.bin": {content: moved, mode: 0o644},
	"Contents/Frameworks/Kit.framework/Versions/Current":     {link: "A"},
}

var after = tree{
	"Contents/Info.plist":                                    {content: []byte("<plist>2.0</plist>"), mode: 0o644},
	"Contents/MacOS/Sample":                                  {content: edited(executable), mode: 0o755},
	"Contents/Resources/kept.txt":                            {content: []byte("kept"), mode: 0o644},
	"Contents/Resources/script.sh":                           {content: []byte("#!/bin/sh"), mode: 0o755},
	"Contents/Resources/becomes-link":                        {link: "kept.txt"},
	"Contents/Resources/e\u0301.txt":                         {content: []byte("accent, changed"), mode: 0o644},
	"Contents/Resources/added/empty":                         {mode: syscall.S_IFDIR | 0o755},
	"Contents/Resources/added/new.txt":                       {content: []byte("new"), mode: 0o644},
	"Contents/Frameworks/Kit.framework/Versions/B/Kit":       {content: edited(framework), mode: 0o755},
	"Contents/Frameworks/Kit.framework/Versions/B/moved.bin": {content: moved, mode: 0o644},
	"Contents/Frameworks/Kit.framework/Versions/Current":     {link: "B"},
}

func write(t *testing.T, root string, files tree) {
	t.Helper()

	for relative, file := range files {
		path := filepath.Join(root, relative)

		appstest.Must(t, os.MkdirAll(filepath.Dir(path), 0o755))

		switch {
		case file.link != "":
			appstest.Must(t, os.Symlink(file.link, path))
			continue
		case file.mode&syscall.S_IFDIR != 0:
			appstest.Must(t, os.Mkdir(path, 0o755))
		default:
			appstest.Must(t, os.WriteFile(path, file.content, 0o644))
		}

		appstest.Must(t, syscall.Chmod(path, file.mode&0o7777))
	}

	// The deltas hash the modes of folders too, whatever the umask here.
	appstest.Must(t, filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}

		return os.Chmod(path, 0o755)
	}))
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()

	entries := map[string]string{}

	appstest.Must(t, filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == root {
			return err
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		described := info.Mode().String()

		switch {
		case info.Mode().IsRegular():
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}

			described += " " + base64.StdEncoding.EncodeToString(content)
		case info.Mode()&fs.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}

			described = "-> " + link
		}

		entries[strings.TrimPrefix(path, root)] = described

		return nil
	}))

	return entries
}

func TestApplyMakesTheRelease(t *testing.T) {
	for _, name := range []string{"v3-lz4", "v3-lzfse", "v4-lzma", "v4-zlib"} {
		t.Run(name, func(t *testing.T) {
			work := t.TempDir()
			installed, release, replacement := filepath.Join(work, "installed.app"), filepath.Join(work, "release.app"), filepath.Join(work, "replacement.app")

			write(t, installed, before)
			write(t, release, after)
			appstest.Must(t, delta.Apply(t.Context(), installed, filepath.Join("testdata", name+".delta"), replacement))

			if got, want := snapshot(t, replacement), snapshot(t, release); !maps.Equal(got, want) {
				t.Fatalf("got %v, want %v", got, want)
			}
		})
	}
}

func TestApplyRefusesAnotherBuild(t *testing.T) {
	work := t.TempDir()
	installed := filepath.Join(work, "installed.app")

	write(t, installed, before)
	appstest.Must(t, os.Chmod(filepath.Join(installed, "Contents/Resources/kept.txt"), 0o600))

	err := delta.Apply(t.Context(), installed, "testdata/v4-lzma.delta", filepath.Join(work, "replacement.app"))
	if err == nil || err.Error() != "The delta doesn't patch the installed build." {
		t.Fatalf("got %v", err)
	}
}

func TestApplyRejectsADeltaThatEndsEarly(t *testing.T) {
	for _, name := range []string{"v3-lz4", "v3-lzfse", "v4-lzma", "v4-zlib"} {
		t.Run(name, func(t *testing.T) {
			work := t.TempDir()
			installed, cut := filepath.Join(work, "installed.app"), filepath.Join(work, "cut.delta")

			write(t, installed, before)
			original := snapshot(t, installed)

			content, err := os.ReadFile(filepath.Join("testdata", name+".delta"))
			appstest.Must(t, err)
			appstest.Must(t, os.WriteFile(cut, content[:len(content)*5/9], 0o644))

			err = delta.Apply(t.Context(), installed, cut, filepath.Join(work, "replacement.app"))
			if err == nil || err.Error() != "The delta is corrupt." {
				t.Fatalf("got %v", err)
			}

			if !maps.Equal(snapshot(t, installed), original) {
				t.Fatal("the installed app changed")
			}
		})
	}
}

func compress(t *testing.T, operation string, content []byte) []byte {
	t.Helper()

	command := exec.Command("/usr/bin/compression_tool", operation, "-a", "zlib")
	command.Stdin = bytes.NewReader(content)

	output, err := command.Output()
	appstest.Must(t, err)

	return output
}

// Apply runs before the delta is verified, so a forged one must not reach other files.
func TestApplyStaysInsideTheApp(t *testing.T) {
	const extract = 2

	content, err := os.ReadFile("testdata/v4-zlib.delta")
	appstest.Must(t, err)

	// The version, both hashes, and the date.
	header := compress(t, "-decode", content[6:])[:52]

	forge := func(outside string, paths ...string) []byte {
		list := strings.Join(paths, "\x00") + "\x00"

		forged := slices.Clone(header)
		forged = binary.LittleEndian.AppendUint64(forged, uint64(len(list)))
		forged = append(forged, list...)
		forged = append(forged, extract)
		forged = binary.LittleEndian.AppendUint16(forged, syscall.S_IFLNK|0o755)
		forged = binary.LittleEndian.AppendUint16(forged, uint16(len(outside)))
		forged = append(forged, extract)
		forged = binary.LittleEndian.AppendUint16(forged, syscall.S_IFREG|0o644)
		forged = binary.LittleEndian.AppendUint64(forged, uint64(len("forged")))
		forged = append(forged, 0)
		forged = append(forged, outside+"forged"...)

		return append(slices.Clone(content[:6]), compress(t, "-encode", forged)...)
	}

	for _, test := range []struct {
		paths   []string
		message string
	}{
		{[]string{"/link", "/link/planted"}, "The delta writes through a link at /link/planted."},
		{[]string{"link", "link/planted"}, "The delta writes through a link at link/planted."},
		{[]string{"/link", "/../outside/planted"}, "The delta reaches outside the app."},
	} {
		t.Run(test.paths[1], func(t *testing.T) {
			work := t.TempDir()
			installed, forged, outside := filepath.Join(work, "installed.app"), filepath.Join(work, "forged.delta"), filepath.Join(work, "outside")

			write(t, installed, before)
			appstest.Must(t, os.Mkdir(outside, 0o755))
			appstest.Must(t, os.WriteFile(forged, forge(outside, test.paths...), 0o644))

			err := delta.Apply(t.Context(), installed, forged, filepath.Join(work, "replacement.app"))
			if err == nil || err.Error() != test.message {
				t.Fatalf("got %v", err)
			}

			if planted := snapshot(t, outside); len(planted) > 0 {
				t.Fatalf("planted %v", planted)
			}
		})
	}
}
