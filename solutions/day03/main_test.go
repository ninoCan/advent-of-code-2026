package main

import (
	"os"
	"testing"
	"strings"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

// exampleBlock is the index (0-based) of the ``` code block in README.md
// holding the example input. Alternatively use aoc.LinesRange("README.md", n, m).


func provideTestLines(t testing.TB) [][]string {
	t.Helper()
	examples := make([][]string, 10)
	for i := range examples {
		examples[i] = aoc.MustExample(t, i)
	}
	return examples
}

func TestFirstTask(t *testing.T) {
	expected := []int{1, 1, 1, 1, 2, 2, 2, 2, 5, 30}
	for i, lines := range provideTestLines(t) {
		actual := NewSolution(lines).FirstTask()
		if actual != expected[i] {
			t.Errorf("FirstTask() = %d, expected %d for the field\n%s", actual, expected[i], strings.Join(lines, "\n"))
		}
	}
}

func TestSecondTask(t *testing.T) {
	t.Skip("part two not unlocked yet: run `make update-prompt` after solving part one")
	expected := -1 // placeholder: fill in with the example answer
	actual := NewSolution(provideTestLines(t)[0]).SecondTask()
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
