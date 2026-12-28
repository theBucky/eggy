// Package feeds asks the update feed that an application names for newer releases.
package feeds

import (
	"context"
	"errors"
	"time"

	"github.com/theBucky/eggy/internal/apps/bundle"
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
	// Verify checks the downloaded archive, and the bundle unpacked from it, before the swap.
	Verify func(ctx context.Context, archive, replacement string) error
}

type Feed struct {
	URL string
	// Check returns the updates to the newest release, the best first, and none when the app is
	// up to date.
	Check func(ctx context.Context) ([]Update, error)
}

// Of returns nil when the app names no feed that eggy understands.
func Of(ctx context.Context, app bundle.Bundle) (*Feed, error) {
	return nil, errors.New("not ported yet")
}
