package main

import (
	"fmt"

	"github.com/ninoCan/advent-of-code-2026/utils/grid"
)

type Location grid.Point

func (l Location) String() string   { return fmt.Sprintf("%d,%d", l.X, l.Y) }
func NewLocation(x, y int) Location { return Location{X: x, Y: y} }
func baricenter(l Location, r Location) Location {
	return Location(grid.Baricenter(grid.Point(l), grid.Point(r)))
}
func (l Location) Add(r Location) Location {
	return Location{X: l.X + r.X, Y: l.Y + r.Y}
}
func antipodal(c Location, o Location) Location {
	return Location{X: 2*c.X - o.X, Y: 2*c.Y - o.Y}
}
