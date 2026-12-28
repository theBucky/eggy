//go:build e2e

package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.Command("git", append([]string{"-c", "user.name=Ada", "-c", "user.email=ada@example.com"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")

	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %q: %v\n%s", args, err, output)
	}
}

func publish(t *testing.T, repo, content string) {
	t.Helper()
	must(t, os.WriteFile(filepath.Join(repo, "notes.txt"), []byte(content), 0o644))
	git(t, repo, "add", "--all")
	git(t, repo, "commit", "--message", "Write "+content)
	git(t, repo, "push", "origin", "HEAD:main")
}

func expectNotes(t *testing.T, repo, want string) {
	t.Helper()

	if notes, err := os.ReadFile(filepath.Join(repo, "notes.txt")); err != nil || string(notes) != want {
		t.Fatalf("the working tree holds %q, %v; want %q", notes, err, want)
	}
}

// cloneBehind clones a repository that misses the commit "Write second".
func cloneBehind(t *testing.T, home string) string {
	t.Helper()

	theirs, mine := filepath.Join(home, "theirs"), filepath.Join(home, "repo/work/mine")

	git(t, home, "init", "--bare", "--initial-branch", "main", "origin.git")
	git(t, home, "clone", "origin.git", "theirs")
	publish(t, theirs, "first")
	must(t, os.MkdirAll(filepath.Dir(mine), 0o755))
	git(t, home, "clone", "origin.git", mine)
	publish(t, theirs, "second")

	return mine
}

func TestPullBringsNewCommitsIntoTheWorkingTree(t *testing.T) {
	volume := appstest.MakeVolume(t)
	mine := cloneBehind(t, volume.Path)
	page := openEggy(t, volume)

	page.click(t, "Check")
	page.see(t, "text", "1 behind")
	expectNotes(t, mine, "first")

	page.click(t, "mine")
	page.click(t, "Pull")
	page.see(t, "text", "Up to date")
	expectNotes(t, mine, "second")

	page.click(t, "Write second")
	page.click(t, "notes.txt")
	page.see(t, "text", "second")

	must(t, os.Rename(mine, mine+"-moved"))
	page.click(t, "Write first")
	page.see(t, "alert", "Couldn't read the commit")
}

func TestPullKeepsLocalChanges(t *testing.T) {
	volume := appstest.MakeVolume(t)
	mine := cloneBehind(t, volume.Path)
	must(t, os.WriteFile(filepath.Join(mine, "notes.txt"), []byte("mine"), 0o644))

	page := openEggy(t, volume)

	page.click(t, "Check")
	page.click(t, "mine")
	page.click(t, "Pull")
	page.see(t, "alert", "Pull failed")
	page.see(t, "text", "1 behind")
	expectNotes(t, mine, "mine")
}
