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
	"github.com/ninoCan/advent-of-code-2026/utils/set"
)

type WireMap map[int][]int

type Solution struct {
	lines     []string
	data      WireMap
	distances map[int]map[int]int
	field     map[int]grid.Point
}

func NewSolution(lines []string) *Solution {
	return &Solution{lines: lines}
}

func (s *Solution) FirstTask() int {
	s.data = parseData(s)
	return findCenterDFS(s.data)
}

func parseWires(line string) WireMap {
	key := parse.MustAtoi(strings.Split(line, "-")[0])
	values := parse.Naturals(strings.Split(line, "-")[1])
	return WireMap{key: values}
}

func findCorners(data WireMap) []int {
	corners := []int{}
	for point, neighbors := range data {
		if len(neighbors) == 2 {
			corners = append(corners, point)
		}
		if len(corners) == 4 {
			return corners
		}
	}
	return corners
}

func findCenterDFS(data WireMap) int {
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

func parseData(s *Solution) WireMap {
	data := WireMap{}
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
	target := initialize(s)
	s.distances = map[int]map[int]int{}
	known := []int{1, 2, 3}
	nexts := s.enqueueNeighbors([]int{}, known, known...)

	s.refreshDistancesBFS()

	fmt.Println("Starting triangulated search...")
	for !slices.Contains(known, target) {
		next := nexts[0]
		nexts = nexts[1:]
		nexts = s.enqueueNeighbors(nexts, known, next)
		coord, found := s.Triangulate(next)
		if found {
			s.field[next] = coord
			known = append(known, next)
		} else {
			nexts = append(nexts, next)
		}
	}
	fmt.Println("FOUND IT!!!!")
	return s.field[target]
}

func (s *Solution) enqueueNeighbors(nexts, known []int, items ...int) []int {
	for _, item := range items {
		for _, neighbor := range s.data[item] {
			if !slices.Contains(known, neighbor) && !slices.Contains(nexts, neighbor) {
				nexts = append(nexts, neighbor)
			}
		}
	}
	return nexts
}

func (s *Solution) refreshDistancesBFS() {
	for source := range s.data {
		s.distances[source] = distanceFrom(source, s.data)
	}
}

func distanceFrom(source int, data WireMap) map[int]int {
	distances := map[int]int{source: 0}
	distanceBFS([]int{source}, 0, distances, data)
	return distances
}

func distanceBFS(queue []int, head int, distances map[int]int, data WireMap) {
	if head == len(queue) {
		return 
	}
	
	current := queue[head]
	for _, neighbor := range data[current] {
		if _, visited := distances[neighbor]; visited {
			continue
		}
		distances[neighbor] = distances[current] + 1
		queue = append(queue, neighbor)
	}
	
	distanceBFS(queue, head+1, distances, data)
}

func initialize(s *Solution) int {
	var target int
	if len(s.data) == 9 {
		target = 7
	} else {
		target = 2026
	}

	s.field = map[int]grid.Point{}
	if len(s.data) == 9 {
		s.field[1] = grid.Point{X: 11, Y: 20}
		s.field[2] = grid.Point{X: 10, Y: 22}
		s.field[3] = grid.Point{X: 12, Y: 20}
	} else {
		s.field[1] = grid.Point{X: 47, Y: 30}
		s.field[2] = grid.Point{X: 29, Y: 59}
		s.field[3] = grid.Point{X: 56, Y: 35}
	}
	return target
}

func (s *Solution) updateDistances(left int, right int) {
	distance := findDistanceDFS(left, right, s.data)
	if _, ok := s.distances[left]; !ok {
		s.distances[left] = map[int]int{}
	} else {
		s.distances[left][right] = distance
	}
	if _, ok := s.distances[right]; !ok {
		s.distances[right] = map[int]int{}
	} else {
		s.distances[right][left] = distance
	}
}

func (s *Solution) Triangulate(target int) (grid.Point, bool) {
	fmt.Printf("Triangulating %d...", target)
	occupation := slices.Collect(maps.Values(s.field))
	canditates := set.Set[grid.Point]{}
	for reference, coord := range s.field {
		fmt.Printf(" %d,", reference)
		if len(canditates) == 0 {
			for point := range s.TraceCompass(coord, s.distances[target][reference]) {
				if !slices.Contains(occupation, point) {
					canditates.Add(point)
				}
			}
		} else {
			new_candidates := s.TraceCompass(coord, s.distances[target][reference])
			canditates = canditates.Intersection(new_candidates)
		}
	}
	if len(canditates) == 1 {
		point := canditates.First()
		fmt.Printf(" ...TRIANGULATED %v!\n", point)
		return point, true
	}
	fmt.Printf(" ...no match!\n")
	return grid.Point{X: -1, Y: -1}, false
}

func (s *Solution) TraceCompass(center grid.Point, radius int) set.Set[grid.Point] {
	border := set.New[grid.Point](center.Circle(radius)...)
	return border
}

func findDistanceDFS(a, b int, data WireMap) int {
	distance := 0
	neighbors := data[a]
	visited := []int{a}
	next_neighbors := []int{}
	for len(neighbors) != 0 {
		for len(neighbors) > 0 {
			next := neighbors[0]
			if next == b {
				distance++
				return distance
			}
			visited = append(visited, next)
			neighbors = neighbors[1:]
			for _, point := range data[next] {
				if !slices.Contains(visited, point) && !slices.Contains(next_neighbors, point) {
					next_neighbors = append(next_neighbors, point)
				}
			}
		}
		distance++
		neighbors = next_neighbors
		if len(neighbors) == 0 {
			return 0
		}
		next_neighbors = []int{}
	}
	return distance
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("\nThe second answer is", solution.SecondTask())
}
