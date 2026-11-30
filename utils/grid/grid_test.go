package grid

import (
	"slices"
	"testing"
)

func TestGrid(t *testing.T) {
	g := New([]string{"ab", "cd", "ef"})
	if g.Width != 2 || g.Height != 3 {
		t.Fatalf("size = %dx%d", g.Width, g.Height)
	}
	if got := g.Columns(); !slices.Equal(got, []string{"ace", "bdf"}) {
		t.Errorf("Columns = %v", got)
	}
	if got := g.MainDiagonals(); !slices.Equal(got, []string{"e", "cf", "ad", "b"}) {
		t.Errorf("MainDiagonals = %v", got)
	}
	if got := g.AntiDiagonals(); !slices.Equal(got, []string{"a", "bc", "de", "f"}) {
		t.Errorf("AntiDiagonals = %v", got)
	}
	if p, ok := g.FindFirst('d'); !ok || p != P(1, 1) {
		t.Errorf("FindFirst = %v %v", p, ok)
	}
	if n := len(g.Neighbors8(P(0, 0))); n != 3 {
		t.Errorf("Neighbors8 corner = %d", n)
	}
	if P(0, 0).Move(Up) != P(0, -1) || Up.TurnRight() != Right || Left.TurnRight() != Up {
		t.Error("directions")
	}
}
