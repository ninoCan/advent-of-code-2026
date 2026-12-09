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
	expectedValues := []int{290521, 50104, 1853455}
	inputs := [][]string{provideTestLines(t, 0), provideTestLines(t, 5), provideTestLines(t, 7)}
	expectedBoards := [][]string{provideTestLines(t, 4), provideTestLines(t, 5), provideTestLines(t, 6)}
	var actual int
	for i := 0; i < 3; i++ {
		sol := NewSolution(inputs[i])
		actual = sol.FirstTask()
		if actual != expectedValues[i] {
			t.Errorf("FirstTask() = %d, expected %d", actual, expectedValues[i])
			fmt.Println("--- expected ---: ", expectedBoards[i])
			fmt.Println("---- actual ----: ", sol.motherboard.deducedSchema)
		}
	}
}

func TestSecondTask(t *testing.T) {
	t.Skip("part two not unlocked yet: run `make update-prompt` after solving part one")
	expected := -1 // placeholder: fill in with the example answer
	actual := NewSolution(provideTestLines(t, 7)).SecondTask()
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
