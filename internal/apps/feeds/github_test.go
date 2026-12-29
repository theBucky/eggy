package feeds

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theBucky/eggy/internal/apps/bundle"
)

func serveReleases(t *testing.T, tags []string, files map[string]string) gitHubReleases {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/releases.atom", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "<feed>")
		for _, tag := range tags {
			fmt.Fprintf(w, `<entry><link href="https://github.com/a/b/releases/tag/%s"/></entry>`, tag)
		}
		fmt.Fprint(w, "</feed>")
	})

	for path, content := range files {
		mux.HandleFunc("/releases/"+path, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, content) })
	}

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return gitHubReleases(server.URL + "/releases")
}

func infoOf(version string) string {
	return "version: " + version + "\nfiles:\n  - url: My App.zip\n    sha512: YQ==\n"
}

func TestGitHubFeedStaysOnTheInstalledChannel(t *testing.T) {
	releases := serveReleases(t,
		[]string{"mobile-9", "v1.9.5", "v4.0.0-nightly.1", "v3.0.0-beta.1", "v3.0.0-alpha.1", "v2.0.0"},
		map[string]string{
			"latest": `{"tag_name": "v2.0.0"}`,
			"download/v4.0.0-nightly.1/nightly-mac.yml": infoOf("4.0.0-nightly.1"),
			"download/v3.0.0-beta.1/latest-mac.yml":     infoOf("3.0.0-beta.1"),
			"download/v3.0.0-alpha.1/alpha-mac.yml":     infoOf("3.0.0-alpha.1"),
			"download/v1.9.5/latest-mac.yml":            infoOf("1.9.5"),
			"download/v2.0.0/latest-mac.yml":            infoOf("2.0.0"),
		})

	for installed, tag := range map[string]string{
		"1.0.0":           "v2.0.0",
		"1.0.0-alpha.1":   "v3.0.0-beta.1",
		"1.0.0-beta.1":    "v3.0.0-beta.1",
		"1.0.0-nightly.1": "v4.0.0-nightly.1",
		"2.0.0":           "",
		"2.1.0":           "",
	} {
		expected := ""
		if tag != "" {
			expected = releases.file(tag, "My-App.zip")
		}

		feed := gitHubFeed(bundle.Bundle{Version: installed}, releases, "latest")

		if got := answerOf(feed.Check(t.Context())); got != expected {
			t.Errorf("%s is offered %q, want %q", installed, got, expected)
		}
	}

	feed := gitHubFeed(bundle.Bundle{Version: "1.0.0-canary.1"}, releases, "latest")

	if got := answerOf(feed.Check(t.Context())); got != "The repository has no release for this channel." {
		t.Errorf("a channel without releases is offered %q", got)
	}
}

func TestGitHubFeedFindsAStableReleaseFromACustomChannel(t *testing.T) {
	releases := serveReleases(t, []string{"v2.0.0"}, map[string]string{
		"download/v2.0.0/latest-mac.yml": infoOf("2.0.0"),
	})

	feed := gitHubFeed(bundle.Bundle{Version: "1.0.0-beta.1"}, releases, "beta")

	if got, want := answerOf(feed.Check(t.Context())), releases.file("v2.0.0", "My-App.zip"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestGitHubAssetFeedOffersTheNewestStableReleaseWithABuildForMacOS(t *testing.T) {
	releases := serveReleases(t,
		[]string{"7.1.1", "8.0.0-beta.1", "7.3.0", "7.2.0", "7.1.0"},
		map[string]string{
			"download/8.0.0-beta.1/mac.dmg": "beta",
			"download/7.2.0/mac.dmg":        "newest",
			"download/7.1.1/mac.dmg":        "patch of an older release",
			"download/7.1.0/mac.dmg":        "installed",
		})

	for installed, expected := range map[string]string{
		"7.1.0": releases.file("7.2.0", "mac.dmg"),
		"7.2.0": "",
	} {
		feed := gitHubAssetFeed(bundle.Bundle{Version: installed}, releases, func(string) string { return "mac.dmg" })

		if got := answerOf(feed.Check(t.Context())); got != expected {
			t.Errorf("%s is offered %q, want %q", installed, got, expected)
		}
	}
}
