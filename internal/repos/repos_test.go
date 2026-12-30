package repos_test

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/theBucky/eggy/internal/repos"
	"github.com/theBucky/eggy/internal/repos/repotest"
	"github.com/theBucky/eggy/internal/testutil"
)

func TestMain(m *testing.M) {
	testutil.RunWithLogin(m)
}

func expectSync(t *testing.T, tracking repos.Tracking, want repos.Sync) {
	t.Helper()

	if tracking.Sync == nil || *tracking.Sync != want {
		t.Fatalf("sync is %+v, want %+v", tracking.Sync, want)
	}
}

func expectSubjects(t *testing.T, commits []repos.Commit, want ...string) {
	t.Helper()

	var subjects []string
	for _, commit := range commits {
		subjects = append(subjects, commit.Subject)
	}
	if !slices.Equal(subjects, want) {
		t.Fatalf("commits %q, want %q", subjects, want)
	}
}

func TestScanListsBranchesWithUpstream(t *testing.T) {
	t.Parallel()
	var service repos.Service
	root := t.TempDir()
	mine, origin := repotest.Pair(t, root)
	local := filepath.Join(root, "local")
	repotest.Clone(t, origin, local)
	repotest.Git(t, local, "switch", "--create", "local")
	repotest.Git(t, root, "init", "untracked")
	repotest.Commit(t, mine, "mine", "local")

	found, err := service.Scan(t.Context(), root)
	if err != nil || len(found) != 1 {
		t.Fatalf("got %+v, %v", found, err)
	}

	repo := found[0]
	if repo.Path != mine || repo.Branch != "main" || repo.Upstream != "origin/main" {
		t.Fatalf("got %+v", repo)
	}

	if want := (repos.Remote{URL: origin}); repo.Tracking.Remote != want {
		t.Fatalf("remote is %+v", repo.Tracking.Remote)
	}

	expectSync(t, repo.Tracking, repos.Sync{Ahead: 1})
	expectSubjects(t, repo.Tracking.History.Unpushed, "mine: local")
	expectSubjects(t, repo.Tracking.History.Pushed, "notes.txt: first")
}

func TestScanLinksOnlyPublishedCommits(t *testing.T) {
	t.Parallel()
	var service repos.Service
	mine, _ := repotest.Pair(t, t.TempDir())
	repotest.Commit(t, mine, "mine", "unpublished")
	repotest.Git(t, mine, "remote", "set-url", "origin", "git@bitbucket.org:team/repo.git")
	found, err := service.Scan(t.Context(), mine)
	if err != nil || len(found) != 1 {
		t.Fatalf("scan: %+v, %v", found, err)
	}
	tracking := found[0].Tracking
	history := tracking.History
	const page = "https://bitbucket.org/team/repo"
	if tracking.Remote.Page != page || len(history.Pushed) != 1 || len(history.Unpushed) != 1 {
		t.Fatalf("unexpected published history: %+v", tracking)
	}
	want := page + "/commits/" + repotest.Git(t, mine, "rev-parse", "--short", "HEAD^")
	if history.Unpushed[0].URL != "" || history.Pushed[0].URL != want {
		t.Fatalf("unexpected remote or commit links: %+v", tracking)
	}
}

func TestScanTellsWhichWorktreesShareRefs(t *testing.T) {
	t.Parallel()
	var service repos.Service
	root := t.TempDir()
	mine, origin := repotest.Pair(t, root)
	linked := filepath.Join(root, "group/linked")
	independent := filepath.Join(root, "other")
	repotest.Clone(t, origin, independent)
	repotest.Git(t, mine, "worktree", "add", "--track", "-b", "linked", linked, "origin/main")

	for _, ignored := range []string{".hidden", "node_modules"} {
		repotest.Clone(t, origin, filepath.Join(root, ignored, "clone"))
	}

	found, err := service.Scan(t.Context(), root)
	testutil.Must(t, err)

	folders := map[string]string{}
	for _, repo := range found {
		folders[repo.Path] = repo.CommonDir
	}

	// Git reports resolved worktree paths.
	resolved, err := filepath.EvalSymlinks(root)
	testutil.Must(t, err)

	if want := map[string]string{
		linked:      filepath.Join(resolved, "mine/.git"),
		mine:        filepath.Join(resolved, "mine/.git"),
		independent: filepath.Join(resolved, "other/.git"),
	}; !maps.Equal(folders, want) {
		t.Fatalf("got %q, want %q", folders, want)
	}
}

