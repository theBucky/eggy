package shell

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
)

const (
	stateKey       = "main"
	statesFile     = "window-state.json"
	minWidth       = 1150
	minHeight      = 760
	revealDeadline = time.Second
)

func Open(s *Service) {
	restoreTheme()
	mygo.App.SetWindowStateStore(windowStates{pane: &s.pane})

	window := mygo.NewWindow(mygo.WindowOptions{
		Title:                "eggy",
		URL:                  "/",
		StateKey:             stateKey,
		Width:                minWidth,
		Height:               minHeight,
		MinWidth:             minWidth,
		MinHeight:            minHeight,
		Hidden:               true,
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 18, Y: 18},
		BackgroundColor:      "light-dark(#f5f5f5, #101010)",
		Page:                 mygo.PageOptions{HighRefreshRate: true, BackgroundThrottling: throttling},
	})

	s.pane.attach(window)
	installMenu(window)
	installContextMenu(window)

	window.OnClose(func(e *mygo.CloseEvent) {
		if !e.Quitting {
			e.PreventDefault()
			window.Hide()
		}
	})
	mygo.App.OnActivate(func(bool) { window.Show() })

	// WebKit paints only in windows on screen, so the page paints its first frame unseen.
	window.SetOpacity(0)
	window.Show()
	time.AfterFunc(revealDeadline, s.Reveal)
}

type windowStates struct {
	pane *resizer
}

func (w windowStates) LoadWindowStates() (map[string]mygo.WindowState, error) {
	path, err := userData(statesFile)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var states map[string]mygo.WindowState
	err = json.Unmarshal(data, &states)

	return states, err
}

func (w windowStates) SaveWindowStates(states map[string]mygo.WindowState) error {
	states[stateKey] = w.pane.collapsed(states[stateKey])

	path, err := userData(statesFile)
	if err != nil {
		return err
	}

	data, err := json.Marshal(states)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}

func userData(file string) (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)

	return filepath.Join(dir, file), err
}
