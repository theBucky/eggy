// Package verify refuses archives and bundles that do not come from the installed app's developer.
package verify

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"hash"
	"io"
	"os"
	"strings"

	"github.com/theBucky/eggy/internal/command"
)

// EdSignature checks a base64 Ed25519 signature of the archive against a base64 public key.
func EdSignature(archive, signature, key string) error {
	if signature == "" {
		return errors.New("The update is unsigned, but the app expects a signature.")
	}

	publicKey, err := base64.StdEncoding.DecodeString(strings.TrimSpace(key))
	if err != nil || len(publicKey) != ed25519.PublicKeySize {
		return errors.New("The app's key for checking updates is invalid.")
	}

	content, err := os.ReadFile(archive)
	if err != nil {
		return err
	}

	signed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signature))
	if err != nil || !ed25519.Verify(publicKey, content, signed) {
		return errors.New("The update's signature doesn't match the app's key.")
	}

	return nil
}

// Checksum compares the archive's digest with the expected one.
func Checksum(archive string, digest hash.Hash, expected []byte) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := io.Copy(digest, file); err != nil {
		return err
	}

	if !bytes.Equal(digest.Sum(nil), expected) {
		return errors.New("The download doesn't match the update's checksum.")
	}

	return nil
}

// Signer checks that the replacement meets the installed bundle's designated requirement.
func Signer(ctx context.Context, installed, replacement string) error {
	designated, err := command.Command{
		Path: "/usr/bin/codesign",
		Args: []string{"-d", "-r-", installed},
	}.Output(ctx)
	if err != nil {
		return err
	}

	// Chrome ships Finder info on its files, which sits outside the signature, so the sideband check
	// stays off.
	result, err := command.Command{
		Path: "/usr/bin/codesign",
		Args: []string{
			"--verify",
			"--deep",
			"--strict=symlinks",
			"-R=" + strings.TrimPrefix(designated, "designated => "),
			replacement,
		},
	}.Run(ctx)
	if err != nil {
		return err
	}

	if result.ExitCode != 0 {
		return errors.New("The update isn't signed by the app's developer.")
	}

	return nil
}
