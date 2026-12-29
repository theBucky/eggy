package web_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theBucky/eggy/internal/apps/appstest"
	"github.com/theBucky/eggy/internal/apps/web"
)

func TestSendKeepsTheAddressFromWhereItIsRedirected(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, r.Header.Get("Referer"))
	}))
	defer other.Close()

	origin := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusFound))
	defer origin.Close()

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, origin.URL+"?key=license", nil)
	appstest.Must(t, err)

	response, err := web.Server{Name: "The server"}.Send(request)
	appstest.Must(t, err)
	defer response.Body.Close()

	if referrer, err := io.ReadAll(response.Body); err != nil || len(referrer) > 0 {
		t.Fatalf("sent %q, %v", referrer, err)
	}
}
