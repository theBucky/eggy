//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/theBucky/eggy/internal/repos/repotest"
	"github.com/theBucky/eggy/internal/testutil"
)

func TestPullBringsNewCommitsIntoTheWorkingTree(t *testing.T) {
	t.Parallel()
	home := testutil.Home(t)
	mine, origin := repotest.Pair(t, filepath.Join(home, "repo/work"))
	repotest.Commit(t, origin, "notes.txt", "second")
	page := openEggy(t, home)

	page.checkOneUpgrade(t)
	testutil.ExpectFile(t, filepath.Join(mine, "notes.txt"), "first")

	page.clickRow(t, "1 behind")
	page.click(t, "Pull")
	page.see(t, "text", "Up to date")
	testutil.ExpectFile(t, filepath.Join(mine, "notes.txt"), "second")

	page.click(t, "notes.txt: second")
	page.click(t, "notes.txt")
	page.see(t, "text", "second")

	testutil.Must(t, os.Rename(mine, mine+"-moved"))
	page.click(t, "notes.txt: first")
	page.see(t, "alert", "Couldn't read the commit")
}

func TestPullKeepsLocalChanges(t *testing.T) {
	t.Parallel()
	home := testutil.Home(t)
	mine, origin := repotest.Pair(t, filepath.Join(home, "repo/work"))
	repotest.Commit(t, origin, "notes.txt", "second")
	repotest.Write(t, mine, "notes.txt", "mine")

	page := openEggy(t, home)

	page.click(t, "Check")
	page.click(t, "mine")
	page.click(t, "Pull")
	page.see(t, "alert", "Pull failed")
	page.see(t, "text", "1 behind")
	testutil.ExpectFile(t, filepath.Join(mine, "notes.txt"), "mine")
}

func TestUpgradeAllLeavesDivergedBranchesToAnExplicitRebase(t *testing.T) {
	t.Parallel()
	home := testutil.Home(t)
	root := filepath.Join(home, "repo/work")
	behind, origin := repotest.Pair(t, root)
	diverged := filepath.Join(root, "diverged")
	repotest.Clone(t, origin, diverged)
	repotest.Commit(t, origin, "notes.txt", "second")
	repotest.Commit(t, diverged, "mine.txt", "mine")

	page := openEggy(t, home)

	page.click(t, "Check")
	page.see(t, "heading", "2 upgrades waiting")
	page.click(t, "Upgrade all")
	page.see(t, "heading", "1 item needs attention")
	testutil.ExpectFile(t, filepath.Join(behind, "notes.txt"), "second")
	testutil.ExpectFile(t, filepath.Join(diverged, "notes.txt"), "first")

	page.click(t, "Rebase")
	page.see(t, "heading", "Everything is up to date")
	testutil.ExpectFile(t, filepath.Join(diverged, "notes.txt"), "second")
	testutil.ExpectFile(t, filepath.Join(diverged, "mine.txt"), "mine")
}
