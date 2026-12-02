package main

import (
	"os"
	"testing"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

func provideTestLines(t testing.TB) []string {
	t.Helper()
	return []string{"roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"}
}

func TestFirstTask(t *testing.T) {
	expected := []int{16, 11, 30, 35}
	programs := []string{"obbvb", "roygbv", "vbgyor", "vvvvvv"}
	for i, program := range programs {
		actual := NewSolution([]string{program}).FirstTask()
		if actual != expected[i] {
			t.Errorf("FirstTask() = %d, expected %d", actual, expected[i])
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
