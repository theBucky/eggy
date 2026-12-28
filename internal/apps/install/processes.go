package install

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/command"
)

// pidsOf leaves out the CLI tools that a bundle can also ship, whose processes must stay running.
func pidsOf(ctx context.Context, app bundle.Bundle) ([]int, error) {
	processes, err := command.Command{Path: "/bin/ps", Args: []string{"-axo", "pid=,comm="}}.Output(ctx)
	if err != nil {
		return nil, err
	}

	var pids []int

	for line := range strings.Lines(processes) {
		id, executable, _ := strings.Cut(strings.TrimSpace(line), " ")
		if executable != app.Executable {
			continue
		}

		pid, err := strconv.Atoi(id)
		if err != nil {
			return nil, err
		}

		pids = append(pids, pid)
	}

	return pids, nil
}

func IsRunning(ctx context.Context, app bundle.Bundle) (bool, error) {
	pids, err := pidsOf(ctx, app)

	return len(pids) > 0, err
}

// forceQuit reports whether the app was running.
func forceQuit(ctx context.Context, app bundle.Bundle) (bool, error) {
	for pass := range 20 {
		pids, err := pidsOf(ctx, app)
		if err != nil {
			return false, err
		}

		if len(pids) == 0 {
			return pass > 0, nil
		}

		for _, pid := range pids {
			if err := syscall.Kill(pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
				return false, err
			}
		}

		time.Sleep(100 * time.Millisecond)
	}

	return false, fmt.Errorf("%s keeps relaunching, so it can't be replaced.", app.Name)
}
