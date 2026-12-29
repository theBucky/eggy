package feeds

import (
	"context"
	"errors"
	"hash"
	"net/mail"
	"net/url"
	"runtime"
	"strings"
	"syscall"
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
	Format  NotesFormat `json:"format"`
	Content string      `json:"content"`
}

type Release struct {
	Version string    `json:"version"`
	Build   string    `json:"build"`
	Date    time.Time `json:"date,omitzero"`
	URL     string    `json:"url"`
	Size    int64     `json:"size,omitzero"`
	Notes   *Notes    `json:"notes,omitzero"`
}

type Update struct {
	Release Release
	Verify  Verification
}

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
	URL   string
	Check func(ctx context.Context) ([]Update, error)
}

var errMalformed = errors.New("The update feed is malformed.")

// Feeds use Node architecture names.
var arch = strings.Replace(runtime.GOARCH, "amd64", "x64", 1)

func forArch(arm, intel string) string {
	if arch == "arm64" {
		return arm
	}

	return intel
}

type mac struct {
	system string
	arch   string
}

func currentMac() (mac, error) {
	system, err := syscall.Sysctl("kern.osproductversion")

	return mac{system: system, arch: arch}, err
}

func Of(ctx context.Context, app bundle.Bundle) (*Feed, error) {
	frameworks := []func(context.Context, bundle.Bundle) (*Feed, error){knownApp, sparkle, electronUpdater}

	for _, framework := range frameworks {
		if feed, err := framework(ctx, app); feed != nil || err != nil {
			return feed, err
		}
	}

	return nil, nil
}

// Go assigns a zero offset to abbreviations unknown to time.Local.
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
