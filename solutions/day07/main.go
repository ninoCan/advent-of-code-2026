// Advent of Code 2026 - Day 7
// https://adventofcode.com/2026/day/7
package main

import (
	"fmt"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/fn"
)

type Solution struct {
	lines      []string
	directives []Directive
}

func NewSolution(lines []string) *Solution {
	s := &Solution{lines: lines, directives: []Directive{}}
	for _, line := range s.lines {
		s.directives = append(s.directives, new(Directive).FromString(line))
	}
	return s
}

func (s *Solution) FirstTask() string {
	const target string = "SHOVEL"
	objects := map[string]Location{}
	atFilter := func(d Directive) bool { return d.instruction == At }
	for _, at := range fn.Filter(s.directives, atFilter) {
		objects[at.label] = *at.position
	}
	objects = s.ResolveDirectives(objects, target)
	return objects[target].AsString()
}

func (s *Solution) ResolveDirectives(objects map[string]Location, target string) map[string]Location {
	filter := func(i Instruction) (func(d Directive) bool) {
		return func (d Directive) bool {
			_, isKnown := objects[d.label]
			return d.instruction == i && !isKnown
		}
	}
	for {
		if _, found := objects[target]; found { break }

		for _, from := range fn.Filter(s.directives, filter(From)) {
			anchor, isKnown := objects[from.references[0]]
			if isKnown {
				objects[from.label] = anchor.Add(*from.position)
			}
		}

		for _, between := range fn.Filter(s.directives, filter(Between)) {
			anchor1, isKnown1 := objects[between.references[0]]
			anchor2, isKnown2 := objects[between.references[1]]
			if isKnown1 && isKnown2 {
				objects[between.label] = baricenter(anchor1, anchor2)
			}
		}
	}
	return objects
}

func (s *Solution) SecondTask() int {
	return 0
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
