package repos

import (
	"context"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Fetch reports a failed fetch in its result, since the tracking still applies.
func (s *Service) Fetch(ctx context.Context, path string) FetchResult {
	// A killed git leaves its lock files behind, which fail every later fetch.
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

// Pull reports a failed pull in its result, since the tracking still applies.
func (s *Service) Pull(ctx context.Context, path string, command PullCommand) PullResult {
	ctx = context.WithoutCancel(ctx)

	// Git keeps a paused rebase's state in one of these directories, even after switching branches.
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

	// A conflicted rebase detaches HEAD, hiding the repository from branch scans.
	if command == Rebase && !paused && !pulled.ok && git(ctx, path, "rebase", "--abort").ok {
		failure += "\n\nRebase aborted, so the branch is unchanged."
	}

	var result PullResult
	var added, unmerged output

	var reads sync.WaitGroup
	reads.Go(func() { result.Tracking = readTracking(ctx, path) })
	reads.Go(func() { added = git(ctx, path, "rev-list", "--count", before+"..@{upstream}") })
	// Git still exits cleanly when the stashed changes conflict on top of the rebased branch.
	reads.Go(func() { unmerged = git(ctx, path, "diff", "--name-only", "--diff-filter=U") })
	reads.Wait()

	if !pulled.ok || unmerged.stdout != "" {
		result.Failure = failure

		return result
	}

	// A single-branch clone keeps no record of an upstream on another branch, which leaves no count.
	result.Added, _ = strconv.Atoi(strings.TrimSpace(added.stdout))

	return result
}
