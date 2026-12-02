// Advent of Code 2026 - Day 2
// https://adventofcode.com/2026/day/2
package main

import (
	"fmt"
	"sort"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

type Solution struct {
	lines []string
}

func NewSolution(lines []string) *Solution {
	return &Solution{lines: lines}
}

func letterValue(letter rune) int {
	switch letter {
	case 'r':
		return 1
	case 'o':
		return 2
	case 'y':
		return 3
	case 'g':
		return 4
	case 'b':
		return 5
	case 'v':
		return 6
	default:
		panic(fmt.Sprintf("unexpected letter: %c", letter))
	}
}

func (s *Solution) FirstTask() int {
	program := s.lines[0]
	position := 'r'
	traveledDistance := 0
	for i := 0; i < len(program); i++ {
		instruction := program[i]
		if letterValue(rune(instruction)) > letterValue(position) {
			traveledDistance += letterValue(rune(instruction)) - letterValue(position)
			position = rune(instruction)
		} else if letterValue(rune(instruction)) == letterValue(position) {
			traveledDistance += 6

		} else {
			traveledDistance += 6 - letterValue(position) + letterValue(rune(instruction))
			position = rune(instruction)
		}
	}
	return traveledDistance
}

func (s *Solution) SecondTask(instruction string) string {
	letters := []rune(instruction)
	sort.Slice(letters, func(i, j int) bool {
		// Ensure 'r' is always first, then sort by letter value
		if letters[i] == rune('r') {
			return true
		}
		if letters[j] == rune('r') {
			return false
		}
		return letterValue(letters[i]) > letterValue(letters[j])
	})
	return string(letters)
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	partTwo := NewSolution([]string{solution.SecondTask(aoc.MustReadInput()[0])})
	fmt.Println("The second answer is", partTwo.FirstTask())
}
