package apps

import (
	"context"
	"fmt"

	"github.com/egoist/mygo"
	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/feeds"
	"github.com/theBucky/eggy/internal/apps/install"
)

type Installed struct {
	Version string `json:"version"`
	Build   string `json:"build"`
}

func installedOf(app bundle.Bundle) Installed {
	return Installed{Version: app.Version, Build: app.Build}
}

type App struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Installed
	Feed string `json:"feed"`
	Icon string `json:"icon"`
}

type Stage string

const (
	Downloading Stage = "download"
	Installing  Stage = "install"
	Waiting     Stage = "waiting"
)

type Progress struct {
	Stage   Stage `json:"stage"`
	Percent *int  `json:"percent,omitzero"`
}

type Service struct {
	waiting waitlist
	icons   icons
}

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
		answer := s.waiting.add(path, staged)
		report(Waiting, nil)

		select {
		case quit := <-answer:
			if !quit {
				return nil, nil
			}
		case <-ctx.Done():
			s.waiting.settle(path, func(upgrade pending) { upgrade.staged.Discard() })

			return nil, ctx.Err()
		}

		report(Installing, nil)
	}

	replaced, err := staged.Swap(ctx)
	if err != nil {
		return nil, err
	}

	return new(installedOf(replaced)), nil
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

func (s *Service) AnswerQuit(path string, quit bool) {
	s.waiting.settle(path, func(upgrade pending) { upgrade.answer <- quit })
}

func DiscardWaiting(s *Service) {
	s.waiting.discard()
}
