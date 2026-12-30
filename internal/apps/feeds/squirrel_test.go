package feeds

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theBucky/eggy/internal/apps/bundle"
)

func TestSquirrelFeedOffersOnlyNewerReleases(t *testing.T) {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	const notes = "https://example.com/notes"
	newer := Release{Version: "2.0.1", Build: "2.0.1", URL: server.URL + "/new.zip", Notes: &Notes{Format: Link, Content: notes}}
	for _, test := range []struct {
		name    string
		status  int
		body    string
		want    *Release
		failure string
	}{
		{"empty", 204, "", nil, ""},
		{"older", 200, `{"name": "1.9.0", "url": "/old.zip"}`, nil, ""},
		{"same", 200, `{"name": "2.0.0", "url": "/same.zip"}`, nil, ""},
		{"newer", 200, `{"name": "2.0.1", "url": "/new.zip"}`, &newer, ""},
		{"missing", 200, `{"name": "2.0.1"}`, nil, "The update feed is malformed."},
		{"failed", 500, "", nil, "The update feed answered with HTTP 500."},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := "/" + test.name
			mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(test.status)
				fmt.Fprint(w, test.body)
			})
			feed := squirrelFeed(bundle.Bundle{Version: "2.0.0"}, server.URL+path, notes)
			updates, err := feed.Check(t.Context())
			expectRelease(t, updates, err, test.want, test.failure)
		})
	}
}
