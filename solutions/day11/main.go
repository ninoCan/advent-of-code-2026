// Advent of Code 2026 - Day 11
// https://adventofcode.com/2026/day/11
package main

import (
	"fmt"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

type Solution struct {
	lines       []string
	accumulator *Accumulator
}

func NewSolution(lines []string, initValue int) *Solution {
	return &Solution{lines: lines, accumulator: NewAccumulator(initValue)}
}

func (s *Solution) FirstTask() int {
	for _, line := range s.lines {
		// res := s.accumulator.Evaluate(line)
		// fmt.Printf("%-35.35s => %10d\n", line, res)
		_ = s.accumulator.Evaluate(line)
	}
	return s.accumulator.currentValue
}

func (s *Solution) SecondTask() int {
	for n := -10_000; n <= 10_000; n++ {
		res := s.Resolve(n)
		if res == 2026 {
			s.accumulator.locationIDs = append(s.accumulator.locationIDs, n)
		}
	}
	return len(s.accumulator.locationIDs)
}

func (s *Solution) Resolve(initial int) int {
	acc := initial
	for _, line := range s.lines {
		acc = Evaluate(acc, line)
	}
	return acc
}

func main() {
	solution := NewSolution(aoc.MustReadInput(), 2026)
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
