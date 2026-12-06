package main

import (
	"math"
	"os"
	"testing"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

const exampleBlock = 0

func provideTestLines(t testing.TB) []string {
	t.Helper()
	return aoc.MustExample(t, exampleBlock)
}

func TestExampleGrid(t *testing.T) {
	actual := NewSolution(provideTestLines(t)).grid
	if len(actual) == 0 {
		t.Errorf("Actual not yet populated")
	}
	expected := [][]int{[]int{4, 9, 2}, []int{1, 6, 5}, []int{3, 8, 7}}
	if len(actual) != 3 || len(actual[0]) != 3 || len(actual[1]) != 3 || len(actual[2]) != 3 {
		maxYAxis := int(math.Max(math.Max(float64(len(actual[0])), float64(len(actual[1]))), float64(len(actual[2]))))
		t.Errorf("The grid dimensions do not match the example:\nexpected 3 x 3\n  actual = %d x %d", len(actual), maxYAxis)
	}
	for i := range actual {
		for j := 0; j < len(actual[i]); j++ {
			if actual[i][j] != expected[i][j] {
				t.Errorf("The calculate grid does not match the example:\nexpected = %v\n  actual = %v", expected, actual)
			}
		}
	}
}

func TestFirstTask(t *testing.T) {
	expected := 6
	actual := NewSolution(provideTestLines(t)).FirstTask()
	if actual != expected {
		t.Errorf("FirstTask() = %d, expected %d", actual, expected)
	}
}

func TestSecondTask(t *testing.T) {
	t.Skip("part two not unlocked yet: run `make update-prompt` after solving part one")
	expected := -1 // placeholder: fill in with the example answer
	actual := NewSolution(provideTestLines(t)).SecondTask()
	if actual != expected {
		t.Errorf("SecondTask() = %d, expected %d", actual, expected)
	}
}

func BenchmarkSolution(b *testing.B) {
	lines, err := aoc.ReadLines(aoc.InputFile)
	if os.IsNotExist(err) {
		b.Skip("no input.txt: run `make input`")
	}
	for b.Loop() {
		s := NewSolution(lines)
		s.FirstTask()
		s.SecondTask()
	}
}
