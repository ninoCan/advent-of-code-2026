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
	examples := make([][]string, 18)
	for i := range examples {
		examples[i] = aoc.MustExample(t, i)
	}
	return examples
}

func TestFirstTask(t *testing.T) {
	expected := []int{1, 1, 1, 1, 2, 2, 2, 2, 5, 30}
	for i, lines := range provideTestLines(t) {
		if i > 9 {
			break
		}
		actual := NewSolution(lines).FirstTask()
		if actual != expected[i] {
			t.Errorf("FirstTask() = %d, expected %d for the field\n%s", actual, expected[i], strings.Join(lines, "\n"))
		}
	}
}

func TestSecondTask(t *testing.T) {
	expected := []int{1, 1, 1, 1, 6, 6, 5, 196}
	for i, answer := range expected {
		lines := provideTestLines(t)[10 + i]
		actual := NewSolution(lines).SecondTask()
		if actual != answer {
			t.Errorf("SecondTask() = %d, expected %d for the field\n%s", actual, answer, strings.Join(lines, "\n"))
		}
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
