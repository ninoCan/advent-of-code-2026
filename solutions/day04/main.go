// Advent of Code 2026 - Day 4
// https://adventofcode.com/2026/day/4
package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/fn"
)

type Solution struct {
	lines []string
}

type Entry struct {
	Key  rune
	Indices []int
}

func NewSolution(lines []string) *Solution {
	return &Solution{lines: lines}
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

func orderIndices(commands map[rune][]int) []Entry {
	entries := make([]Entry, 0, len(commands))
	for key, indices := range commands {
		entries = append(entries, Entry{Key: key, Indices: indices})
	}
	
	sort.Slice(entries, func(i, j int) bool {
		return len(entries[i].Indices) > len(entries[j].Indices)
	})
	return entries
}

func allDifferent(nums []int, base int) bool {
    seen := make(map[int]struct{}, len(nums))

    for _, n := range nums {
        remainder := n % base

        if _, exists := seen[remainder]; exists {
            return false
        }

        seen[remainder] = struct{}{}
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
		baseLength := len(commands)
		for {
			occupation := make([]int, 0, len(commands))
			for _, entry := range orderIndices(commands) {	
				if !allDifferent(entry.Indices, baseLength) {
					for _, index := range entry.Indices {
						occupation = append(occupation, index % baseLength)
					}
				} else {
					occupation = append(occupation, entry.Indices[0] % baseLength)
				}
			}
			if allDifferent(occupation, baseLength) {
				minimumLengths[i] = baseLength
				break
			} else {
				baseLength++
			}
		}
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
