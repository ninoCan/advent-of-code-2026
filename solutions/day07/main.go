// Advent of Code 2026 - Day 7
// https://adventofcode.com/2026/day/7
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"slices"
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
	polyDirectives := map[string][]Action{}
	s.objects = map[string]Location{}

	for _, line := range s.lines {
		d := new(Directive).FromString(line)
		d.Insert(polyDirectives)
	}
	for label, actions := range polyDirectives {
		_, found := s.objects[label]
		if len(actions) > 1 && !found {
			s.directives = s.CombineOperators(actions, s.directives)
		} else if !found {
			s.directives = append(s.directives, actions[0].ToDirective(label))
		}
	}

	atFilter := func(d Directive) bool { return d.instruction == At }
	for _, at := range fn.Filter(s.directives, atFilter) {
		s.objects[at.label] = *at.position
	}
	return s.ResolveDirectivesParallelized(s.objects, target)[target].String()
}

func (s *Solution) ResolveDirectivesParallelized(objects map[string]Location, target string) map[string]Location {
	filter := func(i Instruction) func(d Directive) bool {
		return func(d Directive) bool {
			return d.instruction == i
		}
	}
	froms := fn.Filter(s.directives, filter(From))
	betweens := fn.Filter(s.directives, filter(Between))
	cycle, known := 0, 0
	for {
		// aoc.PrintProgress(cycle, len(objects), len(s.lines))
		if _, found := objects[target]; found || known == len(objects) {
			break
		} else {
			known = len(objects)
		}

		var wg sync.WaitGroup
		for _, from := range froms {
			wg.Go(func() { s.UpdateFrom(objects, from) })
		}

		for _, between := range betweens {
			wg.Go(func() { s.UpdateBetween(objects, between) })
		}
		wg.Wait()
		cycle++
	}
	if _, found := objects[target]; !found {
		multipleActions := IdentifyLeftOvers(s.lines, s.objects)
		fmt.Println(len(multipleActions))
		objects = s.Reconcile(objects, multipleActions, target)
	}
	fmt.Printf("\n")
	return objects
}

func (s *Solution) Reconcile(objects map[string]Location, unknown map[string][]Action, target string) map[string]Location {
	filter := func(i Instruction) func(d Directive) bool {
		return func(d Directive) bool {
			return d.instruction == i
		}
	}
	cycle, known := 0, 0
	for {
		// aoc.PrintProgress(cycle, known, len(objects))
		if known == len(objects) {
			break
		} else {
			known = len(objects)
		}
		keys := slices.Collect(maps.Keys(unknown))
		toReprocess := []Directive{}

		for _, label := range keys {
			actions := unknown[label]
			_, found := objects[label]
			if len(actions) > 1 && !found {
				toReprocess = s.CombineOperators(actions, toReprocess)
			} else if !found {
				toReprocess = append(toReprocess, actions[0].ToDirective(label))
			}
		}

		var wg sync.WaitGroup
		for _, from := range fn.Filter(toReprocess, filter(From)) {
			wg.Go(func() { s.UpdateFrom(objects, from) })
		}

		for _, between := range fn.Filter(toReprocess, filter(Between)) {
			wg.Go(func() { s.UpdateBetween(objects, between) })
		}
		wg.Wait()
		cycle++
	}
	return objects
}

func (s *Solution) CombineOperators(actions []Action, toReprocess []Directive) []Directive {
	for i := 0; i < len(actions)-1; i++ {
		for j := i + 1; i+j < len(actions); j++ {
			left, right := actions[i], actions[j]
			if left.instruction == Between && right.instruction == Between {
				res := BetweenBetween(left, right)
				if len(res) == 1 {
					toReprocess = append(toReprocess, res[0])
				}
			} else if left.instruction == Between && right.instruction == From {
				res := FromBetween(right, left)
				if len(res) == 1 {
					toReprocess = append(toReprocess, res[0])
				}
			} else if left.instruction == From && right.instruction == Between {
				res := FromBetween(left, right)
				if len(res) == 1 {
					toReprocess = append(toReprocess, res[0])
				}
			} else if left.instruction == From && right.instruction == From {
				res := FromFrom(left, right)
				if len(res) == 1 {
					toReprocess = append(toReprocess, res[0])
				}
			} else if left.instruction == At && right.instruction == From {
				res := AtFrom(left.ToDirective(""), right.ToDirective(""))
				if len(res) == 1 {
					toReprocess = append(toReprocess, res[0])
				}
			} else if left.instruction == From && right.instruction == At {
				res := AtFrom(right.ToDirective(""), left.ToDirective(""))
				if len(res) == 1 {
					toReprocess = append(toReprocess, res[0])
				}
			} else if left.instruction == Between && right.instruction == At {
				res := AtBetween(right.ToDirective(""), left.ToDirective(""))
				if len(res) == 1 {
					toReprocess = append(toReprocess, res[0])
				}
			} else if left.instruction == At && right.instruction == Between {
				res := AtBetween(left.ToDirective(""), right.ToDirective(""))
				if len(res) == 1 {
					toReprocess = append(toReprocess, res[0])
				}
			} else if left.instruction == At && right.instruction == At {
				AtAt(left.ToDirective(""), right.ToDirective(""))
			}
		}
	}
	return toReprocess
}

func (s *Solution) UpdateBetween(objects map[string]Location, between Directive) {
	s.mutex.RLock()
	anchor1, isKnown1 := objects[between.references[0]]
	anchor2, isKnown2 := objects[between.references[1]]
	current, isKnown3 := objects[between.label]
	s.mutex.RUnlock()
	if isKnown1 && isKnown2 && !isKnown3 {
		location := baricenter(anchor1, anchor2)
		s.mutex.Lock()
		objects[between.label] = location
		s.mutex.Unlock()
	}
	if !isKnown1 && isKnown3 {
		location := antipodal(current, anchor2)
		s.mutex.Lock()
		objects[between.references[0]] = location
		s.mutex.Unlock()
	}
	if !isKnown2 && isKnown3 {
		location := antipodal(current, anchor1)
		s.mutex.Lock()
		objects[between.references[1]] = location
		s.mutex.Unlock()
	}
}

func (s *Solution) UpdateFrom(objects map[string]Location, from Directive) {
	anchorLabel := from.references[0]
	s.mutex.RLock()
	anchor, isKnown := objects[anchorLabel]
	current, isKnown2 := objects[from.label]
	s.mutex.RUnlock()
	if isKnown {
		new_location := anchor.Add(*from.position)
		s.mutex.Lock()
		objects[from.label] = new_location
		s.mutex.Unlock()
	}
	if isKnown2 {
		delta := *from.position
		new_location := current.Add(Location{-delta.X, -delta.Y})
		s.mutex.Lock()
		objects[anchorLabel] = new_location
		s.mutex.Unlock()
	}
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
