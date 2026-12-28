package repos

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

func readTracking(ctx context.Context, path string) Tracking {
	remote := strings.TrimSpace(git(ctx, path, "ls-remote", "--get-url").stdout)
	page, commits := pagesOf(remote)
	tracking := Tracking{Remote: Remote{URL: remote, Page: page}}

	var reads sync.WaitGroup
	reads.Go(func() { tracking.Sync = readSync(ctx, path) })
	reads.Go(func() { tracking.History = readHistory(ctx, path, commits) })
	reads.Wait()

	return tracking
}

func readSync(ctx context.Context, path string) *Sync {
	counts := git(ctx, path, "rev-list", "--left-right", "--count", "HEAD...@{upstream}")

	var sync Sync
	if _, err := fmt.Sscan(counts.stdout, &sync.Ahead, &sync.Behind); err != nil {
		return nil
	}

	return &sync
}

func readHistory(ctx context.Context, path, commits string) History {
	var unpushed, bases output

	var reads sync.WaitGroup
	reads.Go(func() { unpushed = log(ctx, path, "@{upstream}..HEAD") })
	reads.Go(func() { bases = git(ctx, path, "merge-base", "--all", "HEAD", "@{upstream}") })
	reads.Wait()

	pushedFrom := []string{"HEAD"}
	if unpushed.ok {
		pushedFrom = strings.Split(strings.TrimSpace(bases.stdout), "\n")
	}

	return History{
		Unpushed: parseLog(unpushed.stdout, ""),
		Pushed:   parseLog(log(ctx, path, pushedFrom...).stdout, commits),
	}
}

func log(ctx context.Context, path string, revisions ...string) output {
	return git(ctx, path, append([]string{
		"log", "--no-show-signature", "--max-count=10", "--format=%h%x1f%s%x1f%an%x1f%ct",
	}, revisions...)...)
}

func parseLog(stdout, commits string) []Commit {
	var parsed []Commit

	for line := range strings.Lines(stdout) {
		fields := strings.Split(strings.TrimSuffix(line, "\n"), "\x1f")
		if len(fields) != 4 {
			continue
		}

		seconds, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil {
			continue
		}

		commit := Commit{Hash: fields[0], Subject: fields[1], Author: fields[2], Date: time.Unix(seconds, 0)}
		if commits != "" {
			commit.URL = commits + commit.Hash
		}

		parsed = append(parsed, commit)
	}

	return parsed
}
