package feeds

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/testutil"
)

func TestPickArchive(t *testing.T) {
	for _, test := range []struct {
		arch     string
		urls     []string
		expected string
	}{
		{"arm64", []string{"App-x64.zip", "App-arm64.zip"}, "App-arm64.zip"},
		{"x64", []string{"App-arm64.zip", "App-x64.zip"}, "App-x64.zip"},
		{"x64", []string{"App-arm64.zip", "App.zip"}, "App.zip"},
		{"arm64", []string{"App.dmg", "App.zip"}, "App.zip"},
		{"x64", []string{"App-arm64.zip"}, ""},
		{"arm64", []string{"App-arm64.dmg", "App-x64.zip"}, ""},
	} {
		var files []archiveFile
		for _, url := range test.urls {
			files = append(files, archiveFile{URL: url})
		}

		file, err := pickArchive(files, test.arch)
		if file.URL != test.expected || (err == nil) != (test.expected != "") {
			t.Errorf("%v on %s gives %q, %v", test.urls, test.arch, file.URL, err)
		}
	}
}

func TestGenericFeedReadsTheRelease(t *testing.T) {
	const info = `version: 2.0.0
files:
  - url: App.zip
    sha512: YQ==
    size: 10
releaseDate: 2025-07-01T10:00:00.000Z
`
	mux := http.NewServeMux()
	mux.HandleFunc("/updates/latest-mac.yml", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, info) })
	mux.HandleFunc("/updates/beta-mac.yml", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "version: 2.0.0") })
	server := httptest.NewServer(mux)
	defer server.Close()

	app := bundle.Bundle{Version: "1.0.0"}
	feed, err := genericFeed(app, server.URL+"/updates", "latest")
	testutil.Must(t, err)
	updates, err := feed.Check(t.Context())
	expectRelease(t, updates, err, &Release{
		Version: "2.0.0", Build: "2.0.0",
		Date: time.Date(2025, 7, 1, 10, 0, 0, 0, time.UTC),
		URL:  server.URL + "/updates/App.zip", Size: 10,
	}, "")

	beta, err := genericFeed(app, server.URL+"/updates/", "beta")
	testutil.Must(t, err)
	updates, err = beta.Check(t.Context())
	expectRelease(t, updates, err, nil, "The update feed is malformed.")
}