func TestFetchReportsDeletedUpstream(t *testing.T) {
	t.Parallel()
	var service repos.Service
	mine, origin := repotest.Pair(t, t.TempDir())
	repotest.Git(t, mine, "switch", "--create", "feature")
	repotest.Git(t, mine, "push", "--set-upstream", "origin", "feature")
	repotest.Git(t, origin, "branch", "-D", "feature")
	repotest.Git(t, mine, "config", "fetch.prune", "true")

	result := service.Fetch(t.Context(), mine)

	if result.Failure != "The upstream branch no longer exists." || result.Tracking.Sync != nil {
		t.Fatalf("got %+v", result)
	}
}

func TestOnlyPullChangesTheWorkingTree(t *testing.T) {
	t.Parallel()
	var service repos.Service
	mine, origin := repotest.Pair(t, t.TempDir())
	repotest.Commit(t, origin, "notes.txt", "one")
	repotest.Commit(t, origin, "notes.txt", "two")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	fetched := service.Fetch(ctx, mine)

	if fetched.Failure != "" {
		t.Fatal(fetched.Failure)
	}

	expectSync(t, fetched.Tracking, repos.Sync{Behind: 2})
	testutil.ExpectFile(t, filepath.Join(mine, "notes.txt"), "first")

	pulled := service.Pull(t.Context(), mine, repos.Pull)

	if pulled.Failure != "" || pulled.Added != 2 {
		t.Fatalf("got %+v", pulled)
	}

	expectSync(t, pulled.Tracking, repos.Sync{})
	testutil.ExpectFile(t, filepath.Join(mine, "notes.txt"), "two")

	expectSubjects(t, pulled.Tracking.History.Pushed, "notes.txt: two", "notes.txt: one", "notes.txt: first")

	if again := service.Pull(t.Context(), mine, repos.Pull); again.Failure != "" || again.Added != 0 {
		t.Fatalf("got %+v", again)
	}
}

func TestPullLeavesDivergedBranch(t *testing.T) {
	t.Parallel()
	var service repos.Service
	mine, origin := repotest.Pair(t, t.TempDir())
	repotest.Commit(t, origin, "notes.txt", "theirs")
	repotest.Commit(t, mine, "mine", "local")
	head := repotest.Git(t, mine, "rev-parse", "HEAD")

	result := service.Pull(t.Context(), mine, repos.Pull)

	if result.Failure == "" {
		t.Fatal("the pull succeeded")
	}

	expectSync(t, result.Tracking, repos.Sync{Ahead: 1, Behind: 1})

	if after := repotest.Git(t, mine, "rev-parse", "HEAD"); after != head {
		t.Fatalf("HEAD moved from %s to %s", head, after)
	}
}

func TestRebaseKeepsLocalWork(t *testing.T) {
	t.Parallel()
	var service repos.Service
	mine, origin := repotest.Pair(t, t.TempDir())
	repotest.Commit(t, origin, "notes.txt", "theirs")
	repotest.Commit(t, mine, "mine", "local")
	repotest.Write(t, mine, "mine", "uncommitted")

	result := service.Pull(t.Context(), mine, repos.Rebase)

	if result.Failure != "" || result.Added != 1 {
		t.Fatalf("got %+v", result)
	}

	expectSync(t, result.Tracking, repos.Sync{Ahead: 1})
	testutil.ExpectFile(t, filepath.Join(mine, "notes.txt"), "theirs")
	testutil.ExpectFile(t, filepath.Join(mine, "mine"), "uncommitted")
}

