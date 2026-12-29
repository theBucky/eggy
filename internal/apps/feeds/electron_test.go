package feeds

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/theBucky/eggy/internal/apps/bundle"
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
	info := `version: 2.0.0
files:
  - url: App.zip
    sha512: YQ==
    size: 10
releaseDate: 2025-07-01T10:00:00.000Z
`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, info) }))
	defer server.Close()

	feed, err := genericFeed(bundle.Bundle{Version: "1.0.0"}, server.URL+"/updates", "latest")
	if err != nil {
		t.Fatal(err)
	}

	updates, err := feed.Check(t.Context())
	if err != nil || len(updates) != 1 {
		t.Fatalf("got %+v, %v", updates, err)
	}

	if want := (Release{
		Version: "2.0.0",
		Build:   "2.0.0",
		Date:    time.Date(2025, 7, 1, 10, 0, 0, 0, time.UTC),
		URL:     server.URL + "/updates/App.zip",
		Size:    10,
	}); updates[0].Release != want {
		t.Fatalf("got %+v, want %+v", updates[0].Release, want)
	}

	info = "version: 2.0.0"

	if _, err := feed.Check(t.Context()); !errors.Is(err, errMalformed) {
		t.Fatalf("a feed without files gives %v", err)
	}
}
