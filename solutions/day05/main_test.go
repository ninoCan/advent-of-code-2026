package main

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/parse"
)

func provideTestLineBlock(t testing.TB, index int) []string {
	t.Helper()
	return aoc.MustExample(t, index)
}

func TestParseButtons(t *testing.T) {
	expected := []string{"[9]", "[*9]", "[/2]", "[1->9]", "[oct]", "[bksp]"}
	actual := NewSolution(provideTestLineBlock(t, 0)).buttons
	missing := make([]string, len(expected))
	for _, button := range expected {
		if !actual.Has(button) {
			missing = append(missing, button)
		}
	}
	if slices.Equal(missing, []string{}) {
		t.Fatalf("Failed to parse the buttons:\nexpected = %v\n  actual = %v", expected, actual)
	}
}

func TestFirstTask(t *testing.T) {
	expected := 4268
	actual := NewSolution(provideTestLineBlock(t, 0)).FirstTask()
	if actual != expected {
		t.Errorf("FirstTask() = %d, expected %d", actual, expected)
	}
}

func TestSecondTask(t *testing.T) {
	t.Skip("part two not unlocked yet: run `make update-prompt` after solving part one")
	expected := -1 // placeholder: fill in with the example answer
	actual := NewSolution(provideTestLineBlock(t, 0)).SecondTask()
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
