// Advent of Code 2026 - Day 6
// https://adventofcode.com/2026/day/6
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/grid"
	"github.com/ninoCan/advent-of-code-2026/utils/parse"
)

type Solution struct {
	lines []string
}

func NewSolution(lines []string) *Solution {
	return &Solution{lines: lines}
}

func parseWires(line string) map[int][]int {
	key := parse.MustAtoi(strings.Split(line, "-")[0])
	values := parse.Naturals(strings.Split(line, "-")[1])
	return map[int][]int{key: values}
}

func (s *Solution) FirstTask() int {
	data := parseData(s)
	return findCenterDFS(data)
}

func findCorners(data map[int][]int) []int {
	corners := []int{}
	for point := range maps.Keys(data) {
		if len(data[point]) == 2 {
			corners = append(corners, point)
		}
		if len(corners) == 4 {
			return corners
		}
	}
	return corners
}

func findCenterDFS(data map[int][]int) int {
	visited := []int{}
	toVisit := findCorners(data)
	for len(toVisit) > 0 {
		next := toVisit[0]
		toVisit = toVisit[1:]
		visited = append(visited, next)
		for _, point := range data[next] {
			if !slices.Contains(visited, point) && !slices.Contains(toVisit, point) {
				toVisit = append(toVisit, point)
			}
		}
		if len(visited)+len(toVisit) == len(data) {
			return toVisit[len(toVisit)-1]
		}
	}
	return visited[len(visited)-1]
}

func parseData(s *Solution) map[int][]int {
	data := map[int][]int{}
	for _, line := range s.lines {
		for key, values := range parseWires(line) {
			if _, ok := data[key]; !ok {
				data[key] = values
			} else {
				data[key] = append(data[key], values...)
			}
			for _, value := range values {
				if _, ok := data[value]; !ok {
					data[value] = []int{key}
				} else {
					data[value] = append(data[value], key)
				}
			}
		}
	}
	return data
}

func (s *Solution) SecondTask() grid.Point {
	return grid.Point{X: -1, Y: -1}
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
