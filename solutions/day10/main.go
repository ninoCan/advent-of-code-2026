// Advent of Code 2026 - Day 10
// https://adventofcode.com/2026/day/10
package main

import (
	"fmt"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/fn"
)

type Solution struct {
	lines      []string
	labyrinths []*Labyrinth
}

func NewSolution(lines []string) *Solution {
	labs := make([]*Labyrinth, 0)
	l, labLines := 0, []string{}
	for _, line := range lines {
		if line == "" || l == len(lines) - 1 {
			labs = append(labs, NewLabyrinth(labLines))
			l++
			labLines = []string{}
		continue
		}
		labLines = append(labLines, line)
	}
	return &Solution{lines: lines, labyrinths: labs}
}

func (s *Solution) FirstTask() int {
	labResults := make([]int, len(s.labyrinths))
	for i := range s.labyrinths {
		_len := func(x string) int { return len(x) }
		LabyrintInstructionLengths := fn.Map(s.labyrinths[i].minimalInstructions, _len)
		labResults[i] = fn.Sum(LabyrintInstructionLengths)
	}
	return fn.Product(labResults)
}

func (s *Solution) SecondTask() int {
	return 0
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
