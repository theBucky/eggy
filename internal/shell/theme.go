package shell

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

type Theme string

const (
	System Theme = "system"
	Light  Theme = "light"
	Dark   Theme = "dark"
)

func restoreTheme() {
	path, err := themePath()
	if err != nil {
		return
	}

	saved, err := os.ReadFile(path)
	if err != nil {
		return
	}

	switch theme := Theme(saved); theme {
	case System, Light, Dark:
		mygo.Theme.SetSource(mygo.ThemeSource(theme))
	}
}

func setTheme(theme Theme) error {
	mygo.Theme.SetSource(mygo.ThemeSource(theme))

	path, err := themePath()
	if err != nil {
		return err
	}

	return os.WriteFile(path, []byte(theme), 0o644)
}

func themePath() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)

	return filepath.Join(dir, "theme"), err
}
