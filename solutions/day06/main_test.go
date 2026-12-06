package main

import (
	"os"
	"testing"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/grid"
)

const exampleBlock = 0

func provideTestLines(t testing.TB) []string {
	t.Helper()
	return aoc.MustExample(t, exampleBlock)
}

func TestFirstTask(t *testing.T) {
	expected := 6
	actual := NewSolution(provideTestLines(t)).FirstTask()
	if actual != expected {
		t.Errorf("FirstTask() = %d, expected %d", actual, expected)
	}
}

func TestSecondTask(t *testing.T) {
	expected := grid.Point{X: 12, Y: 22}
	solution := NewSolution(provideTestLines(t))
	_ = solution.FirstTask()
	actual := solution.SecondTask()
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
