// Advent of Code 2026 - Day 12
// https://adventofcode.com/2026/day/12
package main

import (
	"fmt"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

type Solution struct {
	lines         []string
	roomTemplates []RoomTemplate
	room          RoomDeployment
}

func NewSolution(lines []string) *Solution {
	return &Solution{lines: lines}
}

func (s *Solution) FirstTask(steps int) int {
	return 0
}

func (s *Solution) SecondTask() int {
	return 0
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask(8))
	fmt.Println("The second answer is", solution.SecondTask())
}
