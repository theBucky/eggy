package install

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"

	"github.com/egoist/mygo/netproxy"
	"github.com/theBucky/eggy/internal/apps/feeds"
)

var client = &http.Client{Transport: netproxy.Transport()}

func download(ctx context.Context, release feeds.Release, path string, report func(percent *int)) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, release.URL, nil)
	if err != nil {
		return err
	}

	response, err := client.Do(request)
	// The wrapper prints the URL, which can hold a license key.
	if wrapped, ok := errors.AsType[*url.Error](err); ok {
		return wrapped.Err
	}

	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("The download answered with HTTP %d.", response.StatusCode)
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}

	body := io.Reader(response.Body)

	if total := cmp.Or(max(response.ContentLength, 0), release.Size); total > 0 {
		report(new(0))
		body = io.TeeReader(body, &meter{total: total, report: report})
	} else {
		report(nil)
	}

	_, err = io.Copy(file, body)

	return cmp.Or(err, file.Close())
}

type meter struct {
	total    int64
	received int64
	percent  int
	report   func(percent *int)
}

func (m *meter) Write(chunk []byte) (int, error) {
	m.received += int64(len(chunk))

	if percent := int(min(m.received*100/m.total, 100)); percent > m.percent {
		m.percent = percent
		m.report(new(percent))
	}

	return len(chunk), nil
}
