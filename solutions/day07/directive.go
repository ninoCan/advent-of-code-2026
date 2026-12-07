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
		slog.Debug("Skipping line: ", line)
	}
	return d
}

func MustMatch(line string, re *regexp.Regexp) []string {
	match := re.FindStringSubmatch(line)
	if match == nil {
		panic(fmt.Sprintf("Line `%s` not matched: %v", line, re))
	}
	return match
}

func IdentifyLeftOvers(lines []string, objects map[string]Location) {
	unknown := []string{}
	for _, line := range lines {
		match := regexp.MustCompile(`^(\S*) is`).FindStringSubmatch(line)
		if match == nil {
			slog.Debug("Skipping line: ", line)
			continue
		}
		if _, found := objects[match[1]]; !found {
			unknown = append(unknown, match[1])
		}
	}
	fmt.Println("Here's the values still unknown:\n", unknown)
}