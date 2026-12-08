package main

import (
	"os"
	"testing"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

func provideTestLines(t testing.TB) []string {
	t.Helper()
	return aoc.MustExample(t, 0)
}

func TestFirstTask(t *testing.T) {
	expected := "dceacbed"
	actual := NewSolution(provideTestLines(t)).FirstTask()
	if actual != expected {
		t.Errorf("FirstTask() = %s, expected %s", actual, expected)
	}
}

func TestSteps(t *testing.T) {
	hintBlock := aoc.MustExample(t, 1)
	solution := NewSolution(provideTestLines(t))
	underTest := solution.engine.Scramble
	for i := 0; i < 11; i++ {
		input := hintBlock[i*5 + 1]
		expected := hintBlock[i * 5 + 3]
		actual := input + underTest(input, i)
		if actual != expected {
			t.Errorf("Scramle(base, %d) failed:\nexpected = %s\nactual = %s", i, expected, actual)
		}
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
