// Package packages lists and upgrades what Homebrew installed.
package packages

import (
	"context"
	"errors"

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

var errUnported = errors.New("not ported yet")

// List returns nil when Homebrew is not installed.
func (s *Service) List(ctx context.Context) (*Inventory, error) {
	return nil, errUnported
}

// Check updates Homebrew's own records before it lists the packages.
func (s *Service) Check(ctx context.Context) (*Inventory, error) {
	return nil, errUnported
}

func (s *Service) Upgrade(ctx context.Context, kind Kind, fullName string, output *mygo.Channel[string]) error {
	return errUnported
}
