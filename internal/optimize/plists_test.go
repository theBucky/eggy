package optimize

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func write(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func TestBrokenFindsOnlyReadableFilesThatNoLongerParse(t *testing.T) {
	folder := t.TempDir()

	// One more than plutil gets at a time, so the broken file sits alone in the second batch.
	paths := make([]string, 257)
	for i := range paths {
		paths[i] = filepath.Join(folder, fmt.Sprintf("%d.plist", i))
	}

	write(t, paths[0], "not a property list <", 0o000)

	for _, path := range paths[1:256] {
		write(t, path, `<plist version="1.0"><dict/></plist>`, 0o644)
	}

	write(t, paths[256], `<plist version="1.0"><dict>`, 0o644)

	found, err := broken(context.Background(), paths)
	if err != nil || !slices.Equal(found, paths[256:]) {
		t.Fatalf("got %q, %v", found, err)
	}
}
