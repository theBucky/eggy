package verify_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/apps/verify"
	"github.com/theBucky/eggy/internal/testutil"
)

func TestSignatureBindsTheExactArchiveToTheInstalledKey(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "release.zip")
	release := []byte("release")
	testutil.Must(t, os.WriteFile(archive, release, 0o644))

	signer := appstest.MakeSigner(t)
	signature := signer.Sign(release)
	testutil.Must(t, verify.EdSignature(archive, signature, "  "+signer.Key+"\n"))
	for _, test := range []struct{ name, key, failure string }{
		{"short key", "c2hvcnQ=", "The app's key for checking updates is invalid."},
		{"another developer", appstest.MakeSigner(t).Key, "The update's signature doesn't match the app's key."},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := verify.EdSignature(archive, signature, test.key); err == nil || err.Error() != test.failure {
				t.Fatalf("got %v, want %s", err, test.failure)
			}
		})
	}
}
