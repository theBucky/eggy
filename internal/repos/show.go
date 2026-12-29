package repos

import (
	"context"
	"errors"
	"strings"
)

func (s *Service) Show(ctx context.Context, path, hash string) (Patch, error) {
	// The diff viewer requires a two-way patch with a/ and b/ prefixes.
	shown := git(ctx, path,
		"show",
		"--no-show-signature",
		"--no-color",
		"--no-ext-diff",
		"--src-prefix=a/",
		"--dst-prefix=b/",
		"--diff-merges=first-parent",
		"--ignore-all-space",
		"--ignore-blank-lines",
		"--format=%b%x00",
		hash,
	)
	if !shown.ok {
		return Patch{}, errors.New(shown.message)
	}

	body, diff, _ := strings.Cut(shown.stdout, "\x00")

	return Patch{Body: strings.TrimSpace(body), Diff: diff}, nil
}
