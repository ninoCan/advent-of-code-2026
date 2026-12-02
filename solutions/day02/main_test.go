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

func TestSecondTaskRearranges(t *testing.T) {
	expected := []string{"rrbbyy", "rvvvbg"}
	programs := []string{"rybryb", "vrvbvg"}
	for i, program := range programs {
		actual := NewSolution([]string{}).SecondTask(program)
		if actual != expected[i] {
			t.Errorf("SecondTask() = %s, expected %s", actual, expected[i])
		}
	}
}

func TestSecondTaskEndToEnd(t *testing.T) {
	expected := []int{32, 33, 55, 103}
	programs := []string{"rybryb", "vrvbvg", "groovyyoyo", "roygbvroygbvroygbv"}
	for i, program := range programs {
		actual := NewSolution([]string{NewSolution([]string{}).SecondTask(program)}).FirstTask()
		if actual != expected[i] {
			t.Errorf("FirstTask() = %d, expected %d", actual, expected[i])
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
		e2e := NewSolution([]string{s.SecondTask(lines[0])})
		e2e.FirstTask()
	}
}
