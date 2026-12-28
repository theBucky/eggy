package repos

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

func (s *Service) Scan(ctx context.Context, root string) ([]Repo, error) {
	paths := findRepos(root)
	found := make([]*Repo, len(paths))
	queue := make(chan int)

	var readers sync.WaitGroup
	for range 16 {
		readers.Go(func() {
			for index := range queue {
				found[index] = readRepo(ctx, paths[index])
			}
		})
	}

	for index := range paths {
		queue <- index
	}

	close(queue)
	readers.Wait()

	var repos []Repo
	for _, repo := range found {
		if repo != nil {
			repos = append(repos, *repo)
		}
	}

	return repos, ctx.Err()
}

func findRepos(dir string) []string {
	// A folder that cannot be read holds no repositories to show.
	entries, _ := os.ReadDir(dir)

	if slices.ContainsFunc(entries, func(entry fs.DirEntry) bool { return entry.Name() == ".git" }) {
		return []string{dir}
	}

	var paths []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") && entry.Name() != "node_modules" {
			paths = append(paths, findRepos(filepath.Join(dir, entry.Name()))...)
		}
	}

	return paths
}

var trackedHead = regexp.MustCompile(`(?m)^\*(\S+) (\S+)$`)

// readRepo returns nil when the current branch has no upstream.
func readRepo(ctx context.Context, path string) *Repo {
	// Upstream config survives a missing local ref, where `@{upstream}` fails.
	heads := git(ctx, path, "for-each-ref", "--format=%(HEAD)%(refname:lstrip=2) %(upstream:short)", "refs/heads")

	head := trackedHead.FindStringSubmatch(heads.stdout)
	if head == nil {
		return nil
	}

	commonDir := git(ctx, path, "rev-parse", "--path-format=absolute", "--git-common-dir")

	return &Repo{
		Path:      path,
		CommonDir: strings.TrimSpace(commonDir.stdout),
		Branch:    head[1],
		Upstream:  head[2],
		Tracking:  readTracking(ctx, path),
	}
}
