package install

import (
	"cmp"
	"context"
	"io"
	"net/http"
	"os"

	"github.com/theBucky/eggy/internal/apps/feeds"
	"github.com/theBucky/eggy/internal/apps/web"
)

var server = web.Server{Name: "The download"}

func download(ctx context.Context, release feeds.Release, path string, report func(percent *int)) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, release.URL, nil)
	if err != nil {
		return err
	}

	response, err := server.Send(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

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
