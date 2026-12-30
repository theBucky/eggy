package optimize

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/theBucky/eggy/internal/testutil"
)

func write(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()

	testutil.Must(t, os.MkdirAll(filepath.Dir(path), 0o755))

	testutil.Must(t, os.WriteFile(path, []byte(content), mode))
}

func TestBrokenFindsOnlyReadableFilesThatNoLongerParse(t *testing.T) {
	folder := t.TempDir()

	const valid = `<plist version="1.0"><dict/></plist>`
	var paths []string
	for i := range 256 {
		path := filepath.Join(folder, fmt.Sprintf("%d.plist", i))
		write(t, path, valid, 0o644)
		paths = append(paths, path)
	}

	unreadable := filepath.Join(folder, "unreadable.plist")
	readable := filepath.Join(folder, "valid.plist")
	corrupt := filepath.Join(folder, "corrupt.plist")
	write(t, unreadable, "not a property list <", 0o000)
	write(t, readable, valid, 0o644)
	write(t, corrupt, `<plist version="1.0"><dict>`, 0o644)

	found, err := broken(t.Context(), append(paths, unreadable, readable, corrupt))
	if err != nil || !slices.Equal(found, []string{corrupt}) {
		t.Fatalf("got %q, %v; want only %s", found, err, corrupt)
	}
}
