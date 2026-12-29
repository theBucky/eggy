package feeds

import (
	"cmp"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/theBucky/eggy/internal/apps/bundle"
	"go.yaml.in/yaml/v4"
)

type archiveFile struct {
	URL    string `yaml:"url"`
	SHA512 string `yaml:"sha512"`
	Size   int64  `yaml:"size"`
}

type updateInfo struct {
	Version     string        `yaml:"version"`
	Files       []archiveFile `yaml:"files"`
	ReleaseDate string        `yaml:"releaseDate"`
}

func parseUpdateInfo(data []byte) (updateInfo, error) {
	var info updateInfo

	if yaml.Unmarshal(data, &info) != nil || info.Version == "" || info.Files == nil {
		return updateInfo{}, errMalformed
	}

	return info, nil
}

func fetchInfo(ctx context.Context, address string) (updateInfo, error) {
	data, err := get(ctx, address)
	if err != nil {
		return updateInfo{}, err
	}

	return parseUpdateInfo(data)
}

func pickArchive(files []archiveFile, arch string) (archiveFile, error) {
	isArm := func(file archiveFile) bool { return strings.Contains(file.URL, "arm64") }
	native := arch == "arm64" && slices.ContainsFunc(files, isArm)

	var zips []archiveFile

	for _, file := range files {
		if isArm(file) == native && strings.HasSuffix(file.URL, ".zip") {
			zips = append(zips, file)
		}
	}

	if len(zips) == 0 {
		return archiveFile{}, errors.New("The update offers no zip archive for this Mac.")
	}

	named := slices.IndexFunc(zips, func(file archiveFile) bool { return strings.Contains(file.URL, arch) })

	return zips[max(named, 0)], nil
}

func parseVersion(text string) (*semver.Version, error) {
	version, err := semver.StrictNewVersion(strings.TrimPrefix(text, "v"))
	if err != nil {
		return nil, fmt.Errorf("Invalid Version: %s", text)
	}

	return version, nil
}

func prerelease(text string) string {
	version, err := parseVersion(text)
	if err != nil {
		return ""
	}

	identifier, _, _ := strings.Cut(version.Prerelease(), ".")

	return identifier
}

func updatesTo(info updateInfo, app bundle.Bundle, base string, notes *Notes) ([]Update, error) {
	offered, err := parseVersion(info.Version)
	if err != nil {
		return nil, err
	}

	installed, err := parseVersion(app.Version)
	if err != nil {
		return nil, err
	}

	if !offered.GreaterThan(installed) {
		return nil, nil
	}

	file, err := pickArchive(info.Files, arch)
	if err != nil {
		return nil, err
	}

	checksum, err := base64.StdEncoding.DecodeString(file.SHA512)
	if err != nil || len(checksum) == 0 {
		return nil, errMalformed
	}

	address, err := resolve(base, file.URL)
	if err != nil {
		return nil, err
	}

	return []Update{{
		Release: Release{
			Version: info.Version,
			Build:   info.Version,
			Date:    parseDate(info.ReleaseDate),
			URL:     address,
			Size:    file.Size,
			Notes:   notes,
		},
		Verify: signedAndIntact(app, sha512.New, checksum),
	}}, nil
}

func genericFeed(app bundle.Bundle, base, channel string) (*Feed, error) {
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}

	address, err := resolve(base, channel+"-mac.yml")
	if err != nil {
		return nil, err
	}

	return &Feed{
		URL: address,
		Check: func(ctx context.Context) ([]Update, error) {
			info, err := fetchInfo(ctx, address)
			if err != nil {
				return nil, err
			}

			return updatesTo(info, app, base, nil)
		},
	}, nil
}

func follows(installed, candidate string) bool {
	if installed == "alpha" || installed == "beta" {
		return candidate == "" || candidate == "beta" || candidate == installed
	}

	return candidate == installed
}

func (r gitHubReleases) findTag(ctx context.Context, recent []gitHubRelease, installed string) (string, error) {
	channel := prerelease(installed)

	if channel == "" {
		return r.latestTag(ctx)
	}

	var (
		newest *semver.Version
		tag    string
	)

	// GitHub lists releases by date, so a fix for an older version can come first.
	for _, release := range recent {
		version, err := parseVersion(release.tag)
		if err == nil && follows(channel, prerelease(release.tag)) && (newest == nil || version.GreaterThan(newest)) {
			newest, tag = version, release.tag
		}
	}

	if newest == nil {
		return "", errors.New("The repository has no release for this channel.")
	}

	return tag, nil
}

func gitHubUpdates(ctx context.Context, app bundle.Bundle, releases gitHubReleases, tag, channel string, notes *Notes) ([]Update, error) {
	address := releases.file(tag, cmp.Or(prerelease(tag), channel)+"-mac.yml")

	info, err := fetchInfo(ctx, address)
	// Projects that don't build channel files ship every release with the default one.
	if prerelease(app.Version) != "" && isMissing(err) {
		info, err = fetchInfo(ctx, releases.file(tag, "latest-mac.yml"))
	}

	if err != nil {
		return nil, err
	}

	// electron-builder uploads files to GitHub with dashes in place of spaces.
	for index := range info.Files {
		info.Files[index].URL = strings.ReplaceAll(info.Files[index].URL, " ", "-")
	}

	return updatesTo(info, app, address, notes)
}

func gitHubFeed(app bundle.Bundle, releases gitHubReleases, channel string) *Feed {
	return &Feed{
		URL: string(releases),
		Check: func(ctx context.Context) ([]Update, error) {
			recent, err := releases.recent(ctx)
			if err != nil {
				return nil, err
			}

			tag, err := releases.findTag(ctx, recent, app.Version)
			if err != nil {
				return nil, err
			}

			var notes *Notes

			if index := slices.IndexFunc(recent, func(release gitHubRelease) bool { return release.tag == tag }); index != -1 {
				notes = recent[index].notes
			}

			return gitHubUpdates(ctx, app, releases, tag, channel, notes)
		},
	}
}

func electronUpdater(_ context.Context, app bundle.Bundle) (*Feed, error) {
	data, err := os.ReadFile(filepath.Join(app.Path, "Contents/Resources/app-update.yml"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	config := struct {
		Provider string `yaml:"provider"`
		URL      string `yaml:"url"`
		Owner    string `yaml:"owner"`
		Repo     string `yaml:"repo"`
		Channel  string `yaml:"channel"`
	}{Channel: "latest"}

	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	switch {
	case config.Provider == "generic" && config.URL != "":
		return genericFeed(app, config.URL, config.Channel)
	case config.Provider == "github" && config.Owner != "" && config.Repo != "":
		return gitHubFeed(app, releasesOf(config.Owner+"/"+config.Repo), config.Channel), nil
	default:
		return nil, nil
	}
}
