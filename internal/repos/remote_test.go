package repos

import (
	"net/url"
	"testing"

	"github.com/theBucky/eggy/internal/testutil"
)

func TestRemoteCredentialsNeverReachBrowserLinks(t *testing.T) {
	check := func(user, password string) bool {
		remote := url.URL{
			Scheme: "https", Host: "example.com", User: url.UserPassword(user, password),
			Path: "/team/project name.git", RawQuery: "key=secret", Fragment: "branch",
		}
		repo, commits := pagesOf(remote.String())
		return repo == "https://example.com/team/project%20name" && commits == "https://example.com/team/project%20name/commit/"
	}
	testutil.Check(t, 100, check)
}

func TestRemotePagesFollowHostAndTransport(t *testing.T) {
	for _, test := range []struct{ remote, repo, commits string }{
		{"https://github.com/a/b.git", "https://github.com/a/b", "https://github.com/a/b/commit/"},
		{"https://user:token@github.com/a/b", "https://github.com/a/b", "https://github.com/a/b/commit/"},
		{"git@github.com:a/b.git", "https://github.com/a/b", "https://github.com/a/b/commit/"},
		{"ssh://git@host.dev:2222/a/b", "https://host.dev/a/b", "https://host.dev/a/b/commit/"},
		{"http://host.dev:8080/a/b/", "http://host.dev:8080/a/b", "http://host.dev:8080/a/b/commit/"},
		{"git@bitbucket.org:a/b", "https://bitbucket.org/a/b", "https://bitbucket.org/a/b/commits/"},
		{"https://go.googlesource.com/go", "https://go.googlesource.com/go", "https://go.googlesource.com/go/+/"},
		{"/srv/git/a.git", "", ""},
		{"file:///srv/git/a.git", "", ""},
	} {
		if repo, commits := pagesOf(test.remote); repo != test.repo || commits != test.commits {
			t.Errorf("%q: got %q, %q", test.remote, repo, commits)
		}
	}
}
