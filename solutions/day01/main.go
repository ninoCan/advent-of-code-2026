// Advent of Code 2026 - Day 1
// https://adventofcode.com/2026/day/1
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

func (s *Solution) parseLines() []int {
	numbers := make([]int, len(s.lines))
	for i, line := range s.lines {
		fmt.Sscanf(line, "%d", &numbers[i])
	}
	return numbers
}

func mostKFrequent(array []int, k int) []int {
	mostCommonKeys := make([]int, 0, k)
	counter := make(map[int]int)
	for _, num := range array {
		counter[num]++
	}

	if k >= len(counter) {
		for key := range counter {
			mostCommonKeys = append(mostCommonKeys, key)
		}
		return mostCommonKeys
	}

	type freqPair struct {
		key   int
		count int
	}

	pairs := make([]freqPair, 0, len(counter))
	for key, count := range counter {
		pairs = append(pairs, freqPair{key, count})
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].count > pairs[j].count
	})

	for i := range k {
		mostCommonKeys = append(mostCommonKeys, pairs[i].key)
	}

	return mostCommonKeys
}
		
func leastKFrequent(array []int, k int) []int {
	leastCommonKeys := make([]int, 0, k)
	counter := make(map[int]int)
	for _, num := range array {
		counter[num]++
	}

	if k >= len(counter) {
		for key := range counter {
			leastCommonKeys = append(leastCommonKeys, key)
		}
		return leastCommonKeys
	}

	type freqPair struct {
		key   int
		count int
	}

	pairs := make([]freqPair, 0, len(counter))
	for key, count := range counter {
		pairs = append(pairs, freqPair{key, count})
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].count < pairs[j].count
	})

	for i := range k {
		leastCommonKeys = append(leastCommonKeys, pairs[i].key)
	}

	return leastCommonKeys
}

func (s *Solution) FirstTask() int {
	numbers := s.parseLines()
	mostCommon := mostKFrequent(numbers, 3)
	answer := 1
	for _, num := range mostCommon {
		answer *= num
	}
	return answer
}

func (s *Solution) SecondTask() int {
	numbers := s.parseLines()
	mostCommon := leastKFrequent(numbers, 3)
	answer := 1
	for _, num := range mostCommon {
		answer *= num
	}
	return answer
}

func main() {
	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
