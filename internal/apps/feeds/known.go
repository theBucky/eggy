package feeds

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/command"
	"github.com/tidwall/jsonc"
)

func cursorFeed(app bundle.Bundle, product, intel, track, changelog string) *Feed {
	platform := "darwin-arm64"
	if arch != "arm64" {
		platform = intel
	}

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

var ghosttyTip = regexp.MustCompile(`(?m)^auto-update-channel = tip$`)

func knownApp(ctx context.Context, app bundle.Bundle) (*Feed, error) {
	switch app.ID {
	case "com.openai.codex":
		return sparkleFeed(app, appcast{url: "https://persistent.oaistatic.com/codex-app-prod/appcast.xml"}), nil
	case "com.tencent.xinWeChat":
		if _, ok := app.Info["SUFeedURL"]; ok {
			return nil, nil
		}

		// Store receipts can be missing. Only Tencent's Developer ID build uses the website feed.
		signature, err := command.Command{Path: "/usr/bin/codesign", Args: []string{
			"--verify",
			"--ignore-resources",
			`-R=anchor apple generic and certificate leaf[field.1.2.840.113635.100.6.1.13] and certificate leaf[subject.OU] = "5A4RE8SF68"`,
			app.Path,
		}}.Run(ctx)
		if err != nil || signature.ExitCode != 0 {
			return nil, err
		}

		return sparkleFeed(app, appcast{url: "https://dldir1.qq.com/weixin/mac/mac-release.xml"}), nil
	case "dev.kdrag0n.MacVirt":
		platform := "arm64"
		if arch != "arm64" {
			platform = "amd64"
		}

		// Without a rollout bucket the feed lags one release behind.
		return sparkleFeed(app, appcast{
			url:     fmt.Sprintf("https://api-updates.orbstack.dev/%s/appcast.xml?bucket=0", platform),
			channel: "stable",
		}), nil
	case "pl.maketheweb.cleanshotx":
		// The bundled public feed stops at version 3.
		source := appcast{url: "https://legit.maketheweb.io/api/v1/appcast"}

		return &Feed{
			URL: source.url,
			Check: func(ctx context.Context) ([]Update, error) {
				key, err := command.Command{Path: "/usr/bin/defaults", Args: []string{"read", app.ID, "activationKey"}}.Output(ctx)
				if err != nil {
					return nil, err
				}

				data, err := get(ctx, source.url+"?key="+url.QueryEscape(strings.TrimSpace(key)))
				if err != nil {
					return nil, err
				}

				return readAppcast(app, data, source)
			},
		}, nil
	case "com.mitchellh.ghostty":
		config, err := command.Command{Path: app.Executable, Args: []string{"+show-config"}}.Output(ctx)
		if err != nil {
			return nil, err
		}

		channel := "release"
		if ghosttyTip.MatchString(config) {
			channel = "tip"
		}

		return sparkleFeed(app, appcast{url: fmt.Sprintf("https://%s.files.ghostty.org/appcast.xml", channel)}), nil
	case "com.todesktop.230313mzl4w4u92":
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}

		// Cursor writes the file once a setting changes.
		settings, _ := os.ReadFile(filepath.Join(home, "Library/Application Support/Cursor/User/settings.json"))

		return cursorFeed(app, "cursor", "darwin", cursorTrack(settings), "https://cursor.com/changelog"), nil
	case "com.anysphere.sand":
		return cursorFeed(app, "sand", "darwin-x64", "stable", "https://x.ai/changelog/bot"), nil
	case "com.t3tools.t3code":
		channel := prerelease(app.Version)
		if channel != "nightly" {
			return nil, nil
		}

		releases := "https://github.com/pingdotgg/t3code/releases"

		return &Feed{
			URL: releases,
			Check: func(ctx context.Context) ([]Update, error) {
				// Mobile releases can push nightlies out of the GitHub release feed.
				data, err := get(ctx, fmt.Sprintf("%s/download/update-feed/%s.json", releases, channel))
				if err != nil {
					return nil, err
				}

				var latest struct {
					Tag  string `json:"tag_name"`
					Body string `json:"body"`
				}

				if json.Unmarshal(data, &latest) != nil || latest.Tag == "" {
					return nil, errMalformed
				}

				var notes *Notes
				if latest.Body != "" {
					notes = &Notes{Format: Markdown, Content: latest.Body}
				}

				return gitHubUpdates(ctx, app, releases, latest.Tag, channel, notes)
			},
		}, nil
	case "com.google.antigravity":
		// The bundled app-update.yml omits the architecture from the channel.
		return genericFeed(app, "https://antigravity-hub-auto-updater-974169037036.us-central1.run.app/manifest/", "latest-"+arch)
	case "com.google.Chrome":
		return googleUpdaterFeed(app), nil
	case "com.figma.Desktop":
		platform := "mac-arm"
		if arch != "arm64" {
			platform = "mac"
		}

		return squirrelFeed(app, fmt.Sprintf("https://desktop.figma.com/%s/RELEASE.json", platform), "https://www.figma.com/release-notes/"), nil
	case "com.yubico.yubioath":
		return gitHubReleasesFeed(app, "Yubico/yubioath-flutter", func(tag string) string {
			return fmt.Sprintf("yubico-authenticator-%s-macos.dmg", tag)
		}), nil
	default:
		return nil, nil
	}
}
