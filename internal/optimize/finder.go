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
	"time"

	"github.com/theBucky/eggy/internal/command"
)

func quickLook(ctx context.Context) (Outcome, error) {
	ctx = context.WithoutCancel(ctx)

	for _, args := range [][]string{{"-r", "cache"}, {"-r"}} {
		if _, err := (command.Command{Path: "/usr/bin/qlmanage", Args: args, Timeout: 15 * time.Second}).Output(ctx); err != nil {
			return Outcome{}, err
		}
	}

	return Outcome{Status: Applied, Message: "Reset QuickLook thumbnails and previews."}, nil
}

var fileList = regexp.MustCompile(`\.sfl[234]$`)

func sharedFileLists(ctx context.Context) (Outcome, error) {
	folder := library("Application Support/com.apple.sharedfilelist")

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
		return Outcome{Status: Unchanged, Message: "No favorites or recents."}, nil
	case err != nil:
		return Outcome{}, err
	}

	found, err := broken(ctx, paths)
	if err != nil {
		return Outcome{}, err
	}

	return trash(found, "No broken favorites or recents.",
		fmt.Sprintf("Moved %s to the Trash. macOS rebuilds them.", plural(len(found), "broken list", "broken lists")))
}

func networkVolumes(ctx context.Context) (Outcome, error) {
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
			return Outcome{}, err
		}

		changed = true
	}

	if !changed {
		return Outcome{Status: Unchanged, Message: "Finder already skips network and USB volumes."}, nil
	}

	return Outcome{
		Status:  Applied,
		Message: "Finder stops writing .DS_Store files to network and USB volumes once it restarts.",
	}, nil
}
