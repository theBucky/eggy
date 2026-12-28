package shell

import (
	"math"

	"github.com/egoist/mygo"
)

// opening is the room the window made for a pane, and the bounds the window had before.
type opening struct {
	expansion
	before mygo.Rectangle
	// deferred tells that the pane closed in full screen, where the window can't shrink.
	deferred bool
}

type motion struct {
	from, to mygo.Rectangle
}

// resizer is used on the main thread only.
type resizer struct {
	window *mygo.Window
	opened *opening
	motion *motion
}

func (r *resizer) attach(window *mygo.Window) {
	r.window = window

	window.OnLeaveFullScreen(func() {
		if r.opened != nil && r.opened.deferred {
			r.planCollapse()
			r.move(1)
		}
	})
}

func (r *resizer) planExpansion(width int) int {
	if r.opened != nil {
		r.opened.deferred = false

		return 0
	}

	bounds := r.destination()
	area := mygo.Screen.DisplayMatching(bounds).WorkArea
	wanted := expansionOf(bounds, area, width)

	if wanted.width == 0 {
		return 0
	}

	r.opened = &opening{expansion: wanted, before: bounds}

	return r.plan(wanted.expand(bounds))
}

func (r *resizer) planCollapse() int {
	if r.opened == nil {
		return 0
	}

	if r.window.IsFullScreen() {
		r.opened.deferred = true

		return 0
	}

	to := r.opened.collapse(r.destination(), minWidth)
	r.opened = nil

	return r.plan(to)
}

func (r *resizer) destination() mygo.Rectangle {
	if r.motion != nil {
		return r.motion.to
	}

	return r.window.Bounds()
}

func (r *resizer) plan(to mygo.Rectangle) int {
	from := r.window.Bounds()
	r.motion = nil

	if to != from {
		r.motion = &motion{from: from, to: to}
	}

	return to.Width - from.Width
}

func (r *resizer) move(share float64) {
	if r.motion == nil {
		return
	}

	r.window.SetBounds(r.motion.at(share))

	if share == 1 {
		r.motion = nil
	}
}

func (m motion) at(share float64) mygo.Rectangle {
	left := math.Round(float64(m.from.X) + float64(m.to.X-m.from.X)*share)
	width := math.Round(float64(m.from.Width) + float64(m.to.Width-m.from.Width)*share)

	return mygo.Rectangle{X: int(left), Y: m.to.Y, Width: int(width), Height: m.to.Height}
}

// collapsed returns the state the window would have without the room for a pane.
func (r *resizer) collapsed(state mygo.WindowState) mygo.WindowState {
	if r.opened == nil {
		return state
	}

	bounds := mygo.Rectangle{X: state.X, Y: state.Y, Width: state.Width, Height: state.Height}

	// A window that fills the display with the pane open counts as maximized, and its state then
	// keeps the bounds from before.
	if bounds == r.opened.before {
		state.Maximized = false

		return state
	}

	bounds = r.opened.collapse(bounds, minWidth)
	state.X, state.Width = bounds.X, bounds.Width

	return state
}
