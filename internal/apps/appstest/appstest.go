// Package appstest makes the sample apps, archives, and keys that tests upgrade with.
package appstest

import (
	"cmp"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"

	"howett.net/plist"
)

type App struct {
	ID      string
	Version string
	// Info adds to the strings of Info.plist.
	Info map[string]string
	// Executable is the program that the app runs, /usr/bin/true when empty.
	Executable string
	// Requirement is what the signature asks of every release, the same ID when empty. An ad hoc
	// signature would otherwise tie the app to one exact build.
	Requirement string
}

// Make writes a signed app.
func (a App) Make(t testing.TB, path string) {
	t.Helper()

	info := map[string]any{
		"CFBundleIdentifier":         a.ID,
		"CFBundleName":               "Sample",
		"CFBundleExecutable":         "Sample",
		"CFBundlePackageType":        "APPL",
		"CFBundleShortVersionString": a.Version,
		"CFBundleVersion":            a.Version,
		"LSUIElement":                true,
	}
	for key, value := range a.Info {
		info[key] = value
	}

	encoded, err := plist.Marshal(info, plist.XMLFormat)
	must(t, err)

	program, err := os.ReadFile(cmp.Or(a.Executable, "/usr/bin/true"))
	must(t, err)

	must(t, os.MkdirAll(filepath.Join(path, "Contents/MacOS"), 0o755))
	must(t, os.WriteFile(filepath.Join(path, "Contents/MacOS/Sample"), program, 0o755))
	must(t, os.WriteFile(filepath.Join(path, "Contents/Info.plist"), encoded, 0o644))

	requirement := cmp.Or(a.Requirement, fmt.Sprintf("identifier %q", a.ID))
	run(t, "/usr/bin/codesign", "--force", "--sign", "-", "-r=designated => "+requirement, path)
}

// Zip archives what the folder holds.
func Zip(t testing.TB, folder, archive string) {
	t.Helper()
	run(t, "/usr/bin/ditto", "-c", "-k", folder, archive)
}

// DiskImage makes a disk image that holds what the folder holds.
func DiskImage(t testing.TB, folder, archive string) {
	t.Helper()
	run(t, "/usr/bin/hdiutil", "makehybrid", "-quiet", "-hfs", "-o", archive, folder)
}

// Volume is a scratch disk. macOS trashes its files in a Trash of its own, which keeps tests out of
// the user's.
type Volume struct {
	Path  string
	Trash string
}

func MakeVolume(t testing.TB) Volume {
	t.Helper()

	// Processes are listed by their real path, and the temporary folder is behind a link.
	folder, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)

	image, path := filepath.Join(folder, "disk.sparseimage"), filepath.Join(folder, "volume")

	run(t, "/usr/bin/hdiutil", "create", "-size", "200m", "-fs", "HFS+", "-layout", "NONE", "-type", "SPARSE", image)
	run(t, "/usr/bin/hdiutil", "attach", image, "-mountpoint", path, "-nobrowse", "-owners", "on")
	t.Cleanup(func() { run(t, "/usr/bin/hdiutil", "detach", path, "-force") })

	return Volume{Path: path, Trash: filepath.Join(path, ".Trashes", strconv.Itoa(os.Getuid()))}
}

type Signer struct {
	// Key is the base64 public key that an app names in SUPublicEDKey.
	Key     string
	private ed25519.PrivateKey
}

func MakeSigner(t testing.TB) Signer {
	t.Helper()

	public, private, err := ed25519.GenerateKey(rand.Reader)
	must(t, err)

	return Signer{Key: base64.StdEncoding.EncodeToString(public), private: private}
}

func (s Signer) Sign(content []byte) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(s.private, content))
}

func run(t testing.TB, path string, args ...string) {
	t.Helper()

	if output, err := exec.Command(path, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %q: %v\n%s", path, args, err, output)
	}
}

func must(t testing.TB, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}
