package main

import (
	"fmt"
	"log/slog"
	"regexp"

	"github.com/ninoCan/advent-of-code-2026/utils/parse"
)

type Instruction rune

type Directive struct {
	label       string
	instruction Instruction
	position    *Location
	references  []string
}

type Action struct {
	instruction Instruction
	position    *Location
	references  []string
}

func NewAction(instruction Instruction, position *Location, references []string) Action {
	return Action{instruction: instruction, position: position, references: references}
}
func (a Action) String() string {
	return fmt.Sprintf("{%c, %v, %v}", a.instruction, a.position, a.references)
}
func (a Action) ToDirective(label string) Directive {
	return *new(Directive{label, a.instruction, a.position, a.references})
}

const (
	At      Instruction = '@'
	Between Instruction = '|'
	From    Instruction = '+'
)

var (
	reAt      = regexp.MustCompile(`^(\S+) is at (\d+),(\d+)`)
	reBetween = regexp.MustCompile(`^(\S+) is between (\S+) and (\S+)`)
	reFrom    = regexp.MustCompile(`^(\S+) is \+?(\-?\d+),\+?(\-?\d+) from (\S+)`)
)

func NewDirective(label string, instruction Instruction, position *Location, references []string) Directive {
	return Directive{label: label, instruction: instruction, position: position, references: references}
}

func (d Directive) FromString(line string) Directive {
	switch {
	case reAt.MatchString(line):
		match := MustMatch(line, reAt)
		d = NewDirective(match[1], At, &Location{X: parse.MustAtoi(match[2]), Y: parse.MustAtoi(match[3])}, []string{})
	case reBetween.MatchString(line):
		match := MustMatch(line, reBetween)
		d = NewDirective(match[1], Between, nil, []string{match[2], match[3]})
	case reFrom.MatchString(line):
		match := MustMatch(line, reFrom)
		delta := Location{X: parse.MustAtoi(match[2]), Y: parse.MustAtoi(match[3])}
		d = NewDirective(match[1], From, &delta, []string{match[4]})
	default:
		slog.Debug("Skipping line: ", "line", line)
	}
	return d
}

func (d Directive) Insert(in map[string][]Action) map[string][]Action {
	a := NewAction(d.instruction, d.position, d.references)
	in[d.label] = append(in[d.label], a)
	return in
}

func MustMatch(line string, re *regexp.Regexp) []string {
	match := re.FindStringSubmatch(line)
	if match == nil {
		panic(fmt.Sprintf("Line `%s` not matched: %v", line, re))
	}
	return match
}

func IdentifyLeftOvers(lines []string, objects map[string]Location) map[string][]Action {
	known := []string{}
	unknown := []string{}
	polyDirectives := map[string][]Action{}
	for _, line := range lines {
		match := regexp.MustCompile(`^(\S*) is`).FindStringSubmatch(line)
		if match == nil {
			slog.Debug("Skipping line", "line", line)
			continue
		}
		label := match[1]
		if _, found := objects[label]; !found {
			unknown = append(unknown, label)
			d := Directive{}.FromString(line)
			a := NewAction(d.instruction, d.position, d.references)
			for _, ref := range d.references {
				if _, found := objects[ref]; found {
					known = append(known, ref)
				}
			}
			if _, known := polyDirectives[label]; !known {
				polyDirectives[label] = []Action{a}
			} else {
				polyDirectives[label] = append(polyDirectives[label], a)
			}
		}
	}
	if len(known) == 0 {
		slog.Error("These are truly detached objects: ", "detached objects", unknown)
	} else {
		slog.Debug("You are a wizard, Harry!!!\n", "known objects", known)
	}
	return polyDirectives
}

func FromBetween(l, r Action) []Directive {
	delta := l.position
	newDelta := Location{X: delta.X * 2, Y: delta.Y * 2}
	switch l.references[0] {
	case r.references[0]:
		return []Directive{
			NewDirective(r.references[0], From, &newDelta, []string{r.references[1]}),
		}
	case r.references[1]:
		return []Directive{
			NewDirective(r.references[1], From, &newDelta, []string{r.references[0]}),
		}
	}
	return []Directive{}
}

func FromFrom(l, r Action) []Directive {
	deltaL := l.position
	deltaR := r.position
	if deltaL.X == deltaR.X && deltaL.Y == deltaR.Y {

		return []Directive{
			NewDirective(l.references[0], From, new(Location{}), []string{r.references[0]}),
		}
	}
	return []Directive{}
}

func BetweenBetween(l, r Action) []Directive {
	if l.references[0] == r.references[0] {
		return []Directive{
			NewDirective(l.references[1], From, new(Location{}), []string{r.references[1]}),
		}
	} else if l.references[0] == r.references[1] {
		return []Directive{
			NewDirective(l.references[1], From, new(Location{}), []string{r.references[0]}),
		}
	} else if l.references[1] == r.references[0] {
		return []Directive{
			NewDirective(l.references[0], From, new(Location{}), []string{r.references[1]}),
		}
	} else if l.references[1] == r.references[1] {
		return []Directive{
			NewDirective(l.references[0], From, new(Location{}), []string{r.references[0]}),
		}
	}
	return []Directive{}
}

func AtAt(l, r Directive) {
	left, right := l.position, r.position
	if left.X == right.X && left.Y == right.Y {
		panic("This cannot be untangle")
	}
}

func AtFrom(l, r Directive) []Directive {
	delta := l.position
	newDelta := Location{X: -delta.X, Y: -delta.Y}
	return []Directive{
		NewDirective(r.references[0], At, &newDelta, []string{}),
	}
}

func AtBetween(l, r Directive) []Directive {
	delta := l.position
	new_delta := Location{X: 2 * delta.X, Y: 2 * delta.Y}
	return []Directive{
		NewDirective(r.references[0], From, &new_delta, []string{r.references[1]}),
	}
}

func (d Directive) String() string {
	switch d.instruction {
	case At:
		return fmt.Sprintf("%s is at %d,%d", d.label, d.position.X, d.position.Y)
	case Between:
		return fmt.Sprintf("%s is between %s and %s", d.label, d.references[0], d.references[1])
	case From:
		return fmt.Sprintf("%s is from %s by %d,%d", d.label, d.references[0], d.position.X, d.position.Y)
	default:
		panic(fmt.Sprintf("Unknown directive: %v", d.instruction))
	}
}

func PrintReport(rules []Directive, objects map[string]Location) {
	rulesAsLines := []string{}
	fmt.Println("-------")
	for _, rule := range rules {
		ruleString := rule.String()
		fmt.Println(ruleString)
		rulesAsLines = append(rulesAsLines, ruleString)
	}
	fmt.Println("------")
	for label, loc := range objects {
		fmt.Println(label, loc)
	}
	fmt.Println("------")
	for label, actions := range IdentifyLeftOvers(rulesAsLines, objects) {
		fmt.Println(label, actions)
	}
	fmt.Println("------")
}