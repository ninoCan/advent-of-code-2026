package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/ninoCan/advent-of-code-2026/utils/fn"
	"github.com/ninoCan/advent-of-code-2026/utils/parse"
)

type Accumulator struct {
	initialValue int
	currentValue int
	locationIDs LocationIDs
}

var (
	conditional = regexp.MustCompile(`if acc ([><]) (-?\d+)`)
	adder       = regexp.MustCompile(`acc = acc \+ (-?\d+)`)
	subber      = regexp.MustCompile(`acc = (-?\d+) - acc`)
	REGEXPS     = [3]*regexp.Regexp{conditional, adder, subber}
)

type Constraint = rune

const (
	LessThan Constraint = '<'
	MoreThan Constraint = '>'
)

func NewAccumulator(initialValue int) *Accumulator {
	return &Accumulator{initialValue, initialValue, []int{}}
}

func (a *Accumulator) Evaluate(expression string) int {
	if !a.ShouldEvaluate(expression) {
		return a.currentValue
	}
	if match := adder.FindStringSubmatch(expression); len(match) > 0 {
		a.currentValue += parse.MustAtoi(match[1])
	}
	if match := subber.FindStringSubmatch(expression); len(match) > 0 {
		a.currentValue = parse.MustAtoi(match[1]) - a.currentValue
	}
	return a.currentValue
}

func (a *Accumulator) ShouldEvaluate(expression string) bool {
	if match := conditional.FindStringSubmatch(expression); len(match) > 0 {
		constraint := Constraint(match[1][0])
		comparator := parse.MustAtoi(match[2])
		switch constraint {
		case LessThan:
			return a.currentValue < comparator
		case MoreThan:
			return a.currentValue > comparator
		}
	}
	return true
}

type LocationIDs []int
func (l LocationIDs) String() string {
	f := func(i int) string { return fmt.Sprintf("%d", i) }
	sort.Ints(l)
	return strings.Join(fn.Map(l, f), ", ")
}

func Evaluate(current int, expression string) int {
	if ShouldEvaluate(current,expression) {
		return current
	}
	if match := adder.FindStringSubmatch(expression); len(match) > 0 {
		current += parse.MustAtoi(match[1])
	}
	if match := subber.FindStringSubmatch(expression); len(match) > 0 {
		current= parse.MustAtoi(match[1]) - current
	}
	return current
}

func ShouldEvaluate(current int, expression string) bool {
	if match := conditional.FindStringSubmatch(expression); len(match) > 0 {
		constraint := Constraint(match[1][0])
		comparator := parse.MustAtoi(match[2])
		switch constraint {
		case LessThan:
			return current< comparator
		case MoreThan:
			return current > comparator
		}
	}
	return true
}
