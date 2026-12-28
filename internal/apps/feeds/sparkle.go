package feeds

import (
	"context"
	"os"
	"path/filepath"
	"syscall"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/verify"
)

func readAppcast(app bundle.Bundle, data []byte, source appcast) ([]Update, error) {
	system, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		return nil, err
	}

	offers, err := findOffers(data, source, app.Build, mac{system: system, arch: arch})
	if err != nil {
		return nil, err
	}

	updates := make([]Update, len(offers))

	for index, offer := range offers {
		updates[index] = Update{
			Release: offer.release,
			Verify: func(ctx context.Context, archive, replacement string) error {
				if key, ok := app.Info["SUPublicEDKey"]; ok {
					return verify.EdSignature(archive, offer.signature, key)
				}

				return verify.Signer(ctx, app.Path, replacement)
			},
		}
	}

	return updates, nil
}

func sparkleFeed(app bundle.Bundle, source appcast) *Feed {
	return &Feed{
		URL: source.url,
		Check: func(ctx context.Context) ([]Update, error) {
			data, err := get(ctx, source.url)
			if err != nil {
				return nil, err
			}

			return readAppcast(app, data, source)
		},
	}
}

func sparkle(_ context.Context, app bundle.Bundle) (*Feed, error) {
	address, ok := app.Info["SUFeedURL"]
	if !ok {
		return nil, nil
	}

	if _, err := os.Stat(filepath.Join(app.Path, "Contents/Frameworks/Sparkle.framework")); err != nil {
		return nil, nil
	}

	return sparkleFeed(app, appcast{url: address}), nil
}
