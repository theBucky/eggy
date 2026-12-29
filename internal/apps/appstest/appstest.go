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
	"time"

	"howett.net/plist"
)

type App struct {
	ID         string
	Version    string
	Info       map[string]string
	Executable string
	// Without an explicit requirement, ad hoc signatures identify a single build.
	Requirement string
}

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
	Must(t, err)

	program, err := os.ReadFile(cmp.Or(a.Executable, "/usr/bin/true"))
	Must(t, err)

	Must(t, os.MkdirAll(filepath.Join(path, "Contents/MacOS"), 0o755))
	Must(t, os.WriteFile(executableOf(path), program, 0o755))
	Must(t, os.WriteFile(filepath.Join(path, "Contents/Info.plist"), encoded, 0o644))

	requirement := cmp.Or(a.Requirement, fmt.Sprintf("identifier %q", a.ID))
	run(t, "/usr/bin/codesign", "--force", "--sign", "-", "-r=designated => "+requirement, path)
}

func executableOf(app string) string {
	return filepath.Join(app, "Contents/MacOS/Sample")
}

func Zip(t testing.TB, folder, archive string) {
	t.Helper()
	run(t, "/usr/bin/ditto", "-c", "-k", folder, archive)
}

func DiskImage(t testing.TB, folder, archive string) {
	t.Helper()
	run(t, "/usr/bin/hdiutil", "makehybrid", "-quiet", "-hfs", "-o", archive, folder)
}

// macOS isolates the Trash by volume.
type Volume struct {
	Path  string
	trash string
}

func MakeVolume(t testing.TB) Volume {
	t.Helper()

	// ps reports resolved paths, but the temporary directory can be a symlink.
	folder, err := filepath.EvalSymlinks(t.TempDir())
	Must(t, err)

	image, path := filepath.Join(folder, "disk.sparseimage"), filepath.Join(folder, "volume")

	run(t, "/usr/bin/hdiutil", "create", "-size", "200m", "-fs", "HFS+", "-layout", "NONE", "-type", "SPARSE", image)
	run(t, "/usr/bin/hdiutil", "attach", image, "-mountpoint", path, "-nobrowse", "-owners", "on")
	t.Cleanup(func() { run(t, "/usr/bin/hdiutil", "detach", path, "-force") })

	return Volume{Path: path, trash: filepath.Join(path, ".Trashes", strconv.Itoa(os.Getuid()))}
}

func (v Volume) Folder(name string) Volume {
	v.Path = filepath.Join(v.Path, name)

	return v
}

func (v Volume) app() string {
	return filepath.Join(v.Path, "Applications/Sample.app")
}

func (v Volume) Trashed(name string) string {
	return filepath.Join(v.trash, name)
}

type Signer struct {
	Key     string
	private ed25519.PrivateKey
}

func MakeSigner(t testing.TB) Signer {
	t.Helper()

	public, private, err := ed25519.GenerateKey(rand.Reader)
	Must(t, err)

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

func Must(t testing.TB, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func Poll(t testing.TB, attempt func() error) {
	t.Helper()

	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if err := attempt(); err == nil {
			return
		} else if time.Now().After(deadline) {
			t.Fatal(err)
		}
	}
}
