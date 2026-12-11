package main

import (
	"os"
	"strings"
	"testing"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

func provideTestLines(t testing.TB, index int) []string {
	t.Helper()
	return aoc.MustExample(t, index)
}

func TestFirstTask(t *testing.T) {
	inputStub := 2026
	expected := 3545
	actual := NewSolution(provideTestLines(t, 0), inputStub).FirstTask()
	if actual != expected {
		t.Errorf("FirstTask() = %d, expected %d", actual, expected)
	}
}

func TestResolve(t *testing.T) {
	expected := 3545
	inputStub := 2026
	actual := NewSolution(provideTestLines(t, 0), inputStub).Resolve(inputStub)
	if actual != expected {
		t.Errorf("FirstTask() = %d, expected %d", actual, expected)
	}
}

func TestSecondTask(t *testing.T) {
	inputStub := 2026
	expected := 40
	actual := NewSolution(provideTestLines(t, 0), inputStub).SecondTask()
	if actual != expected {
		t.Errorf("SecondTask() = %d, expected %d", actual, expected)
	}
}

func TestLocationIDs(t *testing.T) {
	inputStub := 2026
	expected := strings.Join(provideTestLines(t, 1), "")
	sol := NewSolution(provideTestLines(t, 0), inputStub)
	_ = sol.SecondTask()
	actual := sol.accumulator.locationIDs.String()
	if actual != expected {
		t.Errorf("SecondTask() = %s, expected %s", actual, expected)
	}
}

func BenchmarkSolution(b *testing.B) {
	lines, err := aoc.ReadLines(aoc.InputFile)
	if os.IsNotExist(err) {
		b.Skip("no input.txt: run `make input`")
	}
	for b.Loop() {
		s := NewSolution(lines, 2026)
		s.FirstTask()
		s.SecondTask()
	}
}
