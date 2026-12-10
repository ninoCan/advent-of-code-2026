// Advent of Code 2026 - Day 10
// https://adventofcode.com/2026/day/10
package main

import (
	"fmt"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

type Solution struct {
	lines                []string
	labyrinths           []Labyrinth
}

func NewSolution(lines []string) *Solution {
	return &Solution{lines: lines}
}

func (s *Solution) FirstTask() int {
	return 0
}

func (s *Solution) SecondTask() int {
	return 0
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
