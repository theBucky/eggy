package shell

import "github.com/egoist/mygo"

type expansion struct {
	width int
	shift int
}

// Grows to the right, then to the left once the right side of the display is used up.
func expansionOf(bounds, area mygo.Rectangle, width int) expansion {
	right := max(area.X+area.Width-(bounds.X+bounds.Width), 0)
	left := max(bounds.X-area.X, 0)
	grown := min(width, right+left)

	return expansion{width: grown, shift: max(grown-right, 0)}
}

func (e expansion) expand(bounds mygo.Rectangle) mygo.Rectangle {
	bounds.X -= e.shift
	bounds.Width += e.width

	return bounds
}

func (e expansion) collapse(bounds mygo.Rectangle, minWidth int) mygo.Rectangle {
	width := min(e.width, bounds.Width-minWidth)

	bounds.X += min(e.shift, width)
	bounds.Width -= width

	return bounds
}
