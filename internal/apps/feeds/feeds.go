// Package feeds asks the update feed that an application names for newer releases.
package feeds

import (
	"context"
	"errors"
	"hash"
	"net/mail"
	"net/url"
	"runtime"
	"strings"
	"time"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/verify"
)

type NotesFormat string

const (
	HTML      NotesFormat = "html"
	Markdown  NotesFormat = "markdown"
	PlainText NotesFormat = "plain-text"
	Link      NotesFormat = "link"
)

type Notes struct {
	Format NotesFormat `json:"format"`
	// Content is the URL of the notes when Format is Link, and their text otherwise.
	Content string `json:"content"`
}

type Release struct {
	Version string    `json:"version"`
	Build   string    `json:"build"`
	Date    time.Time `json:"date,omitzero"`
	URL     string    `json:"url"`
	Size    int64     `json:"size,omitzero"`
	Notes   *Notes    `json:"notes,omitzero"`
}

// Update is one way to reach a release.
type Update struct {
	Release Release
	Verify  Verification
}

// Verification checks a downloaded archive, and the bundle unpacked from it, before the swap.
type Verification func(ctx context.Context, archive, replacement string) error

func signedLike(app bundle.Bundle) Verification {
	return func(ctx context.Context, _, replacement string) error {
		return verify.Signer(ctx, app.Path, replacement)
	}
}

func signedAndIntact(app bundle.Bundle, digest func() hash.Hash, checksum []byte) Verification {
	return func(ctx context.Context, archive, replacement string) error {
		if err := verify.Checksum(archive, digest(), checksum); err != nil {
			return err
		}

		return verify.Signer(ctx, app.Path, replacement)
	}
}

type Feed struct {
	URL string
	// Check returns the updates to the newest release, the best first, and none when the app is
	// up to date.
	Check func(ctx context.Context) ([]Update, error)
}

var errMalformed = errors.New("The update feed is malformed.")

// arch is spelled as in Node, whose names the feeds use.
var arch = strings.Replace(runtime.GOARCH, "amd64", "x64", 1)

// Of returns nil when the app names no feed that eggy understands.
func Of(ctx context.Context, app bundle.Bundle) (*Feed, error) {
	frameworks := []func(context.Context, bundle.Bundle) (*Feed, error){knownApp, sparkle, electronUpdater}

	for _, framework := range frameworks {
		if feed, err := framework(ctx, app); feed != nil || err != nil {
			return feed, err
		}
	}

	return nil, nil
}

// Go reads these names of RFC 822 as UTC.
var zones = map[string]string{
	"Z":   "+0000",
	"EST": "-0500", "EDT": "-0400",
	"CST": "-0600", "CDT": "-0500",
	"MST": "-0700", "MDT": "-0600",
	"PST": "-0800", "PDT": "-0700",
}

func parseDate(text string) time.Time {
	text = strings.TrimSpace(text)

	last := strings.LastIndex(text, " ") + 1
	if offset, ok := zones[text[last:]]; ok {
		text = text[:last] + offset
	}

	if date, err := mail.ParseDate(text); err == nil {
		return date
	}

	for _, layout := range []string{
		time.RFC3339,
		"2 Jan 2006",
		time.DateTime,
		time.DateTime + " -0700",
		time.DateOnly,
	} {
		if date, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return date
		}
	}

	return time.Time{}
}

func resolve(base, reference string) (string, error) {
	from, err := url.Parse(base)
	if err != nil {
		return "", err
	}

	resolved, err := from.Parse(strings.TrimSpace(reference))
	if err != nil {
		return "", err
	}

	return resolved.String(), nil
}
