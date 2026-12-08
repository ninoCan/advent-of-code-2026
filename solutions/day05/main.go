// Advent of Code 2026 - Day 5
// https://adventofcode.com/2026/day/5
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/fn"
	"github.com/ninoCan/advent-of-code-2026/utils/set"
	"gonum.org/v1/gonum/stat/combin"
)

type Solution struct {
	lines     []string
	numberMap map[int]string
	buttons   set.Set[string]
	microwave *FancyMicrowave
}

func parseButtons(input string) set.Set[string] {
	bits := strings.Split(input, " ")
	return set.New(bits...)
}

func NewSolution(lines []string) *Solution {
	numberMap := map[int]string{0: "(no buttons pushed)"}
	buttons := parseButtons(lines[0])
	microwave := NewFancyMicrowave(buttons)
	return &Solution{lines: lines, numberMap: numberMap, buttons: buttons, microwave: microwave}
}

func (s *Solution) FirstTask() int {
	buttonArray := slices.Collect(maps.Keys(s.buttons))
	permutations := combin.Permutations(len(buttonArray)*3, 3)
	operationalMap := map[int]string{}
	for _, indices := range permutations {
		s.microwave.value = 0
		var chain strings.Builder
		for _, index := range indices {
			command := buttonArray[index%len(buttonArray)]
			newValue := s.microwave.Call(command)
			s.microwave.value = newValue
			chain.WriteString(command)
		}
		result := s.microwave.value
		if _, ok := operationalMap[result]; !ok {
			operationalMap[result] = chain.String()
		} else {
			operationalMap[result] += "," + chain.String()
		}
	}
	return fn.Sum(slices.Collect(maps.Keys(operationalMap)))
}

func (s *Solution) SecondTask() int {
	trie := NewButtonTrie()
	valueCount := 0
	looping := 0
	depth := 0
	for {
		if len(trie.values) == valueCount {
			looping++
			if looping > 10 {
				break
			}
		} else {
			valueCount = len(trie.values)
		}

		for button := range s.buttons{
			trie = trie.PressAgain(button, depth)	
		}
	}
	values := slices.Collect(maps.Keys(trie.values))
	return fn.Sum(values)
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
