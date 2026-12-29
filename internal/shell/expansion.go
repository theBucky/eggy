package shell

import "github.com/egoist/mygo"

type expansion struct {
	width int
	shift int
}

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

func (e expansion) collapse(bounds mygo.Rectangle) mygo.Rectangle {
	width := min(e.width, bounds.Width-minWidth)

	bounds.X += min(e.shift, width)
	bounds.Width -= width

	return bounds
}
