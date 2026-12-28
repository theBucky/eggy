// Package delta applies the binary deltas that Sparkle publishes between two builds of an app.
package delta

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/theBucky/eggy/internal/command"
)

var algorithms = map[byte]string{2: "lzma", 3: "lzfse", 4: "lz4", 5: "zlib"}

// Apply writes the release that the delta makes out of the installed app to the destination.
func Apply(ctx context.Context, installed, delta, destination string) error {
	decoded, err := decode(ctx, delta)
	if err != nil {
		return err
	}

	r := &reader{rest: decoded}

	version, err := r.uint(2)
	if err != nil {
		return err
	}

	// Minor versions only change how a delta is made.
	if _, err := r.uint(2); err != nil {
		return err
	}

	before, err := r.take(20)
	if err != nil {
		return err
	}

	after, err := r.take(20)
	if err != nil {
		return err
	}

	if version != 3 && version != 4 {
		return fmt.Errorf("Sparkle deltas of version %d aren't supported.", version)
	}

	// Version 4 adds the app's creation date, which only Finder shows.
	if version == 4 {
		if _, err := r.take(8); err != nil {
			return err
		}
	}

	hash, err := hashTree(installed, version)
	if err != nil {
		return err
	}

	if !bytes.Equal(hash, before) {
		return errors.New("The delta doesn't patch the installed build.")
	}

	if _, err := (command.Command{Path: "/usr/bin/ditto", Args: []string{installed, destination}}).Output(ctx); err != nil {
		return err
	}

	if err := applyItems(ctx, r, installed, destination); err != nil {
		return err
	}

	hash, err = hashTree(destination, version)
	if err != nil {
		return err
	}

	if !bytes.Equal(hash, after) {
		return errors.New("The patched app doesn't match the release.")
	}

	return nil
}

func decode(ctx context.Context, delta string) ([]byte, error) {
	content, err := os.ReadFile(delta)
	if err != nil {
		return nil, err
	}

	if len(content) < 6 || string(content[:4]) != "spk!" {
		return nil, errors.New("The delta's format isn't supported.")
	}

	algorithm, ok := algorithms[content[4]]
	if !ok {
		return nil, errors.New("The delta's compression isn't supported.")
	}

	result, err := command.Command{
		Path:  "/usr/bin/compression_tool",
		Args:  []string{"-decode", "-a", algorithm},
		Input: string(content[6:]),
	}.Run(ctx)
	if err != nil {
		return nil, err
	}

	if result.ExitCode != 0 {
		return nil, errCorrupt
	}

	return []byte(result.Stdout), nil
}
