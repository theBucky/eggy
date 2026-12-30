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
	Home  string           `json:"home"`
	Theme mygo.ThemeSource `json:"theme"`
}

type Service struct {
	pane resizer
}

func (s *Service) Launch() (Launch, error) {
	home, err := os.UserHomeDir()

	return Launch{Home: home, Theme: mygo.Theme.Source()}, err
}

func (s *Service) Reveal() { s.pane.window.SetOpacity(1) }

func (s *Service) PlanExpansion(width int) (change int) {
	mygo.RunOnMain(func() { change = s.pane.planExpansion(width) })

	return change
}

func (s *Service) PlanCollapse() (change int) {
	mygo.RunOnMain(func() { change = s.pane.planCollapse() })

	return change
}

func (s *Service) Move(share float64) {
	mygo.RunOnMain(func() { s.pane.move(share) })
}
