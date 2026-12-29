package feeds

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"runtime"
	"strings"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/command"
)

// These apps resolve their feeds at launch or ship no updater.
var knownApps = map[string]func(context.Context, bundle.Bundle) (*Feed, error){
	"com.anysphere.sand":            sand,
	"com.figma.Desktop":             figma,
	"com.google.antigravity":        antigravity,
	"com.google.Chrome":             chrome,
	"com.mitchellh.ghostty":         ghostty,
	"com.openai.codex":              codex,
	"com.t3tools.t3code":            t3Code,
	"com.tencent.xinWeChat":         weChat,
	"com.todesktop.230313mzl4w4u92": cursor,
	"com.yubico.yubioath":           yubicoAuthenticator,
	"dev.kdrag0n.MacVirt":           orbStack,
	"pl.maketheweb.cleanshotx":      cleanShot,
}

func knownApp(ctx context.Context, app bundle.Bundle) (*Feed, error) {
	if find, ok := knownApps[app.ID]; ok {
		return find(ctx, app)
	}

	return nil, nil
}

func figma(_ context.Context, app bundle.Bundle) (*Feed, error) {
	address := fmt.Sprintf("https://desktop.figma.com/%s/RELEASE.json", forArch("mac-arm", "mac"))

	return squirrelFeed(app, address, "https://www.figma.com/release-notes/"), nil
}

func antigravity(_ context.Context, app bundle.Bundle) (*Feed, error) {
	// The bundled app-update.yml omits the architecture from the channel.
	return genericFeed(app, "https://antigravity-hub-auto-updater-974169037036.us-central1.run.app/manifest/", "latest-"+arch)
}

var ghosttyTip = regexp.MustCompile(`(?m)^auto-update-channel = tip$`)

func ghostty(ctx context.Context, app bundle.Bundle) (*Feed, error) {
	config, err := command.Command{Path: app.Executable, Args: []string{"+show-config"}}.Output(ctx)
	if err != nil {
		return nil, err
	}

	channel := "release"
	if ghosttyTip.MatchString(config) {
		channel = "tip"
	}

	return sparkleFeed(app, appcast{url: fmt.Sprintf("https://%s.files.ghostty.org/appcast.xml", channel)}), nil
}

func codex(_ context.Context, app bundle.Bundle) (*Feed, error) {
	return sparkleFeed(app, appcast{url: "https://persistent.oaistatic.com/codex-app-prod/appcast.xml"}), nil
}

func t3Code(_ context.Context, app bundle.Bundle) (*Feed, error) {
	channel := prerelease(app.Version)
	if channel != "nightly" {
		return nil, nil
	}

	releases := releasesOf("pingdotgg/t3code")

	return &Feed{
		URL: string(releases),
		Check: func(ctx context.Context) ([]Update, error) {
			// Mobile releases can push nightlies out of the GitHub release feed.
			data, err := get(ctx, releases.file("update-feed", channel+".json"))
			if err != nil {
				return nil, err
			}

			latest, err := parseTagged(data)
			if err != nil {
				return nil, err
			}

			var notes *Notes
			if latest.Body != "" {
				notes = &Notes{Format: Markdown, Content: latest.Body}
			}

			return gitHubUpdates(ctx, app, releases, latest.Tag, channel, notes)
		},
	}, nil
}

func weChat(ctx context.Context, app bundle.Bundle) (*Feed, error) {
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
}

func yubicoAuthenticator(_ context.Context, app bundle.Bundle) (*Feed, error) {
	return gitHubAssetFeed(app, releasesOf("Yubico/yubioath-flutter"), func(tag string) string {
		return fmt.Sprintf("yubico-authenticator-%s-macos.dmg", tag)
	}), nil
}

func orbStack(_ context.Context, app bundle.Bundle) (*Feed, error) {
	return sparkleFeed(app, appcast{
		// Without a rollout bucket the feed lags one release behind.
		url:     fmt.Sprintf("https://api-updates.orbstack.dev/%s/appcast.xml?bucket=0", runtime.GOARCH),
		channel: "stable",
	}), nil
}

func cleanShot(_ context.Context, app bundle.Bundle) (*Feed, error) {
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
}
