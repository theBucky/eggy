package feeds

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/verify"
)

func squirrelFeed(app bundle.Bundle, address, changelog string) *Feed {
	return &Feed{
		URL: address,
		Check: func(ctx context.Context) ([]Update, error) {
			request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
			if err != nil {
				return nil, err
			}

			response, body, err := fetch(request)
			if err != nil || response.StatusCode == http.StatusNoContent {
				return nil, err
			}

			var release struct{ URL, Name string }

			if json.Unmarshal(body, &release) != nil || release.URL == "" || release.Name == "" {
				return nil, errMalformed
			}

			// Some feeds, like Figma's, answer with their latest release even when that one is installed.
			if compare(release.Name, app.Version) <= 0 {
				return nil, nil
			}

			download, err := resolve(address, release.URL)
			if err != nil {
				return nil, err
			}

			return []Update{{
				Release: Release{
					Version: release.Name,
					Build:   release.Name,
					URL:     download,
					Notes:   &Notes{Format: Link, Content: changelog},
				},
				Verify: func(ctx context.Context, _, replacement string) error {
					return verify.Signer(ctx, app.Path, replacement)
				},
			}}, nil
		},
	}
}
