package shell

import (
	"os"

	"github.com/egoist/mygo"
)

const themeFile = "theme"

type Theme string

const (
	System Theme = "system"
	Light  Theme = "light"
	Dark   Theme = "dark"
)

func restoreTheme() {
	path, err := userData(themeFile)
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

func (s *Service) SetTheme(theme Theme) error {
	mygo.Theme.SetSource(mygo.ThemeSource(theme))

	path, err := userData(themeFile)
	if err != nil {
		return err
	}

	return os.WriteFile(path, []byte(theme), 0o644)
}
