// Package bundle reads what an application bundle says about itself.
package bundle

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"howett.net/plist"
)

type Bundle struct {
	Path       string
	ID         string
	Name       string
	Version    string
	Build      string
	Executable string
	// Info holds the entries of Info.plist whose values are strings.
	Info map[string]string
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
