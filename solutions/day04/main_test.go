package main

import (
	"os"
	"testing"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

// exampleBlock is the index (0-based) of the ``` code block in README.md
// holding the example input. Alternatively use aoc.LinesRange("README.md", n, m).
const exampleBlock = 0

func provideTestLines(t testing.TB) []string {
	t.Helper()
	return aoc.MustExample(t, exampleBlock)
}

func TestFirstTaskLineByLine(t *testing.T) {
	expected := []int{3, 2, 5, 4, 1, 1}
	for i, line := range provideTestLines(t) {
		actual := NewSolution([]string{line}).FirstTask()
		if actual != expected[i] {
			t.Errorf("FirstTask() = %d, expected %d for line %q", actual, expected[i], line)
		}
	}
	cornerCases := []string{"??o?vv??"}
	expected = []int{4}
	for i, line := range cornerCases {
		actual := NewSolution([]string{line}).FirstTask()
		if actual != expected[i] {
			t.Errorf("FirstTask() = %d, expected %d for corner case %q", actual, expected[i], line)
		}
	}
}

func TestFirstTask(t *testing.T) {
	expected := 16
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
