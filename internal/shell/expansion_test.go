package shell

import (
	"testing"

	"github.com/egoist/mygo"
)

var area = mygo.Rectangle{X: -500, Y: 25, Width: 2560, Height: 1400}

func eachExpansion(check func(bounds mygo.Rectangle, wanted int)) {
	for width := minWidth; width <= area.Width; width += 47 {
		for x := area.X; x <= area.X+area.Width-width; x += 43 {
			for wanted := 0; wanted <= 1500; wanted += 75 {
				check(mygo.Rectangle{X: x, Y: 100, Width: width, Height: 760}, wanted)
			}
		}
	}
}

func TestExpandingTakesTheRoomItAsksForUpToTheWholeDisplay(t *testing.T) {
	eachExpansion(func(bounds mygo.Rectangle, wanted int) {
		grown := expansionOf(bounds, area, wanted).expand(bounds)

		if want := min(bounds.Width+wanted, area.Width); grown.Width != want {
			t.Fatalf("%+v expanded by %d is %d wide, want %d", bounds, wanted, grown.Width, want)
		}

		if grown.X < area.X || grown.X+grown.Width > area.X+area.Width {
			t.Fatalf("%+v expanded by %d leaves the display: %+v", bounds, wanted, grown)
		}
	})
}

func TestCollapsingUndoesAnExpansion(t *testing.T) {
	eachExpansion(func(bounds mygo.Rectangle, wanted int) {
		e := expansionOf(bounds, area, wanted)

		if got := e.collapse(e.expand(bounds), minWidth); got != bounds {
			t.Fatalf("%+v expanded by %d collapses to %+v", bounds, wanted, got)
		}
	})
}

func TestExpandingMovesLeftOnlyByWhatTheRightSideLacks(t *testing.T) {
	bounds := mygo.Rectangle{X: 900, Y: 100, Width: 1150, Height: 760}

	if got, want := expansionOf(bounds, area, 400), (expansion{width: 400, shift: 390}); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestCollapsingAWindowNarrowedSinceKeepsTheMinimumWidth(t *testing.T) {
	narrowed := mygo.Rectangle{X: 0, Y: 100, Width: 1200, Height: 760}
	want := mygo.Rectangle{X: 50, Y: 100, Width: 1150, Height: 760}

	if got := (expansion{width: 400, shift: 400}).collapse(narrowed, minWidth); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
