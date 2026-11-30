// Command aoc scaffolds and fetches Advent of Code puzzles.
//
//	go run ./cmd/aoc <prompt|input|generate|all> [-day N] [-year YYYY] [-lang go|python] [-force]
//
// The session cookie is read from $AOC_SESSION or from the .session-cookie file.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const defaultYear = 2026

type config struct {
	year, day int
	force     bool
	language  string
}

func (c config) dir() string {
	return filepath.Join("solutions", fmt.Sprintf("day%02d", c.day))
}

func (c config) url() string {
	return fmt.Sprintf("https://adventofcode.com/%d/day/%d", c.year, c.day)
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: aoc <command> [-day N] [-year YYYY] [-lang go|python] [-force]

commands:
  prompt    fetch the puzzle page and save it as solutions/dayNN/README.md
  input     fetch the puzzle input into solutions/dayNN/input.txt
  generate  create Go (default) or Python solution and tests from templates/
  all       prompt + generate + input`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]

	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	now := time.Now()
	cfg := config{}
	fs.IntVar(&cfg.year, "year", defaultYear, "puzzle year")
	fs.IntVar(&cfg.day, "day", now.Day(), "puzzle day (defaults to today)")
	fs.BoolVar(&cfg.force, "force", false, "overwrite existing files")
	fs.StringVar(&cfg.language, "lang", "go", "solution language: go or python")
	_ = fs.Parse(os.Args[2:])

	if cfg.language != "go" && cfg.language != "python" {
		fail(fmt.Errorf("unsupported language %q: use go or python", cfg.language))
	}
	if cfg.day < 1 || cfg.day > 25 {
		fail(fmt.Errorf("invalid day %d", cfg.day))
	}
	if err := os.MkdirAll(cfg.dir(), 0o755); err != nil {
		fail(err)
	}

	var err error
	switch cmd {
	case "prompt":
		err = fetchPrompt(cfg)
	case "input":
		err = fetchInput(cfg)
	case "generate":
		err = generate(cfg)
	case "all":
		err = errors.Join(fetchPrompt(cfg), generate(cfg), fetchInput(cfg))
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "aoc:", err)
	os.Exit(1)
}

func sessionCookie() (string, error) {
	if s := strings.TrimSpace(os.Getenv("AOC_SESSION")); s != "" {
		return s, nil
	}
	b, err := os.ReadFile(".session-cookie")
	if err != nil {
		return "", errors.New("no session cookie: set AOC_SESSION or create .session-cookie")
	}
	s := strings.TrimSpace(string(b))
	s = strings.TrimPrefix(s, "session=")
	return s, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
