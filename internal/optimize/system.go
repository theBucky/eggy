package optimize

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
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
		return false, result.Failure("Spotlight couldn't search.")
	}

	return time.Since(started) > 3*time.Second, nil
}

var acPower = guard{
	check:   `/usr/bin/pmset -g batt | /usr/bin/grep -q "'AC Power'"`,
	stopped: Outcome{Status: Skipped, Message: "Skipped on battery power."},
}

func spotlight(ctx context.Context) (step, error) {
	status, err := command.Command{Path: "/usr/bin/mdutil", Args: []string{"-s", "/"}, Timeout: 3 * time.Second}.Output(ctx)
	if err != nil {
		return nil, err
	}

	if !strings.Contains(status, "Indexing enabled") {
		return Outcome{Status: Skipped, Message: "Spotlight indexing is off."}, nil
	}

	return guarded(ctx, acPower, func() (step, error) {
		for attempt := range 2 {
			if attempt > 0 {
				time.Sleep(time.Second)
			}

			if stalled, err := slow(ctx); err != nil {
				return nil, err
			} else if !stalled {
				return Outcome{Status: Unchanged, Message: "Search responds normally."}, nil
			}
		}

		return plan{
			script: shellCommand("/usr/bin/mdutil", "-E", "/"),
			interpret: func(e exit) (Outcome, error) {
				if e.code != 0 {
					return Outcome{}, e.failure("Couldn't rebuild the Spotlight index.")
				}

				return Outcome{Status: Applied, Message: "Rebuilding the index, which takes a few hours."}, nil
			},
		}, nil
	})
}

// Delivery dates count seconds from 2001, not 1970.
const deleteOldRecords = "DELETE FROM record WHERE delivered_date < strftime('%s', 'now', '-30 days') - 978307200;"

func notifications(ctx context.Context) (Outcome, error) {
	database := library("Group Containers/group.com.apple.usernoted/db2/db")

	info, err := readable(database)
	if errors.Is(err, fs.ErrNotExist) {
		return Outcome{Status: Unavailable, Message: "Notification Center keeps no database."}, nil
	}

	if err != nil {
		return Outcome{}, err
	}

	if info.Size() < 50<<20 {
		return Outcome{Status: Unchanged, Message: "The database is under 50 MB."}, nil
	}

	ctx = context.WithoutCancel(ctx)
	inUse := Outcome{Status: Skipped, Message: "Notification Center is using its database."}

	deleted, err := sqlite(ctx, database, 30*time.Second, deleteOldRecords, "SELECT changes();")
	if errors.Is(err, errBusy) {
		return inUse, nil
	}

	if err != nil {
		return Outcome{}, err
	}

	removed, err := strconv.Atoi(deleted)
	if err != nil {
		return Outcome{}, err
	}

	if _, err := sqlite(ctx, database, time.Minute, "VACUUM;"); errors.Is(err, errBusy) {
		if removed == 0 {
			return inUse, nil
		}
	} else if err != nil {
		return Outcome{}, err
	}

	// The agent reloads the trimmed database when launchd restarts it. A missing or stopped agent
	// reloads it on its next start, so its answer doesn't matter.
	_, _ = command.Command{
		Path:    "/bin/launchctl",
		Args:    []string{"kill", "SIGTERM", fmt.Sprintf("gui/%d/com.apple.notificationcenterui.agent", os.Getuid())},
		Timeout: 5 * time.Second,
	}.Run(ctx)

	if removed == 0 {
		return Outcome{Status: Applied, Message: "Compacted the notification database."}, nil
	}

	return Outcome{
		Status:  Applied,
		Message: fmt.Sprintf("Removed %s.", plural(removed, "old notification", "old notifications")),
	}, nil
}

func quarantine(ctx context.Context) (Outcome, error) {
	database := library("Preferences/com.apple.LaunchServices.QuarantineEventsV2")
	empty := Outcome{Status: Unchanged, Message: "No download history."}

	if _, err := readable(database); errors.Is(err, fs.ErrNotExist) {
		return empty, nil
	} else if err != nil {
		return Outcome{}, err
	}

	// secure_delete zeroes the records instead of leaving them readable in free pages, and prints its
	// new value before the count.
	cleared, err := sqlite(context.WithoutCancel(ctx), database, 10*time.Second,
		"PRAGMA secure_delete = ON;", "DELETE FROM LSQuarantineEvent;", "SELECT changes();")

	if errors.Is(err, errBusy) {
		return Outcome{Status: Skipped, Message: "macOS is writing to the download history."}, nil
	}

	if err != nil {
		return Outcome{}, err
	}

	_, changes, _ := strings.CutLast(cleared, "\n")

	count, err := strconv.Atoi(changes)
	if err != nil {
		return Outcome{}, err
	}

	if count == 0 {
		return empty, nil
	}

	return Outcome{
		Status:  Applied,
		Message: fmt.Sprintf("Cleared %s.", plural(count, "download record", "download records")),
	}, nil
}
