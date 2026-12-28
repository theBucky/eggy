// Package shell owns the window, the menus, and the theme.
package shell

import (
	"os"

	"github.com/egoist/mygo"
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

type Service struct {
	pane resizer
}

func (s *Service) Launch() (Launch, error) {
	home, err := os.UserHomeDir()

	return Launch{Home: home, Theme: Theme(mygo.Theme.Source())}, err
}

func (s *Service) SetTheme(theme Theme) error {
	return setTheme(theme)
}

// PlanExpansion returns how much wider the window will get to make room for a pane.
func (s *Service) PlanExpansion(width int) (change int) {
	mygo.RunOnMain(func() { change = s.pane.planExpansion(width) })

	return change
}

// PlanCollapse returns how much the window's width will change when the pane closes.
func (s *Service) PlanCollapse() (change int) {
	mygo.RunOnMain(func() { change = s.pane.planCollapse() })

	return change
}

// Move puts the window at a share of the way to the planned bounds, and ends the plan at 1.
func (s *Service) Move(share float64) {
	mygo.RunOnMain(func() { s.pane.move(share) })
}
