package optimize

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"time"

	"github.com/theBucky/eggy/internal/command"
)

func parses(ctx context.Context, paths ...string) (bool, error) {
	lint := command.Command{
		Path:    "/usr/bin/plutil",
		Args:    append([]string{"-lint", "-s"}, paths...),
		Timeout: 30 * time.Second,
	}

	result, err := lint.Run(ctx)
	if err != nil {
		return false, err
	}

	switch result.ExitCode {
	case 0:
		return true, nil
	case 1:
		return false, nil
	default:
		return false, failure(result, fmt.Sprintf("/usr/bin/plutil exited with %d.", result.ExitCode))
	}
}

// broken finds the readable files that are no longer property lists.
func broken(ctx context.Context, paths []string) ([]string, error) {
	var found []string

	for batch := range slices.Chunk(paths, 256) {
		if ok, err := parses(ctx, batch...); err != nil {
			return nil, err
		} else if ok {
			continue
		}

		for _, path := range batch {
			err := readable(path)
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
				continue
			}

			if err != nil {
				return nil, err
			}

			ok, err := parses(ctx, path)
			if err != nil {
				return nil, err
			}

			if !ok {
				found = append(found, path)
			}
		}
	}

	return found, nil
}
