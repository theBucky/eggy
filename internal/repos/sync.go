package repos

import (
	"context"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

func (s *Service) Fetch(ctx context.Context, path string) FetchResult {
	// Killing Git can leave locks that block future fetches.
	ctx = context.WithoutCancel(ctx)

	fetched := git(ctx, path, "fetch", "--tags", "--force")
	result := FetchResult{Tracking: readTracking(ctx, path)}

	if !fetched.ok {
		result.Failure = fetched.message
	} else if result.Tracking.Sync == nil {
		result.Failure = "The upstream branch no longer exists."
	}

	return result
}

func (s *Service) Pull(ctx context.Context, path string, command PullCommand) PullResult {
	ctx = context.WithoutCancel(ctx)

	// A paused rebase can survive a branch switch.
	state := git(ctx, path,
		"rev-parse", "--path-format=absolute", "HEAD", "--git-path", "rebase-merge", "--git-path", "rebase-apply")
	lines := strings.Split(strings.TrimSpace(state.stdout), "\n")
	before := lines[0]
	paused := slices.ContainsFunc(lines[1:], func(dir string) bool {
		_, err := os.Stat(dir)
		return err == nil
	})

	args := []string{"pull", "--ff-only"}
	if command == Rebase {
		args = []string{"-c", "advice.mergeConflict=false", "pull", "--rebase", "--autostash"}
	}

	pulled := git(ctx, path, args...)
	failure := pulled.message

	// Rebase conflicts leave HEAD detached and invisible to branch scans.
	if command == Rebase && !paused && !pulled.ok && git(ctx, path, "rebase", "--abort").ok {
		failure += "\n\nRebase aborted, so the branch is unchanged."
	}

	var result PullResult
	var added, unmerged output

	var reads sync.WaitGroup
	reads.Go(func() { result.Tracking = readTracking(ctx, path) })
	reads.Go(func() { added = git(ctx, path, "rev-list", "--count", before+"..@{upstream}") })
	// Git can exit successfully even when reapplying the autostash leaves conflicts.
	reads.Go(func() { unmerged = git(ctx, path, "diff", "--name-only", "--diff-filter=U") })
	reads.Wait()

	if !pulled.ok || unmerged.stdout != "" {
		result.Failure = failure

		return result
	}

	// A single-branch clone may lack the upstream ref needed by rev-list.
	result.Added, _ = strconv.Atoi(strings.TrimSpace(added.stdout))

	return result
}
