package delta_test

import (
	"bytes"
	"crypto/sha256"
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

	"github.com/theBucky/eggy/internal/apps/delta"
	"github.com/theBucky/eggy/internal/testutil"
)

type entry struct {
	content []byte
	mode    fs.FileMode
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

// Sparkle 2.11.0 generated the fixtures from these trees with `BinaryDelta create`.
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
	"Contents/Resources/added/empty":                         {mode: fs.ModeDir | 0o755},
	"Contents/Resources/added/new.txt":                       {content: []byte("new"), mode: 0o644},
	"Contents/Frameworks/Kit.framework/Versions/B/Kit":       {content: edited(framework), mode: 0o755},
	"Contents/Frameworks/Kit.framework/Versions/B/moved.bin": {content: moved, mode: 0o644},
	"Contents/Frameworks/Kit.framework/Versions/Current":     {link: "B"},
}

func write(t *testing.T, root string, files tree) {
	t.Helper()

	for relative, file := range files {
		path := filepath.Join(root, relative)

		testutil.Must(t, os.MkdirAll(filepath.Dir(path), 0o755))

		switch {
		case file.link != "":
			testutil.Must(t, os.Symlink(file.link, path))
			continue
		case file.mode&fs.ModeDir != 0:
			testutil.Must(t, os.Mkdir(path, 0o755))
		default:
			testutil.Must(t, os.WriteFile(path, file.content, 0o644))
		}

		testutil.Must(t, os.Chmod(path, file.mode.Perm()))
	}

	// Sparkle hashes directory modes, which depend on the local umask.
	testutil.Must(t, filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}

		return os.Chmod(path, 0o755)
	}))
}

func expectTree(t *testing.T, root string, want tree) {
	t.Helper()
	remaining := maps.Clone(want)
	for path := range want {
		for dir := filepath.Dir(path); dir != "."; dir = filepath.Dir(dir) {
			remaining[dir] = entry{mode: fs.ModeDir | 0o755}
		}
	}

	files := os.DirFS(root)
	testutil.Must(t, fs.WalkDir(files, ".", func(path string, file fs.DirEntry, err error) error {
		if err != nil || path == "." {
			return err
		}

		expected, ok := remaining[path]
		if !ok {
			return fmt.Errorf("unexpected %s in %s", path, root)
		}
		delete(remaining, path)

		if expected.link != "" {
			link, err := fs.ReadLink(files, path)
			if err == nil && link != expected.link {
				return fmt.Errorf("%s links to %q, want %q", path, link, expected.link)
			}
			return err
		}

		info, err := file.Info()
		if err != nil {
			return err
		}
		if info.Mode() != expected.mode {
			return fmt.Errorf("%s mode %s, want %s", path, info.Mode(), expected.mode)
		}
		if file.IsDir() {
			return nil
		}

		data, err := fs.ReadFile(files, path)
		if err == nil && !bytes.Equal(data, expected.content) {
			return fmt.Errorf("wrong contents in %s (%d bytes, expected %d)", path, len(data), len(expected.content))
		}
		return err
	}))
	if len(remaining) > 0 {
		t.Fatalf("missing from %s: %v", root, slices.Sorted(maps.Keys(remaining)))
	}
}

func TestApplySparkleDeltas(t *testing.T) {
	for _, name := range []string{"v3-lz4", "v3-lzfse", "v4-lzma", "v4-zlib"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			work := t.TempDir()
			installed, cut := filepath.Join(work, "installed.app"), filepath.Join(work, "cut.delta")
			write(t, installed, before)
			archive := filepath.Join("testdata", name+".delta")
			content, err := os.ReadFile(archive)
			testutil.Must(t, err)
			testutil.Must(t, os.WriteFile(cut, content[:len(content)/2], 0o644))
			err = delta.Apply(t.Context(), installed, cut, filepath.Join(work, "partial.app"))
			if err == nil || err.Error() != "The delta is corrupt." {
				t.Fatalf("truncated patch: %v", err)
			}
			expectTree(t, installed, before)

			replacement := filepath.Join(work, "replacement.app")
			testutil.Must(t, delta.Apply(t.Context(), installed, archive, replacement))
			expectTree(t, replacement, after)
			expectTree(t, installed, before)
		})
	}
}

func TestApplyRefusesAnotherBuild(t *testing.T) {
	work := t.TempDir()
	installed := filepath.Join(work, "installed.app")

	write(t, installed, before)
	testutil.Must(t, os.Chmod(filepath.Join(installed, "Contents/Resources/kept.txt"), 0o600))

	err := delta.Apply(t.Context(), installed, "testdata/v4-lzma.delta", filepath.Join(work, "replacement.app"))
	if err == nil || err.Error() != "The delta doesn't patch the installed build." {
		t.Fatalf("got %v", err)
	}
}

func compress(t *testing.T, operation string, content []byte) []byte {
	t.Helper()

	command := exec.Command("/usr/bin/compression_tool", operation, "-a", "zlib")
	command.Stdin = bytes.NewReader(content)

	output, err := command.Output()
	testutil.Must(t, err)

	return output
}

func TestApplyStaysInsideTheApp(t *testing.T) {
	const extract = 2

	content, err := os.ReadFile("testdata/v4-zlib.delta")
	testutil.Must(t, err)

	// Sparkle v4 stores 4 version bytes, two 20-byte hashes and an 8-byte creation date.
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
			testutil.Must(t, os.Mkdir(outside, 0o755))
			testutil.Must(t, os.WriteFile(forged, forge(outside, test.paths...), 0o644))

			err := delta.Apply(t.Context(), installed, forged, filepath.Join(work, "replacement.app"))
			if err == nil || err.Error() != test.message {
				t.Fatalf("got %v", err)
			}

			expectTree(t, outside, tree{})
			expectTree(t, installed, before)
		})
	}
}
