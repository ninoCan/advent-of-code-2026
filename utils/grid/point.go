// Package grid provides 2D points, directions and a byte grid.
//
// Coordinates follow screen conventions: X grows to the right (column),
// Y grows downwards (row). Up is therefore {0, -1}.
package grid

import (
	"fmt"
)

type Point struct{ X, Y int }

func P(x, y int) Point { return Point{x, y} }

func (p Point) Add(q Point) Point      { return Point{p.X + q.X, p.Y + q.Y} }
func (p Point) Sub(q Point) Point      { return Point{p.X - q.X, p.Y - q.Y} }
func (p Point) Scale(k int) Point      { return Point{p.X * k, p.Y * k} }
func (p Point) Move(d Direction) Point { return p.Add(d.Delta()) }
func (p Point) String() string         { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }

// Manhattan returns the taxicab distance between p and q.
func (p Point) Manhattan(q Point) int {
	return abs(p.X-q.X) + abs(p.Y-q.Y)
}

// Neighbors4 returns the orthogonally adjacent points (up, right, down, left).
func (p Point) Neighbors4() []Point {
	out := make([]Point, 0, 4)
	for _, d := range Directions {
		out = append(out, p.Move(d))
	}
	return out
}

// Neighbors8 returns the orthogonally and diagonally adjacent points.
func (p Point) Neighbors8() []Point {
	out := make([]Point, 0, 8)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx != 0 || dy != 0 {
				out = append(out, Point{p.X + dx, p.Y + dy})
			}
		}
	}
	return out
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Return the set of points that are equedistant from p
func (p Point) Circle(radius int) []Point {
	rim := []Point{}
	for i := 0; i <= radius; i++ {
		rim = append(rim, Point{X: p.X + (radius - i), Y: p.Y - i})
		rim = append(rim, Point{X: p.X - (radius - i), Y: p.Y - i})
		rim = append(rim, Point{X: p.X + (radius - i), Y: p.Y + i})
		rim = append(rim, Point{X: p.X - (radius - i), Y: p.Y + i})
	}
	return rim
}

func Baricenter(points ...Point) Point { 
	var baricenter Point
	total := len(points)
	if total == 0 {
		return baricenter
	}
	xs, ys := 0, 0
	for _, point := range points {
		xs += point.X
		ys += point.Y
	}
	return Point{xs / total, ys / total}
}