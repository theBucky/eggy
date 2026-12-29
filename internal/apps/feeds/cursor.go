package feeds

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/tidwall/jsonc"
)

func cursor(_ context.Context, app bundle.Bundle) (*Feed, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	// Cursor writes the file once a setting changes.
	settings, _ := os.ReadFile(filepath.Join(home, "Library/Application Support/Cursor/User/settings.json"))

	return cursorFeed(app, forArch("darwin-arm64", "darwin"), "cursor", cursorTrack(settings), "https://cursor.com/changelog"), nil
}

func sand(_ context.Context, app bundle.Bundle) (*Feed, error) {
	return cursorFeed(app, forArch("darwin-arm64", "darwin-x64"), "sand", "stable", "https://x.ai/changelog/bot"), nil
}

func cursorFeed(app bundle.Bundle, platform, product, track, changelog string) *Feed {
	// The endpoint requires a machine ID but does not use it to select the update.
	address := fmt.Sprintf("https://api2.cursor.sh/updates/api/update/%s/%s/%s/%s/%s",
		platform, product, app.Version, strings.Repeat("0", 64), track)

	return squirrelFeed(app, address, changelog)
}

func cursorTrack(settings []byte) string {
	var values map[string]any

	if json.Unmarshal(jsonc.ToJSON(settings), &values) != nil {
		return "stable"
	}

	for _, key := range []string{"update.releaseTrackOverride", "update.releaseTrack"} {
		track, _ := values[key].(string)

		if slices.Contains([]string{"stable", "prerelease", "dev", "dogfood", "candidate"}, track) {
			return track
		}
	}

	return "stable"
}
