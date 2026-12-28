// Package apps finds the installed applications that name an update feed and upgrades them.
package apps

import (
	"context"
	"errors"

	"github.com/egoist/mygo"
	"github.com/theBucky/eggy/internal/apps/feeds"
)

type App struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Build   string `json:"build"`
	Feed    string `json:"feed"`
	// Icon is a data URL.
	Icon string `json:"icon"`
}

type Stage string

const (
	Downloading Stage = "download"
	Installing  Stage = "install"
	// Waiting lasts until AnswerQuit says whether the running app may be quit.
	Waiting Stage = "waiting"
)

type Progress struct {
	Stage Stage `json:"stage"`
	// Percent is set while downloading an archive of a known size.
	Percent *int `json:"percent,omitzero"`
}

type Installed struct {
	Version string `json:"version"`
	Build   string `json:"build"`
}

type Service struct{}

var errUnported = errors.New("not ported yet")

func (s *Service) List(ctx context.Context) ([]App, error) {
	return nil, errUnported
}

// Check returns the release that upgrades the app, or nil when the app is up to date.
func (s *Service) Check(ctx context.Context, path string) (*feeds.Release, error) {
	return nil, errUnported
}

// Upgrade returns nil when the user chose to keep the app running.
func (s *Service) Upgrade(ctx context.Context, path string, progress *mygo.Channel[Progress]) (*Installed, error) {
	return nil, errUnported
}

func (s *Service) AnswerQuit(path string, quit bool) {}

// DiscardWaiting removes the staged replacements of upgrades that still wait for an answer.
func DiscardWaiting(s *Service) {}
