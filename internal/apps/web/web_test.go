package web_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/theBucky/eggy/internal/apps/web"
	"github.com/theBucky/eggy/internal/testutil"
)

func send(t *testing.T, address string) (*http.Response, error) {
	t.Helper()

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address+"?key=license", nil)
	testutil.Must(t, err)

	return web.Server{Name: "The server"}.Send(request)
}

func TestRedirectDoesNotForwardTheLicense(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		if referrer := r.Referer(); referrer != "" {
			t.Errorf("redirect exposed %q", referrer)
		}
	}))
	defer other.Close()

	origin := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusFound))
	defer origin.Close()

	response, err := send(t, origin.URL)
	testutil.Must(t, err)
	defer response.Body.Close()

	if got := response.Request.URL.String(); got != other.URL {
		t.Fatalf("redirect landed at %q, want %q", got, other.URL)
	}
}

func TestFailuresNeverIncludeTheLicense(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	response, err := send(t, server.URL)
	server.Close()
	if response != nil || !errors.Is(err, web.StatusError{Server: "The server", Code: http.StatusNotFound}) {
		t.Fatalf("missing update: got %v, %v; want HTTP 404", response, err)
	}
	response, err = send(t, server.URL)
	if _, wrapped := errors.AsType[*url.Error](err); response != nil || err == nil || wrapped || strings.Contains(err.Error(), "license") {
		t.Fatalf("disconnected server: got %v, %v; want a failure with no request URL", response, err)
	}
}
