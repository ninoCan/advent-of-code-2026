// Advent of Code 2026 - Day 8
// https://adventofcode.com/2026/day/8
package main

import (
	"fmt"
	"strings"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/parse"
)

type Solution struct {
	lines  []string
	engine *PasswordGenerator
}

func NewSolution(lines []string) *Solution {
	parseLine := func(line string) string {
		return strings.Split(line, ": ")[1]
	}

	generator := new(PasswordGenerator{
		seed:   parseLine(lines[0]),
		pivot:  parse.MustAtoi(parseLine(lines[1])),
		lenght: parse.MustAtoi(parseLine(lines[2])),
	})
	return &Solution{lines: lines, engine: generator}
}

func (s *Solution) FirstTask() string {
	return s.engine.Generate()
}

func (s *Solution) SecondTask() string {
	const offset = 100000000000000
	passwordChars := []rune{}
	start := offset + s.engine.pivot - 1
	stop := start + s.engine.lenght
	for i := start; i < stop; i++ {
		passwordChars = append(passwordChars, []rune(s.engine.seed)[s.engine.GeneratingFunction(i)])
	}
	return string(passwordChars)
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
