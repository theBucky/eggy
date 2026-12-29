package verify_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/apps/verify"
)

func TestEdSignatureRefusesAKeyOfTheWrongLength(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "release.zip")
	appstest.Must(t, os.WriteFile(archive, []byte("release"), 0o644))

	err := verify.EdSignature(archive, appstest.MakeSigner(t).Sign([]byte("release")), "c2hvcnQ=")
	if err == nil || err.Error() != "The app's key for checking updates is invalid." {
		t.Fatalf("got %v", err)
	}
}
