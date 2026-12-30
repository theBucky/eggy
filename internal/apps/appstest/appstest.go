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
	"testing"

	"github.com/theBucky/eggy/internal/testutil"
	"howett.net/plist"
)

type App struct {
	ID         string
	Version    string
	info       map[string]string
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
	for key, value := range a.info {
		info[key] = value
	}

	encoded, err := plist.Marshal(info, plist.XMLFormat)
	testutil.Must(t, err)

	program, err := os.ReadFile(cmp.Or(a.Executable, "/usr/bin/true"))
	testutil.Must(t, err)

	testutil.Must(t, os.MkdirAll(filepath.Join(path, "Contents/MacOS"), 0o755))
	testutil.Must(t, os.WriteFile(executableOf(path), program, 0o755))
	testutil.Must(t, os.WriteFile(filepath.Join(path, "Contents/Info.plist"), encoded, 0o644))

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

type Signer struct {
	Key     string
	private ed25519.PrivateKey
}

func MakeSigner(t testing.TB) Signer {
	t.Helper()

	public, private, err := ed25519.GenerateKey(rand.Reader)
	testutil.Must(t, err)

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
