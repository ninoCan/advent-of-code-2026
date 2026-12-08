// Advent of Code 2026 - Day 7
// https://adventofcode.com/2026/day/7
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"sync"

	"github.com/ninoCan/advent-of-code-2026/utils/aoc"
	"github.com/ninoCan/advent-of-code-2026/utils/fn"
)

type Solution struct {
	lines      []string
	directives []Directive
	objects    map[string]Location
	mutex      sync.RWMutex
}

func NewSolution(lines []string) *Solution {
	s := &Solution{
		lines:      lines,
		directives: []Directive{},
		objects:    map[string]Location{},
		mutex:      sync.RWMutex{},
	}
	for _, line := range s.lines {
		s.directives = append(s.directives, new(Directive).FromString(line))
	}
	return s
}

func (s *Solution) FirstTask() string {
	const target string = "SHOVEL"
	atFilter := func(d Directive) bool { return d.instruction == At }
	for _, at := range fn.Filter(s.directives, atFilter) {
		s.objects[at.label] = *at.position
	}
	s.objects = s.ResolveDirectives(s.objects, target)
	return s.objects[target].String()
}

func (s *Solution) ResolveDirectives(objects map[string]Location, target string) map[string]Location {
	filter := func(i Instruction) func(d Directive) bool {
		return func(d Directive) bool {
			_, isKnown := objects[d.label]
			return d.instruction == i && !isKnown
		}
	}
	for {
		if _, found := objects[target]; found {
			break
		}

		for _, from := range fn.Filter(s.directives, filter(From)) {
			anchor, isKnown := objects[from.references[0]]
			if isKnown {
				objects[from.label] = anchor.Add(*from.position)
			}
		}

		for _, between := range fn.Filter(s.directives, filter(Between)) {
			anchor1, isKnown1 := objects[between.references[0]]
			anchor2, isKnown2 := objects[between.references[1]]
			if isKnown1 && isKnown2 {
				objects[between.label] = baricenter(anchor1, anchor2)
			}
		}
	}
	return objects
}

func (s *Solution) SecondTask() string {
	const target string = "X"

	objects := make(map[string]Location)

	rules := append([]Directive(nil), s.directives...)
	rules = append(rules, deriveRules(s.directives)...)
	if !propagate(objects, s.directives, target) {
		if !propagate(objects, rules, target) {
		}
	}
	// PrintReport(rules, objects)
	return objects[target].String()
}

func propagate(objects map[string]Location, rules []Directive, target string) bool {
	for i := 0; true; i++ {
		if _, found := objects[target]; found {
			return true
		}

		changed := false
		for _, rule := range rules {
			if applyDirective(objects, rule) {
				changed = true
			}
		}
		aoc.PrintProgress(i, len(objects), len(rules))
		if !changed {
			return false
		}
	}
	return false
}

func applyDirective(objects map[string]Location, d Directive) bool {
	put := func(label string, location Location) bool {
		if _, exists := objects[label]; exists {
			return false
		}
		objects[label] = location
		return true
	}

	current, currentKnown := objects[d.label]

	switch d.instruction {
	case At:
		return put(d.label, *d.position)

	case From:
		ref := d.references[0]
		anchor, anchorKnown := objects[ref]
		if anchorKnown && !currentKnown {
			return put(d.label, anchor.Add(*d.position))
		}
		if currentKnown && !anchorKnown {
			delta := *d.position
			return put(ref, current.Add(Location{X: -delta.X, Y: -delta.Y}))
		}

	case Between:
		left, right := d.references[0], d.references[1]
		a, aKnown := objects[left]
		b, bKnown := objects[right]

		switch {
		case aKnown && bKnown && !currentKnown:
			return put(d.label, baricenter(a, b))
		// case currentKnown && !aKnown && bKnown:
		case currentKnown && !aKnown:
			return put(left, antipodal(current, b))
		// case currentKnown && aKnown && !bKnown:
		case currentKnown && !bKnown:
			return put(right, antipodal(current, a))
		}
	}
	return false
}

func deriveRules(rules []Directive) []Directive {
	byLabel := make(map[string][]Directive)
	for _, d := range rules {
		switch d.instruction {
		case At, From, Between:
			byLabel[d.label] = append(byLabel[d.label], d)
		}
	}

	var derived []Directive
	for _, group := range byLabel {
		for i, left := range group {
			for _, right := range group[i+1:] {
				if d, ok := combinePair(left, right); ok {
					derived = append(derived, d)
				}
			}
		}
	}
	return derived
}

func combinePair(left, right Directive) (Directive, bool) {
	// Normalize mixed pairs so each combination only needs one case.
	if right.instruction == At ||
		(left.instruction == Between && right.instruction == From) {
		left, right = right, left
	}

	from := func(label, anchor string, delta Location) (Directive, bool) {
		if label == anchor {
			return Directive{}, false
		}
		return NewDirective(label, From, &delta, []string{anchor}), true
	}

	switch {
	case left.instruction == At && right.instruction == From:
		// M = position; M = A + delta  =>  A = position - delta.
		p, delta := *left.position, *right.position
		anchor := Location{X: p.X - delta.X, Y: p.Y - delta.Y}
		return NewDirective(right.references[0], At, &anchor, nil), true

	case left.instruction == From && right.instruction == From:
		// M = A + da; M = B + db  =>  B = A + (da - db).
		da, db := *left.position, *right.position
		return from(right.references[0], left.references[0],
			Location{X: da.X - db.X, Y: da.Y - db.Y})

	case left.instruction == From && right.instruction == Between:
		// M = A + delta; 2*M = A + B  =>  B = A + 2*delta.
		anchor, delta := left.references[0], *left.position
		for i, ref := range right.references {
			if ref == anchor {
				return from(right.references[1-i], anchor,
					Location{X: 2 * delta.X, Y: 2 * delta.Y})
			}
		}

	case left.instruction == Between && right.instruction == Between:
		// 2*M = A + B = A + C  =>  B = C.
		for i, a := range left.references {
			for j, b := range right.references {
				if a == b {
					return from(right.references[1-j], left.references[1-i], Location{})
				}
			}
		}
	}

	return Directive{}, false
}

func main() {
	debug := flag.Bool("debug", false, "show debug logs")
	flag.Parse()

	if *debug {
		slog.SetDefault(slog.New(slog.NewTextHandler(
			os.Stderr,
			&slog.HandlerOptions{Level: slog.LevelDebug},
		)))
	}

	solution := NewSolution(aoc.MustReadInput())
	fmt.Println("The first answer is", solution.FirstTask())
	fmt.Println("The second answer is", solution.SecondTask())
}
