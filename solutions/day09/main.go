// Advent of Code 2026 - Day 9
// https://adventofcode.com/2026/day/9
package main

import (
	"fmt"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

type Solution struct {
	lines     []string
	matrix    map[[2]int]Trace
	mainboard *Mainboard
}

func NewSolution(lines []string) *Solution {
	matrix := make(map[[2]int]Trace, len(lines)*len(lines[0]))
	for i, line := range lines {
		for j, char := range line {
			matrix[[2]int{i, j}] = Trace(char)
		}
	}
	return &Solution{lines: lines, matrix: matrix, mainboard: new(Mainboard{})}
}

func (s *Solution) FirstTask() int {
	s.MustParseFromLines()
	return s.mainboard.printingTime
}

func (s *Solution) SecondTask() int {
	return 0
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
