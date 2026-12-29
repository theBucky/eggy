package web

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/egoist/mygo/netproxy"
)

type Server struct {
	Name    string
	Timeout time.Duration
}

type StatusError struct {
	Server string
	Code   int
}

func (e StatusError) Error() string {
	return fmt.Sprintf("%s answered with HTTP %d.", e.Server, e.Code)
}

var transport = netproxy.Transport()

// A referrer is the whole URL, which can hold a license key.
func redirect(request *http.Request, via []*http.Request) error {
	request.Header.Del("Referer")

	if len(via) == 10 {
		return errors.New("The server redirects too often.")
	}

	return nil
}

func (s Server) Send(request *http.Request) (*http.Response, error) {
	client := http.Client{Transport: transport, Timeout: s.Timeout, CheckRedirect: redirect}

	response, err := client.Do(request)
	// The wrapper prints the URL, which can hold a license key.
	if wrapped, ok := errors.AsType[*url.Error](err); ok {
		return nil, wrapped.Err
	}

	if response.StatusCode < 200 || response.StatusCode > 299 {
		response.Body.Close()

		return nil, StatusError{Server: s.Name, Code: response.StatusCode}
	}

	return response, nil
}
