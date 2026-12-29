package feeds

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theBucky/eggy/internal/apps/bundle"
)

func TestSquirrelFeedOffersOnlyNewerReleases(t *testing.T) {
	for _, test := range []struct {
		status         int
		body, expected string
	}{
		{http.StatusNoContent, "", ""},
		{http.StatusOK, `{"name": "1.9.0", "url": "/old.zip"}`, ""},
		{http.StatusOK, `{"name": "2.0.0", "url": "/same.zip"}`, ""},
		{http.StatusOK, `{"name": "2.0.1", "url": "/new.zip"}`, "/new.zip"},
		{http.StatusOK, `{"name": "2.0.1"}`, "The update feed is malformed."},
		{http.StatusInternalServerError, "", "The update feed answered with HTTP 500."},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(test.status)
			fmt.Fprint(w, test.body)
		}))

		got := answerOf(squirrelFeed(bundle.Bundle{Version: "2.0.0"}, server.URL+"/feed", "").Check(t.Context()))
		server.Close()

		if strings.TrimPrefix(got, server.URL) != test.expected {
			t.Errorf("HTTP %d with %s gives %q, want %q", test.status, test.body, got, test.expected)
		}
	}
}
