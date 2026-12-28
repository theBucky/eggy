package feeds

import (
	"cmp"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/verify"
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

// prerelease returns the first identifier after the dash, such as "beta" in 2.0.0-beta.1.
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
		Verify: func(ctx context.Context, archive, replacement string) error {
			if err := verify.Checksum(archive, sha512.New(), checksum); err != nil {
				return err
			}

			return verify.Signer(ctx, app.Path, replacement)
		},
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

func findTag(ctx context.Context, releases string, entries []gitHubRelease, installed string) (string, error) {
	channel := prerelease(installed)

	if channel == "" {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, releases+"/latest", nil)
		if err != nil {
			return "", err
		}

		request.Header.Set("Accept", "application/json")

		_, body, err := fetch(request)
		if err != nil {
			return "", err
		}

		var latest struct {
			Tag string `json:"tag_name"`
		}

		if json.Unmarshal(body, &latest) != nil || latest.Tag == "" {
			return "", errMalformed
		}

		return latest.Tag, nil
	}

	for _, entry := range entries {
		if _, err := parseVersion(entry.tag); err == nil && follows(channel, prerelease(entry.tag)) {
			return entry.tag, nil
		}
	}

	return "", errors.New("The repository has no release for this channel.")
}

func gitHubUpdates(ctx context.Context, app bundle.Bundle, releases, tag, channel string, notes *Notes) ([]Update, error) {
	base := fmt.Sprintf("%s/download/%s/", releases, tag)

	info, err := fetchInfo(ctx, base+cmp.Or(prerelease(tag), channel)+"-mac.yml")
	if err != nil {
		return nil, err
	}

	// electron-builder uploads files to GitHub with dashes in place of spaces.
	for index := range info.Files {
		info.Files[index].URL = strings.ReplaceAll(info.Files[index].URL, " ", "-")
	}

	return updatesTo(info, app, base, notes)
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
		releases := fmt.Sprintf("https://github.com/%s/%s/releases", config.Owner, config.Repo)

		return &Feed{
			URL: releases,
			Check: func(ctx context.Context) ([]Update, error) {
				entries, err := fetchGitHubReleases(ctx, releases)
				if err != nil {
					return nil, err
				}

				tag, err := findTag(ctx, releases, entries, app.Version)
				if err != nil {
					return nil, err
				}

				var notes *Notes

				if index := slices.IndexFunc(entries, func(entry gitHubRelease) bool { return entry.tag == tag }); index != -1 {
					notes = entries[index].notes
				}

				return gitHubUpdates(ctx, app, releases, tag, config.Channel, notes)
			},
		}, nil
	default:
		return nil, nil
	}
}
