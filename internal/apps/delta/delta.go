package delta

import (
	"bytes"
	"context"
	"crypto/sha1"
	"errors"
	"fmt"
	"os"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/command"
)

var algorithms = map[byte]string{2: "lzma", 3: "lzfse", 4: "lz4", 5: "zlib"}

func Apply(ctx context.Context, installed, delta, destination string) error {
	decoded, err := decode(ctx, delta)
	if err != nil {
		return err
	}

	r := &reader{rest: decoded}
	version := r.uint(2)
	// Minor versions only change how a delta is made.
	r.take(2)
	before, after := r.take(sha1.Size), r.take(sha1.Size)

	if r.err != nil {
		return r.err
	}

	format, ok := formats[version]
	if !ok {
		return fmt.Errorf("Sparkle deltas of version %d aren't supported.", version)
	}

	// Only Finder shows the creation date of an app.
	if format.namesDate {
		r.take(8)
	}

	items, err := readItems(r)
	if err != nil {
		return err
	}

	hash, err := format.hashTree(installed)
	if err != nil {
		return err
	}

	if !bytes.Equal(hash, before) {
		return errors.New("The delta doesn't patch the installed build.")
	}

	if err := bundle.Copy(ctx, installed, destination); err != nil {
		return err
	}

	for _, item := range items {
		if err := item.apply(ctx, installed, destination); err != nil {
			return err
		}
	}

	hash, err = format.hashTree(destination)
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
