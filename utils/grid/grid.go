package grid

import (
	"iter"
	"strings"
)

// Grid is a rectangular matrix of bytes, indexed as Cells[y][x].
type Grid struct {
	Cells         [][]byte
	Width, Height int
}

// New builds a grid from text lines (all lines are expected to share a width).
func New(lines []string) *Grid {
	cells := make([][]byte, 0, len(lines))
	for _, l := range lines {
		if l == "" {
			continue
		}
		cells = append(cells, []byte(l))
	}
	g := &Grid{Cells: cells, Height: len(cells)}
	if g.Height > 0 {
		g.Width = len(cells[0])
	}
	return g
}

// Filled builds a width x height grid filled with c.
func Filled(width, height int, c byte) *Grid {
	cells := make([][]byte, height)
	for y := range cells {
		cells[y] = []byte(strings.Repeat(string(c), width))
	}
	return &Grid{Cells: cells, Width: width, Height: height}
}

func (g *Grid) InBounds(p Point) bool {
	return p.X >= 0 && p.X < g.Width && p.Y >= 0 && p.Y < g.Height
}

// At returns the cell at p; it panics when p is out of bounds.
func (g *Grid) At(p Point) byte { return g.Cells[p.Y][p.X] }

// Get returns the cell at p and whether p is inside the grid.
func (g *Grid) Get(p Point) (byte, bool) {
	if !g.InBounds(p) {
		return 0, false
	}
	return g.Cells[p.Y][p.X], true
}

func (g *Grid) Set(p Point, c byte) { g.Cells[p.Y][p.X] = c }

// Points iterates over every coordinate, row by row.
func (g *Grid) Points() iter.Seq[Point] {
	return func(yield func(Point) bool) {
		for y := range g.Height {
			for x := range g.Width {
				if !yield(Point{x, y}) {
					return
				}
			}
		}
	}
}

// All iterates over every (point, cell) pair, row by row.
func (g *Grid) All() iter.Seq2[Point, byte] {
	return func(yield func(Point, byte) bool) {
		for p := range g.Points() {
			if !yield(p, g.At(p)) {
				return
			}
		}
	}
}

// Find returns all the points holding c.
func (g *Grid) Find(c byte) []Point {
	var out []Point
	for p, v := range g.All() {
		if v == c {
			out = append(out, p)
		}
	}
	return out
}

// FindFirst returns the first point holding c.
func (g *Grid) FindFirst(c byte) (Point, bool) {
	for p, v := range g.All() {
		if v == c {
			return p, true
		}
	}
	return Point{}, false
}

// Neighbors4 returns the in-bounds orthogonal neighbours of p.
func (g *Grid) Neighbors4(p Point) []Point { return g.inBounds(p.Neighbors4()) }

// Neighbors8 returns the in-bounds orthogonal and diagonal neighbours of p.
func (g *Grid) Neighbors8(p Point) []Point { return g.inBounds(p.Neighbors8()) }

// CountNeighbors counts how many of the 8 neighbours of p hold c.
func (g *Grid) CountNeighbors(p Point, c byte) int {
	n := 0
	for _, q := range g.Neighbors8(p) {
		if g.At(q) == c {
			n++
		}
	}
	return n
}

func (g *Grid) inBounds(ps []Point) []Point {
	out := ps[:0]
	for _, p := range ps {
		if g.InBounds(p) {
			out = append(out, p)
		}
	}
	return out
}

func (g *Grid) Rows() []string {
	out := make([]string, g.Height)
	for y, row := range g.Cells {
		out[y] = string(row)
	}
	return out
}

func (g *Grid) Columns() []string {
	out := make([]string, g.Width)
	for x := range g.Width {
		col := make([]byte, g.Height)
		for y := range g.Height {
			col[y] = g.Cells[y][x]
		}
		out[x] = string(col)
	}
	return out
}

// MainDiagonals returns the diagonals running top-left to bottom-right.
func (g *Grid) MainDiagonals() []string {
	var out []string
	for start := -(g.Height - 1); start < g.Width; start++ {
		var sb strings.Builder
		for y := range g.Height {
			if x := start + y; x >= 0 && x < g.Width {
				sb.WriteByte(g.Cells[y][x])
			}
		}
		out = append(out, sb.String())
	}
	return out
}

// AntiDiagonals returns the diagonals running top-right to bottom-left.
func (g *Grid) AntiDiagonals() []string {
	var out []string
	for sum := 0; sum < g.Width+g.Height-1; sum++ {
		var sb strings.Builder
		for y := range g.Height {
			if x := sum - y; x >= 0 && x < g.Width {
				sb.WriteByte(g.Cells[y][x])
			}
		}
		out = append(out, sb.String())
	}
	return out
}

func (g *Grid) Diagonals() []string {
	return append(g.MainDiagonals(), g.AntiDiagonals()...)
}

// Transpose returns a new grid with rows and columns swapped.
func (g *Grid) Transpose() *Grid { return New(g.Columns()) }

func (g *Grid) Clone() *Grid {
	cells := make([][]byte, g.Height)
	for y, row := range g.Cells {
		cells[y] = append([]byte(nil), row...)
	}
	return &Grid{Cells: cells, Width: g.Width, Height: g.Height}
}

func (g *Grid) String() string { return strings.Join(g.Rows(), "\n") }
