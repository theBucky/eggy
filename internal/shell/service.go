// Package shell owns the window, the menus, and the theme.
package shell

import (
	"os"

	"github.com/egoist/mygo"
)

type Theme string

const (
	System Theme = "system"
	Light  Theme = "light"
	Dark   Theme = "dark"
)

type MenuCommand string

const (
	Settings MenuCommand = "settings"
	Refresh  MenuCommand = "refresh"
)

var MenuCommands = mygo.NewEvent[MenuCommand]("menuCommand")

type Launch struct {
	Home  string `json:"home"`
	Theme Theme  `json:"theme"`
}

type Service struct{}

func (s *Service) Launch() (Launch, error) {
	home, err := os.UserHomeDir()

	return Launch{Home: home, Theme: System}, err
}

func (s *Service) SetTheme(theme Theme) error {
	return nil
}

// PlanExpansion returns how much wider the window will get to make room for a pane.
func (s *Service) PlanExpansion(width float64) (float64, error) {
	return 0, nil
}

// PlanCollapse returns how much the window's width will change when the pane closes.
func (s *Service) PlanCollapse() (float64, error) {
	return 0, nil
}

// Move animates the window to the planned bounds and returns when the window gets there.
func (s *Service) Move() error {
	return nil
}

func Open(s *Service) {
	window := mygo.NewWindow(mygo.WindowOptions{
		Title:                "eggy",
		URL:                  "/",
		StateKey:             "main",
		Width:                1150,
		Height:               760,
		MinWidth:             1150,
		MinHeight:            760,
		Hidden:               true,
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 18, Y: 18},
		BackgroundColor:      "light-dark(#f5f5f5, #101010)",
	})

	window.OnReadyToShow(window.Show)
}
