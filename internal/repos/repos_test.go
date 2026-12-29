package repos_test

import (
	"context"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theBucky/eggy/internal/repos"
)

var service = &repos.Service{}

func TestMain(m *testing.M) {
	os.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	os.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")
	os.Setenv("SHELL", "/bin/sh")
	os.Exit(m.Run())
}

func tryGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()

	return strings.TrimSpace(string(output)), err
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()

	output, err := tryGit(dir, args...)
	if err != nil {
		t.Fatalf("git %s: %s", strings.Join(args, " "), output)
	}

	return output
}

func write(t *testing.T, repo, file, content string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(repo, file), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func expectFile(t *testing.T, repo, file, want string) {
	t.Helper()

	if got, err := os.ReadFile(filepath.Join(repo, file)); err != nil || string(got) != want {
		t.Fatalf("%s holds %q, %v; want %q", file, got, err, want)
	}
}

func commit(t *testing.T, repo, file, content string) {
	t.Helper()
	write(t, repo, file, content)
	git(t, repo, "add", "--all")
	git(t, repo, "commit", "--message", file+": "+content)
}

func publish(t *testing.T, repo, content string) {
	t.Helper()
	commit(t, repo, "shared", content)
	git(t, repo, "push")
}

func clone(t *testing.T, root, name string) string {
	t.Helper()

	path := filepath.Join(root, name)
	git(t, root, "clone", "--quiet", filepath.Join(root, "origin"), name)
	git(t, path, "config", "user.name", name)
	git(t, path, "config", "user.email", name+"@example.com")

	return path
}

func setup(t *testing.T) (root, mine, theirs string) {
	t.Helper()

	root = t.TempDir()
	git(t, root, "init", "--bare", "--initial-branch", "main", "origin")
	theirs = clone(t, root, "theirs")
	commit(t, theirs, "shared", "base")
	git(t, theirs, "push", "--set-upstream", "origin", "HEAD:main")

	return root, clone(t, root, "mine"), theirs
}

func expectSync(t *testing.T, tracking repos.Tracking, want repos.Sync) {
	t.Helper()

	if tracking.Sync == nil || *tracking.Sync != want {
		t.Fatalf("sync is %+v, want %+v", tracking.Sync, want)
	}
}

func fetch(t *testing.T, path string) repos.FetchResult {
	t.Helper()

	return service.Fetch(t.Context(), path)
}

func pull(t *testing.T, path string, command repos.PullCommand) repos.PullResult {
	t.Helper()

	return service.Pull(t.Context(), path, command)
}

func TestScanListsBranchesWithUpstream(t *testing.T) {
	root, mine, theirs := setup(t)
	git(t, theirs, "switch", "--create", "local")
	git(t, root, "init", "untracked")
	commit(t, mine, "mine", "local")

	found, err := service.Scan(t.Context(), root)
	if err != nil || len(found) != 1 {
		t.Fatalf("got %+v, %v", found, err)
	}

	repo := found[0]
	if repo.Path != mine || repo.Branch != "main" || repo.Upstream != "origin/main" {
		t.Fatalf("got %+v", repo)
	}

	if want := (repos.Remote{URL: filepath.Join(root, "origin")}); repo.Tracking.Remote != want {
		t.Fatalf("remote is %+v", repo.Tracking.Remote)
	}

	expectSync(t, repo.Tracking, repos.Sync{Ahead: 1})

	history := repo.Tracking.History
	if len(history.Unpushed) != 1 || history.Unpushed[0].Subject != "mine: local" {
		t.Fatalf("unpushed is %+v", history.Unpushed)
	}

	if len(history.Pushed) != 1 || history.Pushed[0].Subject != "shared: base" {
		t.Fatalf("pushed is %+v", history.Pushed)
	}
}

// Git locks the refs that worktrees share, so the page runs their commands one after another.
func TestScanTellsWhichWorktreesShareRefs(t *testing.T) {
	root, mine, theirs := setup(t)
	linked := filepath.Join(root, "group/linked")
	git(t, mine, "worktree", "add", "--track", "-b", "linked", linked, "origin/main")

	for _, ignored := range []string{".hidden", "node_modules"} {
		git(t, root, "clone", "--quiet", "origin", filepath.Join(ignored, "clone"))
	}

	found, err := service.Scan(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}

	folders := map[string]string{}
	for _, repo := range found {
		folders[repo.Path] = repo.CommonDir
	}

	// Git resolves the links that the temporary folder is behind.
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}

	if want := map[string]string{
		linked: filepath.Join(resolved, "mine/.git"),
		mine:   filepath.Join(resolved, "mine/.git"),
		theirs: filepath.Join(resolved, "theirs/.git"),
	}; !maps.Equal(folders, want) {
		t.Fatalf("got %q, want %q", folders, want)
	}
}

func TestFetchReportsDeletedUpstream(t *testing.T) {
	_, mine, theirs := setup(t)
	git(t, mine, "switch", "--create", "feature")
	git(t, mine, "push", "--set-upstream", "origin", "feature")
	git(t, theirs, "push", "origin", "--delete", "feature")
	git(t, mine, "config", "fetch.prune", "true")

	result := fetch(t, mine)

	if result.Failure != "The upstream branch no longer exists." || result.Tracking.Sync != nil {
		t.Fatalf("got %+v", result)
	}
}