func TestConflictedRebaseIsAbortedAfterPageIsGone(t *testing.T) {
	t.Parallel()
	var service repos.Service
	mine, origin := repotest.Pair(t, t.TempDir())
	repotest.Commit(t, mine, "mine", "local")
	repotest.Commit(t, origin, "notes.txt", "theirs")
	repotest.Commit(t, mine, "notes.txt", "ours")
	repotest.Write(t, mine, "mine", "uncommitted")
	head := repotest.Git(t, mine, "rev-parse", "HEAD")

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if result := service.Pull(ctx, mine, repos.Rebase); !strings.HasSuffix(result.Failure, "\n\nRebase aborted, so the branch is unchanged.") {
		t.Fatalf("got %+v", result)
	}

	if branch := repotest.Git(t, mine, "symbolic-ref", "--short", "HEAD"); branch != "main" {
		t.Fatalf("on %s", branch)
	}

	if after := repotest.Git(t, mine, "rev-parse", "HEAD"); after != head {
		t.Fatalf("HEAD moved from %s to %s", head, after)
	}

	if status := repotest.Git(t, mine, "status", "--porcelain"); status != " M mine" {
		t.Fatalf("status is %q", status)
	}

	testutil.ExpectFile(t, filepath.Join(mine, "mine"), "uncommitted")
}

func TestPausedRebaseIsNeverAborted(t *testing.T) {
	t.Parallel()
	var service repos.Service
	mine, origin := repotest.Pair(t, t.TempDir())
	repotest.Commit(t, origin, "notes.txt", "theirs")
	repotest.Commit(t, mine, "notes.txt", "ours")

	if output, err := repotest.Run(t, mine, "pull", "--rebase"); err == nil {
		t.Fatalf("the rebase did not pause: %s", output)
	}

	if result := service.Pull(t.Context(), mine, repos.Rebase); result.Failure == "" {
		t.Fatal("the pull succeeded")
	}

	if got := repotest.Git(t, mine, "status", "--porcelain"); got != "UU notes.txt" {
		t.Fatalf("paused conflict is %q, want UU notes.txt", got)
	}
	repotest.Git(t, mine, "rebase", "--abort")
	testutil.ExpectFile(t, filepath.Join(mine, "notes.txt"), "ours")
}

func TestAutostashConflictIsFailure(t *testing.T) {
	t.Parallel()
	var service repos.Service
	mine, origin := repotest.Pair(t, t.TempDir())
	repotest.Commit(t, origin, "notes.txt", "theirs")
	repotest.Write(t, mine, "notes.txt", "uncommitted")

	if result := service.Pull(t.Context(), mine, repos.Rebase); result.Failure == "" {
		t.Fatal("the pull succeeded")
	}

	if got := repotest.Git(t, mine, "show", "stash@{0}:notes.txt"); got != "uncommitted" {
		t.Fatalf("stash contains %q, want uncommitted", got)
	}
}

func TestShowDiffsMergeAgainstFirstParent(t *testing.T) {
	t.Parallel()
	var service repos.Service
	mine := repotest.Init(t)
	repotest.Commit(t, mine, "notes.txt", "first")
	repotest.Git(t, mine, "switch", "--create", "feature")
	repotest.Commit(t, mine, "feature", "merged")
	repotest.Git(t, mine, "switch", "main")
	repotest.Commit(t, mine, "mine", "local")
	repotest.Git(t, mine, "merge", "--no-ff", "--message", "Merge", "--message", "With a body.", "feature")
	repotest.Git(t, mine, "config", "diff.noprefix", "true")

	patch, err := service.Show(t.Context(), mine, "HEAD")

	if err != nil || patch.Body != "With a body." {
		t.Fatalf("got %+v, %v", patch, err)
	}

	if !strings.Contains(patch.Diff, "+++ b/feature") || strings.Contains(patch.Diff, "+++ b/mine") {
		t.Fatalf("diff is %s", patch.Diff)
	}
}

func TestShowReplacesTextThatIsNotUTF8(t *testing.T) {
	t.Parallel()
	var service repos.Service
	mine := repotest.Init(t)
	repotest.Commit(t, mine, "latin1", "caf\xe9\n")

	patch, err := service.Show(t.Context(), mine, "HEAD")

	if err != nil || !strings.HasSuffix(patch.Diff, "\n+caf\uFFFD\n") {
		t.Fatalf("got %q, %v", patch.Diff, err)
	}
}
