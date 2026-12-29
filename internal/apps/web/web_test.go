package web_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/apps/web"
)

func send(t *testing.T, address string) (*http.Response, error) {
	t.Helper()

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address+"?key=license", nil)
	appstest.Must(t, err)

	return web.Server{Name: "The server"}.Send(request)
}

func TestSendKeepsTheAddressToItself(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, r.Header.Get("Referer"))
	}))
	defer other.Close()

	origin := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusFound))
	defer origin.Close()

	gone := httptest.NewServer(nil)
	gone.Close()

	response, err := send(t, origin.URL)
	appstest.Must(t, err)
	defer response.Body.Close()

	if referrer, err := io.ReadAll(response.Body); err != nil || len(referrer) > 0 {
		t.Errorf("the redirect passed on %q, %v", referrer, err)
	}

	if _, err := send(t, gone.URL); err == nil || strings.Contains(err.Error(), "license") {
		t.Errorf("a server that is gone gives %v", err)
	}
}
