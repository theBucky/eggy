// Package packages lists and upgrades what Homebrew installed.
package packages

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
)

type Kind string

const (
	Formula Kind = "formula"
	Cask    Kind = "cask"
)

type State string

const (
	Pinned   State = "pinned"
	Outdated State = "outdated"
	Current  State = "current"
)

type Package struct {
	Kind        Kind   `json:"kind"`
	Name        string `json:"name"`
	FullName    string `json:"fullName"`
	Description string `json:"description,omitzero"`
	Homepage    string `json:"homepage,omitzero"`
	Tap         string `json:"tap,omitzero"`
	Version     string `json:"version"`
	Latest      string `json:"latest"`
	Requested   bool   `json:"requested"`
	State       State  `json:"state"`
}

type Inventory struct {
	Packages []Package `json:"packages"`
}

type Service struct{}

// List returns nil when Homebrew is not installed.
func (s *Service) List(ctx context.Context) (*Inventory, error) {
	info, err := brew{args: []string{"info", "--json=v2", "--installed"}}.run(ctx)
	if errors.Is(err, errMissing) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	packages, err := parseInventory(info)
	if err != nil {
		return nil, err
	}

	return &Inventory{Packages: packages}, nil
}

// Check updates Homebrew's own records before it lists the packages.
func (s *Service) Check(ctx context.Context) (*Inventory, error) {
	_, err := brew{args: []string{"update"}}.run(context.WithoutCancel(ctx))
	if err != nil && !errors.Is(err, errMissing) {
		return nil, err
	}

	return s.List(ctx)
}

// sudo has no terminal to prompt in, so casks that run an installer ask for the password in a dialog.
const askpass = `#!/bin/sh
exec /usr/bin/osascript -e 'text returned of (display dialog "eggy needs an administrator password to upgrade a package." default answer "" with title "eggy" with hidden answer with icon caution)'
`

func (s *Service) Upgrade(ctx context.Context, kind Kind, fullName string, output *mygo.Channel[string]) error {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return err
	}

	askpassPath := filepath.Join(dir, "askpass")
	if err := os.WriteFile(askpassPath, []byte(askpass), 0o700); err != nil {
		return err
	}

	_, err = brew{
		args: []string{"upgrade", "--" + string(kind), fullName},
		env:  []string{"SUDO_ASKPASS=" + askpassPath},
		// The upgrade goes on when the page that reads the channel is gone.
		report: func(text string) { _ = output.Send(strings.ToValidUTF8(text, "\uFFFD")) },
	}.run(context.WithoutCancel(ctx))

	return err
}
