package feeds

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/verify"
)

type gitHubRelease struct {
	tag   string
	date  time.Time
	notes *Notes
}

var tagLink = regexp.MustCompile(`/tag/([^/]+)$`)

func fetchGitHubReleases(ctx context.Context, releases string) ([]gitHubRelease, error) {
	data, err := get(ctx, releases+".atom")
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

func gitHubReleasesFeed(app bundle.Bundle, repo string, asset func(tag string) string) *Feed {
	releases := fmt.Sprintf("https://github.com/%s/releases", repo)

	return &Feed{
		URL: releases,
		Check: func(ctx context.Context) ([]Update, error) {
			newer, err := fetchGitHubReleases(ctx, releases)
			if err != nil {
				return nil, err
			}

			newer = slices.DeleteFunc(newer, func(release gitHubRelease) bool {
				return prerelease(release.tag) != "" || compare(release.tag, app.Version) <= 0
			})
			slices.SortStableFunc(newer, func(a, b gitHubRelease) int { return compare(b.tag, a.tag) })

			for _, release := range newer {
				address := fmt.Sprintf("%s/download/%s/%s", releases, release.tag, asset(release.tag))

				request, err := http.NewRequestWithContext(ctx, http.MethodHead, address, nil)
				if err != nil {
					return nil, err
				}

				response, _, err := fetch(request)

				// A release can ship without a build for macOS.
				if errors.Is(err, statusError(http.StatusNotFound)) {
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
					Verify: func(ctx context.Context, _, replacement string) error {
						return verify.Signer(ctx, app.Path, replacement)
					},
				}}, nil
			}

			return nil, nil
		},
	}
}
