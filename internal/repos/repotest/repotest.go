package repotest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theBucky/eggy/internal/testutil"
)

const (
	author = "user.name=Ada"
	email  = "user.email=ada@example.com"
)

func Run(t testing.TB, dir string, args ...string) (string, error) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "git", append([]string{"-c", author, "-c", email}, args...)...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null"}
	out, err := cmd.CombinedOutput()
	return strings.TrimSuffix(string(out), "\n"), err
}

func Git(t testing.TB, dir string, args ...string) string {
	t.Helper()

	out, err := Run(t, dir, args...)
	if err != nil {
		t.Fatalf("git %q in %s: %v\n%s", args, dir, err, out)
	}
	return out
}

func Init(t testing.TB) string {
	t.Helper()

	repo := t.TempDir()
	Git(t, repo, "init", "--initial-branch=main")
	return repo
}

func Pair(t testing.TB, root string) (mine, origin string) {
	t.Helper()

	origin = Init(t)
	Commit(t, origin, "notes.txt", "first")
	mine = filepath.Join(root, "mine")
	Clone(t, origin, mine)
	return mine, origin
}

func Clone(t testing.TB, origin, path string) {
	t.Helper()
	Git(t, origin, "clone", "-c", author, "-c", email, origin, path)
}

func Write(t testing.TB, repo, file, content string) {
	t.Helper()
	testutil.Must(t, os.WriteFile(filepath.Join(repo, file), []byte(content), 0o644))
}

func Commit(t testing.TB, repo, file, content string) {
	t.Helper()
	Write(t, repo, file, content)
	Git(t, repo, "add", "--", file)
	Git(t, repo, "commit", "-m", file+": "+content)
}
