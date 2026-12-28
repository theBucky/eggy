package optimize

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/theBucky/eggy/internal/command"
)

func savedStates(context.Context) (Update, error) {
	folder := filepath.Join(os.Getenv("HOME"), "Library/Saved Application State")
	cutoff := time.Now().Add(-30 * 24 * time.Hour)

	states, err := entries(folder)
	if err != nil {
		return Update{}, err
	}

	var old []string

	for _, state := range states {
		if !strings.HasSuffix(state.Name(), ".savedState") {
			continue
		}

		info, err := state.Info()
		if err != nil {
			return Update{}, err
		}

		if info.IsDir() && info.ModTime().Before(cutoff) {
			old = append(old, filepath.Join(folder, state.Name()))
		}
	}

	if len(old) == 0 {
		return Update{Status: Unchanged, Message: "No saved states older than 30 days."}, nil
	}

	if err := trash(old); err != nil {
		return Update{}, err
	}

	return Update{
		Status:  Applied,
		Message: fmt.Sprintf("Moved %s to the Trash.", plural(len(old), "saved state", "saved states")),
	}, nil
}

// Apple's own preferences belong to the system, which repairs or rewrites them itself.
func owned(name string) bool {
	return strings.HasSuffix(name, ".plist") &&
		!strings.HasPrefix(name, "com.apple.") &&
		!strings.HasPrefix(name, ".GlobalPreferences") &&
		name != "loginwindow.plist"
}

func preferences(ctx context.Context) (Update, error) {
	folder := filepath.Join(os.Getenv("HOME"), "Library/Preferences")

	var paths []string

	for _, folder := range []string{folder, filepath.Join(folder, "ByHost")} {
		files, err := entries(folder)
		if err != nil {
			return Update{}, err
		}

		for _, file := range files {
			if owned(file.Name()) && file.Type().IsRegular() {
				paths = append(paths, filepath.Join(folder, file.Name()))
			}
		}
	}

	found, err := broken(ctx, paths)
	if err != nil {
		return Update{}, err
	}

	if len(found) == 0 {
		return Update{Status: Unchanged, Message: "Every preference file parses."}, nil
	}

	if err := trash(found); err != nil {
		return Update{}, err
	}

	return Update{
		Status:  Applied,
		Message: fmt.Sprintf("Moved %s to the Trash.", plural(len(found), "broken preference file", "broken preference files")),
	}, nil
}

func running(ctx context.Context, app string) (bool, error) {
	result, err := command.Command{Path: "/usr/bin/pgrep", Args: []string{"-x", app}, Timeout: 5 * time.Second}.Run(ctx)

	if err != nil || result.ExitCode > 1 {
		return false, failure(result, "Couldn't list running apps.")
	}

	return result.ExitCode == 0, nil
}

type compaction int

const (
	compacted compaction = iota
	compact
	large
	inUse
	denied
	missing
)

const sparse = "SELECT freelist_count * 20 >= page_count FROM pragma_freelist_count, pragma_page_count;"

func compactDatabase(ctx context.Context, path string) (compaction, error) {
	switch err := readable(path); {
	case errors.Is(err, fs.ErrNotExist):
		return missing, nil
	case errors.Is(err, syscall.EPERM):
		return denied, nil
	case err != nil:
		return 0, err
	}

	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}

	if info.Size() > 100<<20 {
		return large, nil
	}

	worthwhile, err := sqlite(ctx, path, 10*time.Second, sparse)
	if errors.Is(err, errBusy) {
		return inUse, nil
	}

	if err != nil {
		return 0, err
	}

	if worthwhile != "1" {
		return compact, nil
	}

	integrity, err := sqlite(ctx, path, 20*time.Second, "PRAGMA integrity_check;")
	if errors.Is(err, errBusy) {
		return inUse, nil
	}

	if err != nil {
		return 0, err
	}

	if integrity != "ok" {
		return 0, fmt.Errorf("%s failed its integrity check, so it was left as is.", filepath.Base(path))
	}

	_, err = sqlite(ctx, path, time.Minute, "VACUUM;")
	if errors.Is(err, errBusy) {
		return inUse, nil
	}

	return compacted, err
}

func appDatabases(ctx context.Context) (Update, error) {
	var open []string

	for _, app := range []string{"Safari", "Messages"} {
		found, err := running(ctx, app)
		if err != nil {
			return Update{}, err
		}

		if found {
			open = append(open, app)
		}
	}

	if len(open) > 0 {
		verb := "are"
		if len(open) == 1 {
			verb = "is"
		}

		return Update{Status: Skipped, Message: fmt.Sprintf("Skipped while %s %s open.", list(open), verb)}, nil
	}

	ctx = context.WithoutCancel(ctx)
	tally := map[compaction]int{}

	for _, path := range []string{"Safari/History.db", "Safari/TopSites.db", "Messages/chat.db"} {
		result, err := compactDatabase(ctx, filepath.Join(os.Getenv("HOME"), "Library", path))
		if err != nil {
			return Update{}, err
		}

		tally[result]++
	}

	switch {
	case tally[compacted] > 0:
		return Update{Status: Applied, Message: fmt.Sprintf("Compacted %s.", plural(tally[compacted], "database", "databases"))}, nil
	case tally[denied] > 0:
		return needsFullDiskAccess, nil
	case tally[inUse] > 0:
		return Update{
			Status:  Skipped,
			Message: plural(tally[inUse], "database is", "databases are") + " in use by a background process.",
		}, nil
	case tally[large] > 0:
		return Update{
			Status:  Skipped,
			Message: plural(tally[large], "database is", "databases are") + " over 100 MB, too large to compact safely.",
		}, nil
	case tally[compact] > 0:
		return Update{Status: Unchanged, Message: "Every database is already compact."}, nil
	default:
		return Update{Status: Unchanged, Message: "No databases to compact."}, nil
	}
}
