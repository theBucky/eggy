package shell

import (
	"os"

	"github.com/egoist/mygo"
)

const themeFile = "theme"

func restoreTheme() {
	path, err := userData(themeFile)
	if err != nil {
		return
	}

	saved, err := os.ReadFile(path)
	if err != nil {
		return
	}

	switch theme := mygo.ThemeSource(saved); theme {
	case mygo.ThemeSystem, mygo.ThemeLight, mygo.ThemeDark:
		mygo.Theme.SetSource(theme)
	}
}

func (s *Service) SetTheme(theme mygo.ThemeSource) error {
	mygo.Theme.SetSource(theme)

	path, err := userData(themeFile)
	if err != nil {
		return err
	}

	return os.WriteFile(path, []byte(theme), 0o644)
}
