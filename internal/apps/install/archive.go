package install

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/delta"
	"github.com/theBucky/eggy/internal/command"
)

const hdiutil = "/usr/bin/hdiutil"

func unpack(ctx context.Context, archive, work string, app bundle.Bundle) (string, error) {
	contents := filepath.Join(work, "contents")

	switch extension := strings.ToLower(filepath.Ext(archive)); extension {
	case ".zip":
		if _, err := (command.Command{Path: "/usr/bin/ditto", Args: []string{"-x", "-k", archive, contents}}).Output(ctx); err != nil {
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

	// Interrupting hdiutil can leave the image mounted.
	uncanceled := context.WithoutCancel(ctx)

	// hdiutil treats "yes" on stdin as acceptance of the disk image license.
	printed, err := command.Command{
		Path:  hdiutil,
		Args:  []string{"attach", image, "-mountpoint", mount, "-readonly", "-noverify", "-nobrowse", "-noautoopen"},
		Input: "yes\n",
	}.Output(uncanceled)
	if err != nil {
		return "", err
	}

	replacement, err := copyBundle(ctx, mount, contents, app.ID)

	return replacement, cmp.Or(err, detach(uncanceled, device.FindString(printed)))
}

// hdiutil prints the whole disk before its volumes.
var device = regexp.MustCompile(`(?m)^/dev/\S+`)

// Forcing a volume off while Launch Services reads it can invalidate the app records of the startup disk.
// Spotlight and antivirus software can keep the volume busy for a few seconds.
func detach(ctx context.Context, disk string) error {
	var err error

	for wait := range 5 {
		time.Sleep(time.Duration(wait) * time.Second)

		if _, err = (command.Command{Path: hdiutil, Args: []string{"detach", disk}}).Output(ctx); err == nil {
			return nil
		}
	}

	return err
}

func copyBundle(ctx context.Context, from, to, id string) (string, error) {
	source, err := findBundle(from, id)
	if err != nil {
		return "", err
	}

	destination := filepath.Join(to, filepath.Base(source))

	return destination, bundle.Copy(ctx, source, destination)
}

// Copying from large mounted ULMO and UDBZ images is slow.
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

// tar skips the signed CRX3 header before the ZIP containing the disk image.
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
