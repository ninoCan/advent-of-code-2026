package main

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/parse"
	"gonum.org/v1/plot/plotter"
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
	for key, value := range expected {
		if actual[key] != value {
			t.Fatalf("ResolveDirectives() %s failed:\nexpected =%v\n  actual = %v", key, expected, actual)
		}
	}
}

// func TestPropagateCompletesAfterTargetIsKnown(t *testing.T) {
// 	rules := []Directive{
// 		NewDirective("X", At, &Location{X: 1, Y: 2}, nil),
// 		NewDirective("C", From, &Location{X: 1}, []string{"B"}),
// 		NewDirective("B", From, &Location{X: 1}, []string{"A"}),
// 		NewDirective("A", At, &Location{}, nil),
// 	}
// 	objects := map[string]Location{}

// 	propagate(objects, rules, countLocations(rules))

// 	expected := map[string]Location{
// 		"X": {X: 1, Y: 2},
// 		"A": {},
// 		"B": {X: 1},
// 		"C": {X: 2},
// 	}
// 	for label, location := range expected {
// 		if actual, ok := objects[label]; !ok || actual != location {
// 			t.Errorf("location %s = %v, %t; want %v", label, actual, ok, location)
// 		}
// 	}
// }

func TestSecondTask(t *testing.T) {
	notExpected := "0,0"
	xMin, xMax, yMin, yMax := 16000, 21000, 10000, 16000
	lines, err := aoc.ReadLines(aoc.InputFile)
	if err != nil {
		t.Fatal(err)
	}
	sol := NewSolution(lines)
	_ = sol.FirstTask()
	actual := sol.SecondTask()
	coords := strings.Split(actual, ",")
	actualX, actualY := parse.MustAtoi(coords[0]), parse.MustAtoi(coords[1])
	failConditions := (actual == notExpected) ||
		!(xMin <= actualX && actualX <= xMax) || !(yMin <= actualY && actualY <= yMax)
	if failConditions {
		t.Errorf("SecondTask() = %s is not a valid coordinate", actual)
		PlotKnowData(t, sol.objects)
	}
}

func PlotKnowData(t *testing.T, objects map[string]Location) {
	points := make(plotter.XYs, len(objects))
	for idx, location := range slices.Collect(maps.Values(objects)) {
		points[idx] = plotter.XY{X: float64(location.X), Y: float64(location.Y)}
	}
	aoc.Scatterplot(points)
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
