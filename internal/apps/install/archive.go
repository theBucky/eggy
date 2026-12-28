package install

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/delta"
	"github.com/theBucky/eggy/internal/command"
)

const hdiutil = "/usr/bin/hdiutil"

// unpack returns the path of the app that it takes out of the archive.
func unpack(ctx context.Context, archive, work string, app bundle.Bundle) (string, error) {
	contents := filepath.Join(work, "contents")

	switch extension := strings.ToLower(filepath.Ext(archive)); extension {
	case ".zip":
		if err := ditto(ctx, "-x", "-k", archive, contents); err != nil {
			return "", err
		}

		return findBundle(contents, app.ID)
	case ".delta":
		replacement := filepath.Join(contents, filepath.Base(app.Path))

		return replacement, delta.Apply(ctx, app.Path, archive, replacement)
	case ".dmg":
		return unpackImage(ctx, archive, work, contents, app)
	case ".crx3":
		return unpackCrx(ctx, archive, work, app)
	default:
		return "", fmt.Errorf("Upgrades packaged as %s aren't supported.", cmp.Or(extension, "files without an extension"))
	}
}

// ditto keeps the symlinks, extended attributes, and code signatures that an app bundle relies on.
func ditto(ctx context.Context, args ...string) error {
	_, err := command.Command{Path: "/usr/bin/ditto", Args: args}.Output(ctx)

	return err
}

func findBundle(folder, id string) (string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return "", err
	}

	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasSuffix(entry.Name(), ".app") {
			continue
		}

		path := filepath.Join(folder, entry.Name())

		found, err := bundle.Read(path)
		if err != nil {
			return "", err
		}

		if found.ID == id {
			return path, nil
		}
	}

	return "", fmt.Errorf("The download holds no app with the identifier %s.", id)
}

func unpackImage(ctx context.Context, archive, work, contents string, app bundle.Bundle) (string, error) {
	mount := filepath.Join(work, "mount")

	image, err := expand(ctx, archive, work)
	if err != nil {
		return "", err
	}

	// Killing hdiutil halfway would leave the image attached, so a canceled upgrade stops after this.
	uncanceled := context.WithoutCancel(ctx)

	// Like Sparkle, this accepts any license agreement the disk image asks about on stdin.
	if _, err := (command.Command{
		Path:  hdiutil,
		Args:  []string{"attach", image, "-mountpoint", mount, "-readonly", "-noverify", "-nobrowse", "-noautoopen"},
		Input: "yes\n",
	}).Output(uncanceled); err != nil {
		return "", err
	}

	replacement, err := copyBundle(ctx, mount, contents, app.ID)
	_, detachErr := command.Command{Path: hdiutil, Args: []string{"detach", mount, "-force"}}.Output(uncanceled)

	return replacement, cmp.Or(err, detachErr)
}

func copyBundle(ctx context.Context, from, to, id string) (string, error) {
	source, err := findBundle(from, id)
	if err != nil {
		return "", err
	}

	destination := filepath.Join(to, filepath.Base(source))

	return destination, ditto(ctx, source, destination)
}

// expand rewrites large images whose compression makes copying off the mounted image slow.
func expand(ctx context.Context, image, work string) (string, error) {
	info, err := os.Stat(image)
	if err != nil {
		return "", err
	}

	if info.Size() < 128<<20 {
		return image, nil
	}

	format, err := command.Command{Path: hdiutil, Args: []string{"imageinfo", "-format", image}}.Run(ctx)
	if err != nil {
		return "", err
	}

	if !slices.Contains([]string{"ULMO", "UDBZ"}, strings.TrimSpace(format.Stdout)) {
		return image, nil
	}

	expanded := filepath.Join(work, "expanded.dmg")

	converted, err := command.Command{
		Path: hdiutil,
		Args: []string{"convert", image, "-format", "UDRO", "-o", expanded},
	}.Run(ctx)
	if err != nil {
		return "", err
	}

	if converted.ExitCode != 0 {
		return image, nil
	}

	return expanded, nil
}

// unpackCrx unpacks the crx3 that Google's updater wraps a disk image in, a zip behind a signed
// header that tar skips.
func unpackCrx(ctx context.Context, archive, work string, app bundle.Bundle) (string, error) {
	wrapped := filepath.Join(work, "wrapped")

	if err := os.Mkdir(wrapped, 0o755); err != nil {
		return "", err
	}

	if _, err := (command.Command{Path: "/usr/bin/tar", Args: []string{"-xf", archive, "-C", wrapped}}).Output(ctx); err != nil {
		return "", err
	}

	images, err := filepath.Glob(filepath.Join(wrapped, "*.dmg"))
	if err != nil {
		return "", err
	}

	if len(images) == 0 {
		return "", errors.New("The download holds no disk image.")
	}

	return unpack(ctx, images[0], work, app)
}
