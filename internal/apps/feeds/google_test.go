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

	const secure = "https://example.com/a.crx3"
	for _, test := range []struct {
		name, app string
		want      *Release
		failure   string
	}{
		{"secure mirror", offer("ab", secure), &Release{URL: secure, Version: "2.0", Build: "2.0", Size: 9}, ""},
		{"insecure mirrors", offer("ab", "http://example.org/a.crx3"), nil, "The update offers no secure download."},
		{"missing digest", offer("", secure), nil, malformed},
		{"invalid digest", offer("zz", secure), nil, malformed},
		{"current", `{"status": "ok", "updatecheck": {"status": "noupdate"}}`, nil, ""},
		{"check failed", `{"status": "ok", "updatecheck": {"status": "error-internal"}}`, nil, "The update server answered error-internal."},
		{"unknown app", `{"status": "error-unknownApplication"}`, nil, "The update server answered error-unknownApplication."},
		{"missing check", `{"status": "ok"}`, nil, malformed},
	} {
		t.Run(test.name, func(t *testing.T) {
			reply := `)]}'{"response": {"apps": [` + test.app + `]}}`
			updates, err := readGoogle(bundle.Bundle{}, []byte(reply))
			expectRelease(t, updates, err, test.want, test.failure)
		})
	}
}
