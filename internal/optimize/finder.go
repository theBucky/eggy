package optimize

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/theBucky/eggy/internal/command"
)

func quickLook(ctx context.Context) (Update, error) {
	ctx = context.WithoutCancel(ctx)

	for _, args := range [][]string{{"-r", "cache"}, {"-r"}} {
		if _, err := (command.Command{Path: "/usr/bin/qlmanage", Args: args, Timeout: 15 * time.Second}).Output(ctx); err != nil {
			return Update{}, err
		}
	}

	return Update{Status: Applied, Message: "Reset QuickLook thumbnails and previews."}, nil
}

var fileList = regexp.MustCompile(`\.sfl[234]$`)

func sharedFileLists(ctx context.Context) (Update, error) {
	folder := filepath.Join(os.Getenv("HOME"), "Library/Application Support/com.apple.sharedfilelist")

	var paths []string

	err := fs.WalkDir(os.DirFS(folder), ".", func(name string, _ fs.DirEntry, err error) error {
		// Each app keeps its own recent documents, which it rewrites whenever it opens a file.
		if err == nil && fileList.MatchString(name) && !strings.Contains(name, "ApplicationRecentDocuments") {
			paths = append(paths, filepath.Join(folder, name))
		}

		return err
	})

	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Update{Status: Unchanged, Message: "No favorites or recents."}, nil
	case errors.Is(err, syscall.EPERM):
		return needsFullDiskAccess, nil
	case err != nil:
		return Update{}, err
	}

	found, err := broken(ctx, paths)
	if err != nil {
		return Update{}, err
	}

	if len(found) == 0 {
		return Update{Status: Unchanged, Message: "No broken favorites or recents."}, nil
	}

	if err := trash(found); err != nil {
		return Update{}, err
	}

	return Update{
		Status:  Applied,
		Message: fmt.Sprintf("Moved %s to the Trash. macOS rebuilds them.", plural(len(found), "broken list", "broken lists")),
	}, nil
}

func networkVolumes(ctx context.Context) (Update, error) {
	ctx = context.WithoutCancel(ctx)
	defaults := func(args ...string) command.Command {
		return command.Command{Path: "/usr/bin/defaults", Args: args, Timeout: 5 * time.Second}
	}

	changed := false

	for _, key := range []string{"DSDontWriteNetworkStores", "DSDontWriteUSBStores"} {
		// Reading a key that was never set fails, and so counts as off.
		read, err := defaults("read", "com.apple.desktopservices", key).Output(ctx)
		if err == nil && strings.TrimSpace(read) == "1" {
			continue
		}

		if _, err := defaults("write", "com.apple.desktopservices", key, "-bool", "true").Output(ctx); err != nil {
			return Update{}, err
		}

		changed = true
	}

	if !changed {
		return Update{Status: Unchanged, Message: "Finder already skips network and USB volumes."}, nil
	}

	return Update{
		Status:  Applied,
		Message: "Finder stops writing .DS_Store files to network and USB volumes once it restarts.",
	}, nil
}
