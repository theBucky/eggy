package apps

import (
	"cmp"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/feeds"
)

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
				app := s.readApp(ctx, filepath.Join(folder, entry.Name()))
				if app == nil {
					return
				}

				adding.Lock()
				defer adding.Unlock()
				apps = append(apps, *app)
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

func (s *Service) readApp(ctx context.Context, path string) *App {
	app, err := bundle.Read(path)
	if err != nil {
		return nil
	}

	feed, err := feeds.Of(ctx, app)
	if feed == nil || err != nil {
		return nil
	}

	icon, err := s.icons.draw(app)
	if err != nil {
		return nil
	}

	return &App{Path: path, Name: app.Name, Installed: installedOf(app), Feed: feed.URL, Icon: icon}
}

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
