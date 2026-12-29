package apps

import (
	"encoding/base64"
	"sync"

	"github.com/egoist/mygo"
	"github.com/theBucky/eggy/internal/apps/bundle"
)

type icons struct {
	mu    sync.Mutex
	drawn map[iconKey]string
}

type iconKey struct {
	path string
	Installed
}

// draw draws one icon at a time, since each one holds up the main thread, which also presents the page.
func (i *icons) draw(app bundle.Bundle) (string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	key := iconKey{path: app.Path, Installed: installedOf(app)}
	if icon, ok := i.drawn[key]; ok {
		return icon, nil
	}

	png, err := mygo.Shell.FileIcon(app.Path, 96)
	if err != nil {
		return "", err
	}

	if i.drawn == nil {
		i.drawn = map[iconKey]string{}
	}

	i.drawn[key] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)

	return i.drawn[key], nil
}
