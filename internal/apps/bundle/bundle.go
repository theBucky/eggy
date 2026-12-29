package bundle

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/theBucky/eggy/internal/command"
	"howett.net/plist"
)

type Bundle struct {
	Path       string
	ID         string
	Name       string
	Version    string
	Build      string
	Executable string
	Info       map[string]string
}

func Read(path string) (Bundle, error) {
	data, err := os.ReadFile(filepath.Join(path, "Contents/Info.plist"))
	if err != nil {
		return Bundle{}, err
	}

	var entries map[string]any
	if _, err := plist.Unmarshal(data, &entries); err != nil {
		return Bundle{}, fmt.Errorf("%s has an unreadable Info.plist: %w", filepath.Base(path), err)
	}

	info := map[string]string{}
	for key, value := range entries {
		if text, ok := value.(string); ok {
			info[key] = text
		}
	}

	id, build, executable := info["CFBundleIdentifier"], info["CFBundleVersion"], info["CFBundleExecutable"]
	if id == "" || build == "" || executable == "" {
		return Bundle{}, fmt.Errorf("%s names no identifier, version, or executable.", filepath.Base(path))
	}

	return Bundle{
		Path:       path,
		ID:         id,
		Name:       cmp.Or(info["CFBundleDisplayName"], info["CFBundleName"], strings.TrimSuffix(filepath.Base(path), ".app")),
		Version:    cmp.Or(info["CFBundleShortVersionString"], build),
		Build:      build,
		Executable: filepath.Join(path, "Contents/MacOS", executable),
		Info:       info,
	}, nil
}

// ditto keeps the symlinks, extended attributes, and code signatures that bundles rely on.
func Copy(ctx context.Context, from, to string) error {
	_, err := command.Command{Path: "/usr/bin/ditto", Args: []string{from, to}}.Output(ctx)

	return err
}
