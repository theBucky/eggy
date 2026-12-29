package verify_test

import (
	"crypto/sha512"
	"os"
	"path/filepath"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/apps/verify"
)

func makeArchive(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "archive.zip")
	appstest.Must(t, os.WriteFile(path, []byte(content), 0o644))

	return path
}

func expect(t *testing.T, err error, message string) {
	t.Helper()

	if err == nil || err.Error() != message {
		t.Fatalf("got %v, want %q", err, message)
	}
}

func TestEdSignatureAcceptsOnlyWhatTheAppKeySigned(t *testing.T) {
	const mismatch = "The update's signature doesn't match the app's key."

	signer := appstest.MakeSigner(t)
	archive := makeArchive(t, "release")

	appstest.Must(t, verify.EdSignature(archive, signer.Sign([]byte("release")), signer.Key))

	expect(t, verify.EdSignature(archive, signer.Sign([]byte("other")), signer.Key), mismatch)
	expect(t, verify.EdSignature(archive, appstest.MakeSigner(t).Sign([]byte("release")), signer.Key), mismatch)
	expect(t, verify.EdSignature(archive, "", signer.Key), "The update is unsigned, but the app expects a signature.")
	expect(t, verify.EdSignature(archive, signer.Sign([]byte("release")), "c2hvcnQ="), "The app's key for checking updates is invalid.")
}

func TestChecksumAcceptsOnlyThePublishedDigest(t *testing.T) {
	published := sha512.Sum512([]byte("release"))

	appstest.Must(t, verify.Checksum(makeArchive(t, "release"), sha512.New(), published[:]))

	expect(t, verify.Checksum(makeArchive(t, "release!"), sha512.New(), published[:]), "The download doesn't match the update's checksum.")
}

func TestSignerAcceptsOnlyAnIntactAppThatMeetsTheRequirement(t *testing.T) {
	const refusal = "The update isn't signed by the app's developer."

	folder := t.TempDir()
	installed, release, impostor := filepath.Join(folder, "Installed.app"), filepath.Join(folder, "Release.app"), filepath.Join(folder, "Impostor.app")

	appstest.App{ID: "com.example.sample", Version: "1.0"}.Make(t, installed)
	appstest.App{ID: "com.example.sample", Version: "2.0"}.Make(t, release)
	appstest.App{ID: "com.example.impostor", Version: "2.0"}.Make(t, impostor)

	appstest.Must(t, verify.Signer(t.Context(), installed, release))

	expect(t, verify.Signer(t.Context(), installed, impostor), refusal)

	appstest.Must(t, os.WriteFile(filepath.Join(release, "Contents/Info.plist"), []byte("altered"), 0o644))

	expect(t, verify.Signer(t.Context(), installed, release), refusal)
}
