// Advent of Code 2026 - Day 12
// https://adventofcode.com/2026/day/12
package main

import (
	"fmt"
	"regexp"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

type Solution struct {
	lines         []string
	roomTemplates []*RoomTemplate
	room          *RoomDeployment
}

func NewSolution(lines []string) *Solution {
	templates := ParseTemplates(lines)
	return &Solution{lines: lines, roomTemplates: templates, room: new(RoomDeployment{})}
}

func ParseTemplates(lines []string) []*RoomTemplate {
	namePattern := regexp.MustCompile(`Room "([a-zA-Z0-9])":`)
	recursionPattern := regexp.MustCompile(`(^[a-zA-Z0-9]+)$`)
	wallsFloorsPattern := regexp.MustCompile(`^[.#]+$`)

	templates := []*RoomTemplate{}
	name, recursive, mundane := "", []string{}, []string{}
	for _, line := range lines {
		if match := namePattern.FindStringSubmatch(line); len(match) > 0 {
			if name != "" {
				templates = append(templates, NewRoomTemplate(name, recursive, mundane))
			}
			name = match[1]
		}
		if match := recursionPattern.FindStringSubmatch(line); len(match) > 0 {
			recursive = append(recursive, match[1])
		}
		if match := wallsFloorsPattern.FindStringSubmatch(line); len(match) > 0 {
			mundane = append(mundane, line)
		}
	}
	templates = append(templates, NewRoomTemplate(name, recursive, mundane))
	return templates
}

func (s *Solution) FirstTask(steps int) int {

	s.room = NewRoomDeployment(s.roomTemplates, steps)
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
