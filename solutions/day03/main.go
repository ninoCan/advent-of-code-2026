// Advent of Code 2026 - Day 3
// https://adventofcode.com/2026/day/3
package main

import (
	"fmt"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/set"
)

type Coord struct {
	x, y int
}

type Solution struct {
	lines []string
	trees set.Set[Coord]
}

func NewSolution(lines []string) *Solution {
	trees := set.New[Coord]()
	for y, line := range lines {
		for x, char := range line {
			if char == '#' {
				trees.Add(Coord{x, y})
			}
		}
	}
	return &Solution{lines: lines, trees: trees}
}

func (s *Solution) isVertexOfASquare(anchor, right Coord) bool {
	side := right.x - anchor.x
	bottom := Coord{anchor.x, anchor.y + side}
	diagonal := Coord{right.x, right.y + side}
	return s.trees.Has(bottom) && s.trees.Has(diagonal)
}
	
func (s *Solution) isVertexOfARotatedSquare(anchor, right Coord) bool {
	horizontalOffset := right.x - anchor.x
	verticalOffset := right.y - anchor.y
	
	bottom := Coord{anchor.x - verticalOffset, anchor.y + horizontalOffset}
	diagonal := Coord{right.x - verticalOffset, right.y + horizontalOffset}
	return s.trees.Has(bottom) && s.trees.Has(diagonal)	
}

func (s *Solution) FirstTask() int {
	squareNumber := 0
	for anchor := range s.trees {
		for right := range s.trees {
			if right.y == anchor.y && right.x > anchor.x {
				if s.isVertexOfASquare(anchor, right) {
					squareNumber++
				}
			}
		}
	}
	return squareNumber
}

func (s *Solution) SecondTask() int {
	squareNumber := s.FirstTask()
	for anchor := range s.trees {
		for right := range s.trees {
			if right.y > anchor.y && right.x > anchor.x {
				if s.isVertexOfARotatedSquare(anchor, right) {
					squareNumber++
				}
			}
		}
	}		
	return squareNumber
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
