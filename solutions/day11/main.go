// Advent of Code 2026 - Day 11
// https://adventofcode.com/2026/day/11
package main

import (
	"fmt"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

type Solution struct {
	lines []string
	initValue int
}

func NewSolution(lines []string, initValue int) *Solution {
	return &Solution{lines: lines, initValue: initValue}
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
