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

const exampleBlock = 1

func provideTestLineBlock(t testing.TB, index int) []string {
	t.Helper()
	return aoc.MustExample(t, index)
}

func TestLinesLogic(t *testing.T) {
	lines := provideTestLineBlock(t, 1)
	expectedButtons := make([]string, len(lines))
	expectedOutcome := make([]int, len(lines))
	solution := NewSolution(provideTestLineBlock(t, 0))
	_ = solution.FirstTask()
	actualOutcome := slices.Sorted(maps.Keys(solution.numberMap))
	actualButtons := make([]string, len(actualOutcome))
	for i, outcome := range actualOutcome {
		actualButtons[i] = solution.numberMap[outcome]
	}
	for i, line := range lines {
		split := strings.Split(line, ": ")
		if len(split) != 2 {
			t.Fatalf("line %d: expected exactly one colon, got %q", i, line)
		}
		outcome := split[0]
		buttons := split[1]
		expectedButtons[i] = buttons
		expectedOutcome[i] = parse.MustAtoi(outcome)
	}
	if !slices.Equal(actualOutcome, expectedOutcome) {
		t.Errorf("Not all expected numbers reached.\nexpected = %v\n  actual = %v", expectedOutcome, actualOutcome)
	}
	if !slices.Equal(actualButtons, expectedButtons) {
		t.Errorf("Not all expected buttons reached.\nexpected = %v\n  actual = %v", expectedButtons, actualButtons)
	}
}

func TestFirstTask(t *testing.T) {
	expected := 4268
	actual := NewSolution(provideTestLineBlock(t, 1)).FirstTask()
	if actual != expected {
		t.Errorf("FirstTask() = %d, expected %d", actual, expected)
	}
}

func TestSecondTask(t *testing.T) {
	t.Skip("part two not unlocked yet: run `make update-prompt` after solving part one")
	expected := -1 // placeholder: fill in with the example answer
	actual := NewSolution(provideTestLineBlock(t, 1)).SecondTask()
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
