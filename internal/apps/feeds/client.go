package feeds

import (
	"cmp"
	"context"
	"io"
	"net/http"
	"time"

	"github.com/theBucky/eggy/internal/apps/web"
)

var server = web.Server{Name: "The update feed", Timeout: 30 * time.Second}

func fetch(request *http.Request) (*http.Response, []byte, error) {
	request.Header.Set("Accept", cmp.Or(request.Header.Get("Accept"), "*/*"))

	response, err := server.Send(request)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)

	return response, body, err
}

func get(ctx context.Context, address string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}

	_, body, err := fetch(request)

	return body, err
}
