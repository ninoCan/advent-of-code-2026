// Advent of Code 2026 - Day 4
// https://adventofcode.com/2026/day/4
package main

import (
	"fmt"
	"strings"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/fn"
)

type Solution struct {
	lines []string
}

type Entry struct {
	Key     rune
	Indices []int
}

func NewSolution(lines []string) *Solution {
	return &Solution{lines: lines}
}

func (s *Solution) FirstTask() int {
	minimumLengths := make([]int, len(s.lines))
	for i, line := range s.lines {
		minimumLengths[i] = shortestBarcodeLength(line)
	}
	return fn.Sum(minimumLengths)
}

func shortestBarcodeLength(line string) int {
	fullLength := len(line)
	for length := 1; length <= fullLength; length++ {
		newLength, isConmpatible := isShortenedValidLenght(line, length)
		if isConmpatible {
			return newLength
		}
	}
	return fullLength
}

func isShortenedValidLenght(line string, length int) (int, bool) {
	residueColors := make([]rune, length)
	for index, char := range line {
		if char == '?' {
			continue
		}

		residue := index % length
		if residueColors[residue] != 0 && residueColors[residue] != char {
			return 0, false
		}
		residueColors[residue] = char
	}

	return length, true
}

func (s *Solution) SecondTask() int {
	theLine := strings.Join(s.lines, "")
	return shortestBarcodeLength(theLine)
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
