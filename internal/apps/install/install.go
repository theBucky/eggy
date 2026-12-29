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
	"github.com/theBucky/eggy/internal/trash"
)

type Progress struct {
	Downloading func(percent *int)
	Installing  func()
}

type Staged struct {
	app         bundle.Bundle
	work        string
	replacement string
}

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
	work, err := makeWork(app.Path)
	if err != nil {
		return nil, err
	}

	replacement, err := obtain(ctx, app, update, work, progress)
	if err != nil {
		os.RemoveAll(work)

		return nil, err
	}

	return &Staged{app: app, work: work, replacement: replacement}, nil
}

func obtain(ctx context.Context, app bundle.Bundle, update feeds.Update, work string, progress Progress) (string, error) {
	address, err := url.Parse(update.Release.URL)
	if err != nil {
		return "", err
	}

	archive := filepath.Join(work, path.Base(address.EscapedPath()))

	if err := download(ctx, update.Release, archive, progress.Downloading); err != nil {
		return "", err
	}

	progress.Installing()

	replacement, err := unpack(ctx, archive, work, app)
	if err != nil {
		return "", err
	}

	return replacement, update.Verify(ctx, archive, replacement)
}

// os.Rename cannot move the replacement across volumes.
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

func (s *Staged) Discard() {
	os.RemoveAll(s.work)
}

func (s *Staged) Swap(ctx context.Context) (bundle.Bundle, error) {
	if err := ctx.Err(); err != nil {
		return bundle.Bundle{}, err
	}

	ctx = context.WithoutCancel(ctx)

	wasRunning, err := forceQuit(ctx, s.app)
	if err != nil {
		return bundle.Bundle{}, err
	}

	// mygo processes quit requests on the same thread as the swap.
	err = errors.New("eggy is quitting.")
	mygo.RunOnMain(func() {
		err = s.replace()
	})

	if wasRunning {
		_, _ = command.Command{Path: "/usr/bin/open", Args: []string{"-g", s.app.Path}}.Output(ctx)
	}

	if err != nil {
		return bundle.Bundle{}, err
	}

	return bundle.Read(s.app.Path)
}

// macOS requires App Management access to delete bundle contents but not to move whole bundles.
func (s *Staged) replace() error {
	// macOS can purge temporary files during the swap.
	beside := filepath.Join(filepath.Dir(s.app.Path), filepath.Base(s.work)+"-release")
	if err := os.Rename(s.replacement, beside); err != nil {
		return err
	}

	err := trash.Move(s.app.Path)
	if err == nil {
		err = os.Rename(beside, s.app.Path)
	}

	if err != nil {
		_ = os.Rename(beside, s.replacement)
	}

	return err
}
