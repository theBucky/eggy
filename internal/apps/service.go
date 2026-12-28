// Package apps finds the installed applications that name an update feed and upgrades them.
package apps

import (
	"context"
	"fmt"
	"sync"

	"github.com/egoist/mygo"
	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/feeds"
	"github.com/theBucky/eggy/internal/apps/install"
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

type Service struct {
	mu sync.Mutex
	// waiting holds the upgrades that wait for AnswerQuit, by the path of their app.
	waiting map[string]pending

	drawing sync.Mutex
	icons   map[iconKey]string
}

type iconKey struct {
	path, version, build string
}

type pending struct {
	staged *install.Staged
	answer chan bool
}

// Upgrade returns nil when the user chose to keep the app running.
func (s *Service) Upgrade(ctx context.Context, path string, progress *mygo.Channel[Progress]) (*Installed, error) {
	app, err := bundle.Read(path)
	if err != nil {
		return nil, err
	}

	updates, err := fetchUpdates(ctx, app)
	if err != nil {
		return nil, err
	}

	// A page that stopped listening also cancels the context, which ends the upgrade.
	report := func(stage Stage, percent *int) { _ = progress.Send(Progress{Stage: stage, Percent: percent}) }

	staged, err := install.Stage(ctx, app, updates, install.Progress{
		Downloading: func(percent *int) { report(Downloading, percent) },
		Installing:  func() { report(Installing, nil) },
	})
	if err != nil {
		return nil, err
	}
	defer staged.Discard()

	running, err := install.IsRunning(ctx, app)
	if err != nil {
		return nil, err
	}

	if running {
		answer := s.wait(path, staged)
		report(Waiting, nil)

		select {
		case quit := <-answer:
			if !quit {
				return nil, nil
			}
		case <-ctx.Done():
			s.settle(path, func(upgrade pending) { upgrade.staged.Discard() })

			return nil, ctx.Err()
		}

		report(Installing, nil)
	}

	installed, err := staged.Swap(ctx)
	if err != nil {
		return nil, err
	}

	return &Installed{Version: installed.Version, Build: installed.Build}, nil
}

func fetchUpdates(ctx context.Context, app bundle.Bundle) ([]feeds.Update, error) {
	feed, err := feeds.Of(ctx, app)
	if err != nil {
		return nil, err
	}

	if feed == nil {
		return nil, fmt.Errorf("%s no longer names its update feed.", app.Name)
	}

	return feed.Check(ctx)
}

func (s *Service) wait(path string, staged *install.Staged) <-chan bool {
	answer := make(chan bool, 1)

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.waiting == nil {
		s.waiting = map[string]pending{}
	}

	s.waiting[path] = pending{staged: staged, answer: answer}

	return answer
}

func (s *Service) AnswerQuit(path string, quit bool) {
	s.settle(path, func(upgrade pending) { upgrade.answer <- quit })
}

// settle ends a wait under the lock, so that DiscardWaiting returns only once a discarded release
// is gone.
func (s *Service) settle(path string, end func(pending)) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if upgrade, ok := s.waiting[path]; ok {
		end(upgrade)
		delete(s.waiting, path)
	}
}

// DiscardWaiting removes the staged replacements of upgrades that still wait for an answer.
func DiscardWaiting(s *Service) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, upgrade := range s.waiting {
		upgrade.staged.Discard()
	}
}
