// Advent of Code 2026 - Day 9
// https://adventofcode.com/2026/day/9
package main

import (
	"fmt"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

type Solution struct {
	lines []string
	motherboard Motherboard
}

func NewSolution(lines []string) *Solution {
	return &Solution{lines: lines}
}

func (s *Solution) FirstTask() int {
	return s.motherboard.printingTime
}

func (s *Solution) SecondTask() int {
	return 0
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
