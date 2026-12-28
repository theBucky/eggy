package repos

import (
	"net/url"
	"regexp"
	"strings"
)

var scpRemote = regexp.MustCompile(`^(?:[^@/]+@)?([^/:]+):(.+)$`)

// pagesOf returns the web page of a remote and the prefix of its commits' pages, or empty strings
// when the remote is not on the web.
func pagesOf(remote string) (repo, commits string) {
	if scp := scpRemote.FindStringSubmatch(remote); scp != nil && !strings.HasPrefix(scp[2], "//") {
		remote = "ssh://" + scp[1] + "/" + scp[2]
	}

	parsed, err := url.Parse(remote)
	if err != nil {
		return "", ""
	}

	var origin string

	switch parsed.Scheme {
	case "https", "http":
		origin = parsed.Scheme + "://" + parsed.Host
	case "ssh", "git":
		origin = "https://" + parsed.Hostname()
	default:
		return "", ""
	}

	route := "commit"

	switch host := parsed.Hostname(); {
	case host == "bitbucket.org":
		route = "commits"
	case strings.HasSuffix(host, ".googlesource.com"):
		route = "+"
	}

	repo = origin + strings.TrimSuffix(strings.TrimSuffix(parsed.EscapedPath(), "/"), ".git")

	return repo, repo + "/" + route + "/"
}
