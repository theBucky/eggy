package feeds

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/egoist/mygo/netproxy"
)

var client = &http.Client{Transport: netproxy.Transport(), Timeout: 30 * time.Second}

type statusError int

func (status statusError) Error() string {
	return fmt.Sprintf("The update feed answered with HTTP %d.", int(status))
}

func fetch(request *http.Request) (*http.Response, []byte, error) {
	request.Header.Set("Accept", cmp.Or(request.Header.Get("Accept"), "*/*"))

	response, err := client.Do(request)
	// The wrapper prints the URL, which can hold a license key.
	if wrapped, ok := errors.AsType[*url.Error](err); ok {
		return nil, nil, wrapped.Err
	}

	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode > 299 {
		return nil, nil, statusError(response.StatusCode)
	}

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
