package feeds

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/web"
)

type gitHubReleases string

func releasesOf(repo string) gitHubReleases {
	return gitHubReleases(fmt.Sprintf("https://github.com/%s/releases", repo))
}

func (r gitHubReleases) file(tag, name string) string {
	return fmt.Sprintf("%s/download/%s/%s", r, tag, name)
}

type gitHubRelease struct {
	tag   string
	date  time.Time
	notes *Notes
}

var tagLink = regexp.MustCompile(`/tag/([^/]+)$`)

func (r gitHubReleases) recent(ctx context.Context) ([]gitHubRelease, error) {
	data, err := get(ctx, string(r)+".atom")
	if err != nil {
		return nil, err
	}

	var feed struct {
		Entries []struct {
			Link struct {
				Target string `xml:"href,attr"`
			} `xml:"link"`
			Updated string `xml:"updated"`
			Content string `xml:"content"`
		} `xml:"entry"`
	}

	if err := parseXML(data, &feed); err != nil {
		return nil, err
	}

	var found []gitHubRelease

	for _, entry := range feed.Entries {
		match := tagLink.FindStringSubmatch(entry.Link.Target)
		if match == nil {
			continue
		}

		release := gitHubRelease{tag: match[1], date: parseDate(entry.Updated)}

		// GitHub fills in an empty description with this placeholder.
		if content := strings.TrimSpace(entry.Content); content != "" && content != "No content." {
			release.notes = &Notes{Format: HTML, Content: content}
		}

		found = append(found, release)
	}

	return found, nil
}

func (r gitHubReleases) latestTag(ctx context.Context) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, string(r)+"/latest", nil)
	if err != nil {
		return "", err
	}

	request.Header.Set("Accept", "application/json")

	_, body, err := fetch(request)
	if err != nil {
		return "", err
	}

	latest, err := parseTagged(body)

	return latest.Tag, err
}

type taggedRelease struct {
	Tag  string `json:"tag_name"`
	Body string `json:"body"`
}

func parseTagged(data []byte) (taggedRelease, error) {
	var release taggedRelease

	if json.Unmarshal(data, &release) != nil || release.Tag == "" {
		return taggedRelease{}, errMalformed
	}

	return release, nil
}

func gitHubAssetFeed(app bundle.Bundle, repo string, asset func(tag string) string) *Feed {
	releases := releasesOf(repo)

	return &Feed{
		URL: string(releases),
		Check: func(ctx context.Context) ([]Update, error) {
			newer, err := releases.recent(ctx)
			if err != nil {
				return nil, err
			}

			newer = slices.DeleteFunc(newer, func(release gitHubRelease) bool {
				return prerelease(release.tag) != "" || compare(release.tag, app.Version) <= 0
			})
			slices.SortStableFunc(newer, func(a, b gitHubRelease) int { return compare(b.tag, a.tag) })

			for _, release := range newer {
				address := releases.file(release.tag, asset(release.tag))

				request, err := http.NewRequestWithContext(ctx, http.MethodHead, address, nil)
				if err != nil {
					return nil, err
				}

				response, _, err := fetch(request)

				// A release can ship without a build for macOS.
				if status, ok := errors.AsType[web.StatusError](err); ok && status.Code == http.StatusNotFound {
					continue
				}

				if err != nil {
					return nil, err
				}

				return []Update{{
					Release: Release{
						Version: release.tag,
						Build:   release.tag,
						Date:    release.date,
						URL:     address,
						Size:    max(response.ContentLength, 0),
						Notes:   release.notes,
					},
					Verify: signedLike(app),
				}}, nil
			}

			return nil, nil
		},
	}
}
