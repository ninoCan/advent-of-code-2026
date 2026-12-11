package main

import (
	"os"
	"testing"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/fn"
)

func provideTestLines(t testing.TB) []string {
	t.Helper()
	return aoc.MustExample(t, 0)
}

func TestFirstTask(t *testing.T) {
	expected := 48384
	actual := NewSolution(provideTestLines(t)).FirstTask()
	if actual != expected {
		t.Errorf("FirstTask() = %d, expected %d", actual, expected)
	}
}

func TestMininalInstructions(t *testing.T) {
	expectedTotalInstructions := []int{28, 36, 48}
	underTest := NewSolution(provideTestLines(t))
	_ = underTest.FirstTask()
	for i, expected := range expectedTotalInstructions {
		_len := func(x string) int {return len(x)} 
	 	actualLabyrintInstructionLengths := fn.Map(underTest.labyrinths[i].minimalInstructions, _len)
		actual := fn.Sum(actualLabyrintInstructionLengths)	
		if actual != expected {
			t.Errorf("Labyrinth %d total fails: %d, expected %d", i, actual, expected)
		}
	}
}


func TestFirstLabyrinthMinimalInstructions(t *testing.T) {
	expectedPaths := [3]string{"DDDDRRRR", "RRRRDDDD", "DDDDRRUURRDD"}
	underTest := NewSolution(provideTestLines(t))
	_ = underTest.FirstTask()
	actual := underTest.labyrinths[0].minimalInstructions
	for i, expected := range expectedPaths {
		if actual[i] != expected {
			t.Errorf("FirstTask() = %s, expected %s", actual, expected)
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
