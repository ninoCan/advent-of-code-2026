// Package parse contains small helpers to turn puzzle text into data.
package parse

import (
	"regexp"
	"strconv"
	"strings"
)

var naturalsRe = regexp.MustCompile(`\d+`)
var intRe = regexp.MustCompile(`-?\d+`)

// Ints extracts every (possibly negative) integer found in s.
func Ints(s string) []int {
	matches := intRe.FindAllString(s, -1)
	out := make([]int, len(matches))
	for i, m := range matches {
		out[i] = MustAtoi(m)
	}
	return out
}

// Ints extracts every positive integer found in s.
func Naturals(s string) []int {
	matches := naturalsRe.FindAllString(s, -1)
	out := make([]int, len(matches))
	for i, m := range matches {
		out[i] = MustAtoi(m)
	}
	return out
}

// MustAtoi converts s to int, panicking on malformed input.
func MustAtoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}

// Blocks splits lines into groups separated by blank lines.
func Blocks(lines []string) [][]string {
	var (
		blocks  [][]string
		current []string
	)
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			if current != nil {
				blocks = append(blocks, current)
				current = nil
			}
			continue
		}
		current = append(current, line)
	}
	if current != nil {
		blocks = append(blocks, current)
	}
	return blocks
}

// All applies rule to every line (Go counterpart of the 2025 parse_all).
func All[T any](lines []string, rule func(string) T) []T {
	out := make([]T, len(lines))
	for i, l := range lines {
		out[i] = rule(l)
	}
	return out
}

// Submatches returns the capture groups of re for every line, skipping
// lines that do not match.
func Submatches(lines []string, re *regexp.Regexp) [][]string {
	var out [][]string
	for _, l := range lines {
		if m := re.FindStringSubmatch(l); m != nil {
			out = append(out, m[1:])
		}
	}
	return out
}

// Digits returns the decimal digits of s as ints, ignoring other runes.
func Digits(s string) []int {
	out := make([]int, 0, len(s))
	for _, r := range s {
		if r >= '0' && r <= '9' {
			out = append(out, int(r-'0'))
		}
	}
	return out
}
