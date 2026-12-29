package feeds

import (
	"fmt"
	"testing"

	"github.com/theBucky/eggy/internal/apps/bundle"
)

func TestReadGoogleOffersOnlySecureDownloadsWithAChecksum(t *testing.T) {
	const malformed = "The update feed is malformed."

	offer := func(checksum, address string) string {
		return fmt.Sprintf(`{"status": "ok", "updatecheck": {"status": "ok", "nextversion": "2.0", "pipelines": [{"operations": [
			{"type": "download", "size": 9, "out": {"sha256": %q}, "urls": [{"url": "http://example.com/a.crx3"}, {"url": %q}]}
		]}]}}`, checksum, address)
	}

	for _, test := range []struct{ app, expected string }{
		{offer("ab", "https://example.com/a.crx3"), "https://example.com/a.crx3"},
		{offer("ab", "http://example.org/a.crx3"), "The update offers no secure download."},
		{offer("", "https://example.com/a.crx3"), malformed},
		{`{"status": "ok", "updatecheck": {"status": "noupdate"}}`, ""},
		{`{"status": "ok", "updatecheck": {"status": "error-internal"}}`, "The update server answered error-internal."},
		{`{"status": "error-unknownApplication"}`, "The update server answered error-unknownApplication."},
		{`{"status": "ok"}`, malformed},
	} {
		reply := `)]}'{"response": {"apps": [` + test.app + `]}}`

		if got := answerOf(readGoogle(bundle.Bundle{}, []byte(reply))); got != test.expected {
			t.Errorf("%s gives %q, want %q", test.app, got, test.expected)
		}
	}
}
