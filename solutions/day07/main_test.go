package main

import (
	"maps"
	"os"
	"testing"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
)

func provideTestLines(t testing.TB) []string {
	t.Helper()
	return aoc.MustExample(t, 0)
}

func TestFirstTask(t *testing.T) {
	expected := "10185,13797"
	actual := NewSolution(provideTestLines(t)).FirstTask()
	if actual != expected {
		t.Errorf("FirstTask() = %s, expected %s", actual, expected)
	}
}

func TestResolveDirectives(t *testing.T) {
	initial := map[string]Location{
		"A": NewLocation(10606, 13707),
		"E": NewLocation(10379, 13888),
		"F": NewLocation(9960, 13817),
	}
	expected := map[string]Location{
		"SHOVEL": NewLocation(10185, 13797),
		"B":      NewLocation(10623, 13546),
		"C":      NewLocation(10410, 13777),
		"D":      NewLocation(10501, 13717),
	}
	maps.Insert(expected, maps.All(initial))
	actual := NewSolution(provideTestLines(t)).ResolveDirectives(initial, "SHOVEL")
	for key, value := range expected{
		if actual[key] != value {
			t.Fatalf("ResolveDirectives() %s failed:\nexpected =%v\n  actual = %v", key, expected, actual)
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
