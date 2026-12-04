// Advent of Code 2026 - Day 4
// https://adventofcode.com/2026/day/4
package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/set"
	"github.com/ninoCan/advent-of-code-2026/utils/fn"
)

type Solution struct {
	lines []string
	instructionSet set.Set[rune]
}

func NewSolution(lines []string) *Solution {
	instructionSet := set.Set[rune]{'r': {},'o': {},'y': {},'g': {},'b': {},'v': {}}
	return &Solution{lines: lines, instructionSet: instructionSet}
}

// Create a regex pattern matching the sequence and/or its subsequences.
// The pattern will match any of the characters in the sequence,
// as well as the '?' character, which can match any character.
// example: sequence = "roygbv" -> pattern = "^(roygbv)*(r|ro|roy|royg|roygb)?$"
func makeRegexPattern(sequence string)  *regexp.Regexp {
	prefixes := make([]string, len(sequence))
	for i := range sequence {
		prefixes[i] = sequence[:i+1]
	}

	partial := strings.Join(prefixes, "|")

	pattern := "^(" + sequence + ")*(" + partial + ")?$"
	return regexp.MustCompile(pattern)
}

func distinctCommands(line string) map[rune][]int {
	commands := make(map[rune][]int)
	for i, char := range line {
		if char == '?' {
			continue
		}
		commands[char] = append(commands[char], i)
	}
	return commands
}

func isCompatible(pattern, line string) bool {
	patternChars := []rune(pattern)
	lineChars := []rune(line)

	for i, letter := range lineChars {
		if letter != '?' && letter != patternChars[i%len(patternChars)] {
			return false
		}
	}
	return true
}


func (s *Solution) FirstTask() int {
	minimumLengths := make([]int, len(s.lines))
	for i, line := range s.lines {
		commands := distinctCommands(line)
		if len(commands) == 0 || len(commands) == 1 {
			minimumLengths[i] = 1
			continue
		}
		minimumLengths[i] = fn.AskMe(line)
	}
	return fn.Sum(minimumLengths)
}

func (s *Solution) SecondTask() int {
	return 0
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
