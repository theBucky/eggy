package apps

import (
	"cmp"
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/feeds"
)

// List leaves out the apps that it can't read or that name no feed.
func (s *Service) List(ctx context.Context) ([]App, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	var (
		reading sync.WaitGroup
		adding  sync.Mutex
	)

	apps := []App{}

	for _, folder := range []string{"/Applications", filepath.Join(home, "Applications")} {
		// Not every account has an Applications folder of its own.
		entries, _ := os.ReadDir(folder)

		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".app") {
				continue
			}

			reading.Go(func() {
				if app, err := s.readApp(ctx, filepath.Join(folder, entry.Name())); err == nil && app != nil {
					adding.Lock()
					defer adding.Unlock()
					apps = append(apps, *app)
				}
			})
		}
	}

	reading.Wait()

	slices.SortFunc(apps, func(a, b App) int {
		return cmp.Or(
			strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
			strings.Compare(a.Path, b.Path),
		)
	})

	return apps, nil
}

func (s *Service) readApp(ctx context.Context, path string) (*App, error) {
	app, err := bundle.Read(path)
	if err != nil {
		return nil, err
	}

	feed, err := feeds.Of(ctx, app)
	if feed == nil || err != nil {
		return nil, err
	}

	icon, err := s.icon(app)
	if err != nil {
		return nil, err
	}

	return &App{
		Path:    path,
		Name:    app.Name,
		Version: app.Version,
		Build:   app.Build,
		Feed:    feed.URL,
		Icon:    icon,
	}, nil
}

// icon draws one icon at a time, since each one holds up the main thread, which also presents the page.
func (s *Service) icon(app bundle.Bundle) (string, error) {
	s.drawing.Lock()
	defer s.drawing.Unlock()

	key := iconKey{path: app.Path, version: app.Version, build: app.Build}
	if icon, ok := s.icons[key]; ok {
		return icon, nil
	}

	png, err := mygo.Shell.FileIcon(app.Path, 96)
	if err != nil {
		return "", err
	}

	if s.icons == nil {
		s.icons = map[iconKey]string{}
	}

	s.icons[key] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)

	return s.icons[key], nil
}

// Check returns the release that upgrades the app, or nil when the app is up to date.
func (s *Service) Check(ctx context.Context, path string) (*feeds.Release, error) {
	app, err := bundle.Read(path)
	if err != nil {
		return nil, err
	}

	updates, err := fetchUpdates(ctx, app)
	if err != nil || len(updates) == 0 {
		return nil, err
	}

	return &updates[0].Release, nil
}
