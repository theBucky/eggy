// Package install replaces an installed app with a verified release.
package install

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"syscall"

	"github.com/egoist/mygo"
	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/feeds"
	"github.com/theBucky/eggy/internal/command"
)

// Progress is told how far staging is. The percent is nil when the archive's size is unknown.
type Progress struct {
	Downloading func(percent *int)
	Installing  func()
}

// Staged is a verified release that is ready to replace the installed app.
type Staged struct {
	app         bundle.Bundle
	work        string
	replacement string
}

// Stage downloads, unpacks, and verifies the first of the updates that allows for all three.
func Stage(ctx context.Context, app bundle.Bundle, updates []feeds.Update, progress Progress) (*Staged, error) {
	err := fmt.Errorf("%s is already up to date.", app.Name)

	for _, update := range updates {
		var staged *Staged

		if staged, err = prepare(ctx, app, update, progress); err == nil {
			return staged, nil
		}
	}

	return nil, err
}

func prepare(ctx context.Context, app bundle.Bundle, update feeds.Update, progress Progress) (*Staged, error) {
	address, err := url.Parse(update.Release.URL)
	if err != nil {
		return nil, err
	}

	work, err := makeWork(app.Path)
	if err != nil {
		return nil, err
	}

	staged := &Staged{app: app, work: work}
	archive := filepath.Join(work, path.Base(address.EscapedPath()))

	if err := staged.fill(ctx, update, archive, progress); err != nil {
		staged.Discard()

		return nil, err
	}

	return staged, nil
}

func (s *Staged) fill(ctx context.Context, update feeds.Update, archive string, progress Progress) error {
	if err := download(ctx, update.Release, archive, progress.Downloading); err != nil {
		return err
	}

	progress.Installing()

	replacement, err := unpack(ctx, archive, s.work, s.app)
	if err != nil {
		return err
	}

	s.replacement = replacement

	return update.Verify(ctx, archive, replacement)
}

// Renaming the replacement into place only works within a volume, so it stages on the app's.
func makeWork(app string) (string, error) {
	folder := filepath.Dir(app)

	var installed, temporary syscall.Stat_t

	if err := syscall.Stat(folder, &installed); err != nil {
		return "", err
	}

	if err := syscall.Stat(os.TempDir(), &temporary); err != nil {
		return "", err
	}

	if installed.Dev == temporary.Dev {
		folder = os.TempDir()
	}

	return os.MkdirTemp(folder, ".eggy-")
}

// Discard removes the downloaded files, which leaves an app that was already swapped in place.
func (s *Staged) Discard() {
	os.RemoveAll(s.work)
}

// Swap quits the app, puts the release in its place, and relaunches the app if it was running.
// Canceling the context has no effect once the swap started.
func (s *Staged) Swap(ctx context.Context) (bundle.Bundle, error) {
	if err := ctx.Err(); err != nil {
		return bundle.Bundle{}, err
	}

	ctx = context.WithoutCancel(ctx)

	wasRunning, err := forceQuit(ctx, s.app)
	if err != nil {
		return bundle.Bundle{}, err
	}

	// eggy can't quit between both moves while they hold the main thread.
	err = errors.New("eggy is quitting.")
	mygo.RunOnMain(func() {
		// Moving a whole bundle avoids the app management access needed to delete files inside.
		if err = mygo.Shell.TrashItem(s.app.Path); err == nil {
			err = os.Rename(s.replacement, s.app.Path)
		}
	})

	if err != nil {
		return bundle.Bundle{}, err
	}

	installed, err := bundle.Read(s.app.Path)
	if err != nil {
		return bundle.Bundle{}, err
	}

	if wasRunning {
		// The release is in place even when macOS refuses to open the app.
		_, _ = command.Command{Path: "/usr/bin/open", Args: []string{"-g", s.app.Path}}.Output(ctx)
	}

	return installed, nil
}
