// Advent of Code 2026 - Day 6
// https://adventofcode.com/2026/day/6
package main

import (
	"fmt"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

type Solution struct {
	lines []string
	grid  [][]int
}

func NewSolution(lines []string) *Solution {
	grid := make([][]int, len(lines)/2)
	return &Solution{lines: lines, grid: grid}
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
