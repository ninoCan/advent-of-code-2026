package aoc

import (
	"fmt"
	"strings"
	"testing"
)

// ExampleBlocks returns every fenced code block (``` ... ```) found in a
// markdown file, each one as a slice of lines.
func ExampleBlocks(path string) ([][]string, error) {
	lines, err := ReadLines(path)
	if err != nil {
		return nil, err
	}
	var (
		blocks  [][]string
		current []string
		inside  bool
	)
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			if inside {
				blocks = append(blocks, current)
				current = nil
			}
			inside = !inside
			continue
		}
		if inside {
			current = append(current, line)
		}
	}
	return blocks, nil
}

// Example returns the index-th (0-based) fenced code block of a markdown file.
func Example(path string, index int) ([]string, error) {
	blocks, err := ExampleBlocks(path)
	if err != nil {
		return nil, err
	}
	if index < 0 || index >= len(blocks) {
		return nil, fmt.Errorf("%s has %d code blocks, requested index %d", path, len(blocks), index)
	}
	return blocks[index], nil
}

// MustExample is the test-friendly version of Example reading from ./README.md.
func MustExample(t testing.TB, index int) []string {
	t.Helper()
	lines, err := Example("README.md", index)
	if err != nil {
		t.Fatalf("loading example: %v", err)
	}
	return lines
}

// LinesRange returns lines [start, end) (1-based start, like an editor
// gutter) of a file. Handy when the example isn't in a code block.
func LinesRange(path string, start, end int) ([]string, error) {
	lines, err := ReadLines(path)
	if err != nil {
		return nil, err
	}
	if start < 1 || end > len(lines)+1 || start > end {
		return nil, fmt.Errorf("invalid range [%d, %d) for %d lines", start, end, len(lines))
	}
	return lines[start-1 : end-1], nil
}
