package optimize

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/theBucky/eggy/internal/command"
)

func slow(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	started := time.Now()
	result, err := command.Command{Path: "/usr/bin/mdfind", Args: []string{"kMDItemFSName == 'Applications'"}}.Run(ctx)

	if errors.Is(err, context.DeadlineExceeded) {
		return true, nil
	}

	if err != nil || result.ExitCode != 0 {
		return false, failure(result, "Spotlight couldn't search.")
	}

	return time.Since(started) > 3*time.Second, nil
}

var acPower = guard{
	check:   `/usr/bin/pmset -g batt | /usr/bin/grep -q "'AC Power'"`,
	stopped: Update{Status: Skipped, Message: "Skipped on battery power."},
}

func spotlight(ctx context.Context) (*plan, Update, error) {
	status, err := command.Command{Path: "/usr/bin/mdutil", Args: []string{"-s", "/"}, Timeout: 3 * time.Second}.Output(ctx)
	if err != nil {
		return nil, Update{}, err
	}

	if !strings.Contains(status, "Indexing enabled") {
		return nil, Update{Status: Skipped, Message: "Spotlight indexing is off."}, nil
	}

	return guarded(ctx, acPower, func() (*plan, Update, error) {
		for attempt := range 2 {
			if attempt > 0 {
				time.Sleep(time.Second)
			}

			if stalled, err := slow(ctx); err != nil {
				return nil, Update{}, err
			} else if !stalled {
				return nil, Update{Status: Unchanged, Message: "Search responds normally."}, nil
			}
		}

		return &plan{
			script: shellCommand("/usr/bin/mdutil", "-E", "/"),
			interpret: func(e exit) (Update, error) {
				if e.code != 0 {
					return Update{}, errors.New(cmp.Or(e.printed, "Couldn't rebuild the Spotlight index."))
				}

				return Update{Status: Applied, Message: "Rebuilding the index, which takes a few hours."}, nil
			},
		}, Update{}, nil
	})
}

// Delivery dates count seconds from 2001, not 1970.
const deleteOldRecords = "DELETE FROM record WHERE delivered_date < strftime('%s', 'now', '-30 days') - 978307200;"

func notifications(ctx context.Context) (Update, error) {
	database := filepath.Join(os.Getenv("HOME"), "Library/Group Containers/group.com.apple.usernoted/db2/db")

	switch err := readable(database); {
	case errors.Is(err, fs.ErrNotExist):
		return Update{Status: Unavailable, Message: "Notification Center keeps no database."}, nil
	case errors.Is(err, syscall.EPERM):
		return needsFullDiskAccess, nil
	case err != nil:
		return Update{}, err
	}

	info, err := os.Stat(database)
	if err != nil {
		return Update{}, err
	}

	if info.Size() < 50<<20 {
		return Update{Status: Unchanged, Message: "The database is under 50 MB."}, nil
	}

	ctx = context.WithoutCancel(ctx)
	inUse := Update{Status: Skipped, Message: "Notification Center is using its database."}

	deleted, err := sqlite(ctx, database, 30*time.Second, deleteOldRecords, "SELECT changes();")
	if errors.Is(err, errBusy) {
		return inUse, nil
	}

	if err != nil {
		return Update{}, err
	}

	removed, err := strconv.Atoi(deleted)
	if err != nil {
		return Update{}, err
	}

	if _, err := sqlite(ctx, database, time.Minute, "VACUUM;"); errors.Is(err, errBusy) {
		if removed == 0 {
			return inUse, nil
		}
	} else if err != nil {
		return Update{}, err
	}

	// The agent reloads the trimmed database when launchd restarts it. A missing or stopped agent
	// reloads it on its next start, so its answer doesn't matter.
	_, _ = command.Command{
		Path:    "/bin/launchctl",
		Args:    []string{"kill", "SIGTERM", fmt.Sprintf("gui/%d/com.apple.notificationcenterui.agent", os.Getuid())},
		Timeout: 5 * time.Second,
	}.Run(ctx)

	if removed == 0 {
		return Update{Status: Applied, Message: "Compacted the notification database."}, nil
	}

	return Update{
		Status:  Applied,
		Message: fmt.Sprintf("Removed %s.", plural(removed, "old notification", "old notifications")),
	}, nil
}

func quarantine(ctx context.Context) (Update, error) {
	database := filepath.Join(os.Getenv("HOME"), "Library/Preferences/com.apple.LaunchServices.QuarantineEventsV2")
	empty := Update{Status: Unchanged, Message: "No download history."}

	switch err := readable(database); {
	case errors.Is(err, fs.ErrNotExist):
		return empty, nil
	case errors.Is(err, syscall.EPERM):
		return needsFullDiskAccess, nil
	case err != nil:
		return Update{}, err
	}

	// secure_delete zeroes the records instead of leaving them readable in free pages, and prints its
	// new value before the count.
	cleared, err := sqlite(context.WithoutCancel(ctx), database, 10*time.Second,
		"PRAGMA secure_delete = ON;", "DELETE FROM LSQuarantineEvent;", "SELECT changes();")

	if errors.Is(err, errBusy) {
		return Update{Status: Skipped, Message: "macOS is writing to the download history."}, nil
	}

	if err != nil {
		return Update{}, err
	}

	_, changes, _ := strings.CutLast(cleared, "\n")

	count, err := strconv.Atoi(changes)
	if err != nil {
		return Update{}, err
	}

	if count == 0 {
		return empty, nil
	}

	return Update{
		Status:  Applied,
		Message: fmt.Sprintf("Cleared %s.", plural(count, "download record", "download records")),
	}, nil
}
