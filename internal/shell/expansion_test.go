package shell

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/theBucky/eggy/internal/testutil"
)

func TestExpansionUsesTheRightEdgeFirstAndIsReversible(t *testing.T) {
	testutil.Check(t, 10_000, func(x int16, width, left, right, extra uint8) bool {
		bounds := mygo.Rectangle{X: int(x), Y: 100, Width: minWidth + int(width), Height: minHeight}
		area := mygo.Rectangle{
			X: bounds.X - int(left), Y: 25,
			Width: bounds.Width + int(left) + int(right), Height: 1400,
		}

		e := expansionOf(bounds, area, int(extra))
		grown := e.expand(bounds)
		want := bounds
		want.Width = min(bounds.Width+int(extra), area.Width)
		want.X = min(bounds.X, area.X+area.Width-want.Width)
		return grown == want && e.collapse(grown) == bounds
	})
}

func TestCollapseRespectsAResizeAtTheRightEdge(t *testing.T) {
	display := mygo.Rectangle{Width: 1600, Height: 900}
	original := mygo.Rectangle{X: 400, Y: 100, Width: 1200, Height: 760}
	e := expansionOf(original, display, 400)
	narrowed := e.expand(original)
	narrowed.Width = 1200
	want := mygo.Rectangle{X: 50, Y: 100, Width: 1150, Height: 760}
	if got := e.collapse(narrowed); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