func TestOnlyPullChangesTheWorkingTree(t *testing.T) {
	_, mine, theirs := setup(t)
	publish(t, theirs, "one")
	publish(t, theirs, "two")

	fetched := fetch(t, mine)

	if fetched.Failure != "" {
		t.Fatal(fetched.Failure)
	}

	expectSync(t, fetched.Tracking, repos.Sync{Behind: 2})
	expectFile(t, mine, "shared", "base")

	pulled := pull(t, mine, repos.Pull)

	if pulled.Failure != "" || pulled.Added != 2 {
		t.Fatalf("got %+v", pulled)
	}

	expectSync(t, pulled.Tracking, repos.Sync{})
	expectFile(t, mine, "shared", "two")

	if again := pull(t, mine, repos.Pull); again.Failure != "" || again.Added != 0 {
		t.Fatalf("got %+v", again)
	}
}

func TestPullLeavesDivergedBranch(t *testing.T) {
	_, mine, theirs := setup(t)
	publish(t, theirs, "theirs")
	commit(t, mine, "mine", "local")
	head := git(t, mine, "rev-parse", "HEAD")

	result := pull(t, mine, repos.Pull)

	if result.Failure == "" {
		t.Fatal("the pull succeeded")
	}

	expectSync(t, result.Tracking, repos.Sync{Ahead: 1, Behind: 1})

	if after := git(t, mine, "rev-parse", "HEAD"); after != head {
		t.Fatalf("HEAD moved from %s to %s", head, after)
	}
}

func TestRebaseKeepsLocalWork(t *testing.T) {
	_, mine, theirs := setup(t)
	publish(t, theirs, "theirs")
	commit(t, mine, "mine", "local")
	write(t, mine, "mine", "uncommitted")

	result := pull(t, mine, repos.Rebase)

	if result.Failure != "" || result.Added != 1 {
		t.Fatalf("got %+v", result)
	}

	expectSync(t, result.Tracking, repos.Sync{Ahead: 1})
	expectFile(t, mine, "shared", "theirs")
	expectFile(t, mine, "mine", "uncommitted")
}

func TestConflictedRebaseIsAbortedAfterPageIsGone(t *testing.T) {
	_, mine, theirs := setup(t)
	commit(t, mine, "mine", "local")
	publish(t, theirs, "theirs")
	commit(t, mine, "shared", "ours")
	write(t, mine, "mine", "uncommitted")
	head := git(t, mine, "rev-parse", "HEAD")

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if result := service.Pull(ctx, mine, repos.Rebase); !strings.HasSuffix(result.Failure, "\n\nRebase aborted, so the branch is unchanged.") {
		t.Fatalf("got %+v", result)
	}

	if branch := git(t, mine, "symbolic-ref", "--short", "HEAD"); branch != "main" {
		t.Fatalf("on %s", branch)
	}

	if after := git(t, mine, "rev-parse", "HEAD"); after != head {
		t.Fatalf("HEAD moved from %s to %s", head, after)
	}

	if status := git(t, mine, "status", "--porcelain"); status != "M mine" {
		t.Fatalf("status is %q", status)
	}

	expectFile(t, mine, "mine", "uncommitted")
}

func TestPausedRebaseIsNeverAborted(t *testing.T) {
	_, mine, theirs := setup(t)
	publish(t, theirs, "theirs")
	commit(t, mine, "shared", "ours")

	if output, err := tryGit(mine, "pull", "--rebase"); err == nil {
		t.Fatalf("the rebase did not pause: %s", output)
	}

	if result := pull(t, mine, repos.Rebase); result.Failure == "" {
		t.Fatal("the pull succeeded")
	}

	if _, err := os.Stat(filepath.Join(mine, ".git/rebase-merge")); err != nil {
		t.Fatal(err)
	}
}

func TestAutostashConflictIsFailure(t *testing.T) {
	_, mine, theirs := setup(t)
	publish(t, theirs, "theirs")
	write(t, mine, "shared", "uncommitted")

	if result := pull(t, mine, repos.Rebase); result.Failure == "" {
		t.Fatal("the pull succeeded")
	}

	if git(t, mine, "stash", "list") == "" {
		t.Fatal("the uncommitted changes are gone")
	}
}

func TestShowDiffsMergeAgainstFirstParent(t *testing.T) {
	_, mine, _ := setup(t)
	git(t, mine, "switch", "--create", "feature")
	commit(t, mine, "feature", "merged")
	git(t, mine, "switch", "main")
	commit(t, mine, "mine", "local")
	git(t, mine, "merge", "--no-ff", "--message", "Merge", "--message", "With a body.", "feature")
	// The page parses the paths by their prefixes, which this setting leaves out.
	git(t, mine, "config", "diff.noprefix", "true")

	patch, err := service.Show(t.Context(), mine, "HEAD")

	if err != nil || patch.Body != "With a body." {
		t.Fatalf("got %+v, %v", patch, err)
	}

	if !strings.Contains(patch.Diff, "+++ b/feature") || strings.Contains(patch.Diff, "+++ b/mine") {
		t.Fatalf("diff is %s", patch.Diff)
	}
}

func TestShowReplacesTextThatIsNotUTF8(t *testing.T) {
	_, mine, _ := setup(t)
	commit(t, mine, "latin1", "caf\xe9\n")

	patch, err := service.Show(t.Context(), mine, "HEAD")

	if err != nil || !strings.HasSuffix(patch.Diff, "\n+caf\uFFFD\n") {
		t.Fatalf("got %q, %v", patch.Diff, err)
	}
}
