// Advent of Code 2026 - Day 5
// https://adventofcode.com/2026/day/5
package main

import (
	"fmt"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

type Solution struct {
	lines []string
	numberMap map[int]string
	buttons   set.Set[string]
}

func NewSolution(lines []string) *Solution {
	numberMap := map[int]string{0: "(no buttons pushed)"}
	return &Solution{lines: lines, numberMap: numberMap}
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
