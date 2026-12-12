package main

import (
	"fmt"
	"os"
	"testing"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

func provideTestLines(t testing.TB, index int) []string {
	t.Helper()
	return aoc.MustExample(t, index)
}

func TestFirstTask(t *testing.T) {
	expected := 19472200
	actual := NewSolution(provideTestLines(t, 0)).FirstTask(8)
	if actual != expected {
		t.Errorf("FirstTask() = %d, expected %d", actual, expected)
	}
}

func TestFirstTask_OneRecursion(t *testing.T) {
	expectedLength := 40
	expected := [25]string(provideTestLines(t, 2))
	underTest := NewSolution(provideTestLines(t, 0))
	_ = underTest.FirstTask(1)
	actualLength := underTest.room.minimalLength
	actual := [25]string(underTest.room.ArrayString())
	if actualLength != expectedLength {
		t.Errorf("FirstTask() Length %d not matching expectation %d", actualLength, expectedLength)
		fmt.Printf("Expected = %v\n  Actual = %v", expected, actual)
		t.FailNow()
	}
	if actual != expected {
		t.Errorf("FirstTask() = %s, expected %s", actual, expected)
	}
}

func TestSecondTask(t *testing.T) {
	t.Skip("part two not unlocked yet: run `make update-prompt` after solving part one")
	expected := -1 // placeholder: fill in with the example answer
	actual := NewSolution(provideTestLines(t, 0)).SecondTask()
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
		s.FirstTask(8)
		s.SecondTask()
	}
}
