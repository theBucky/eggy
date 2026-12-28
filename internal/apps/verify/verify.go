// Package verify refuses archives and bundles that do not come from the installed app's developer.
package verify

import (
	"context"
	"errors"
	"hash"
)

var errUnported = errors.New("not ported yet")

// EdSignature checks a base64 Ed25519 signature of the archive against a base64 public key.
func EdSignature(archive, signature, key string) error {
	return errUnported
}

// Checksum compares the archive's digest with the expected one.
func Checksum(archive string, digest hash.Hash, expected []byte) error {
	return errUnported
}

// Signer checks that the replacement meets the installed bundle's designated requirement.
func Signer(ctx context.Context, installed, replacement string) error {
	return errUnported
}
