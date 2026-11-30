// Package aoc contains helpers to load puzzle inputs and README examples.
package aoc

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// InputFile is the conventional name of the puzzle input inside a day folder.
const InputFile = "input.txt"

// ReadLines reads a file and returns its lines without trailing newlines.
// A single trailing empty line (final newline of the file) is dropped.
func ReadLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024)
	for sc.Scan() {
		lines = append(lines, strings.TrimRight(sc.Text(), "\r"))
	}
	return lines, sc.Err()
}

// ReadFile returns the whole file content with the trailing newline trimmed.
func ReadFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}

// InputPath returns the path of the input file for the running solution.
// The first CLI argument, when present, overrides the default location,
// which is the input.txt sitting next to the caller's source file.
func InputPath() string {
	return inputPath(3)
}

func inputPath(skip int) string {
	if len(os.Args) > 1 {
		return os.Args[1]
	}
	// frames: 0=callerDir, 1=inputPath, 2=exported helper, 3=solution code
	return filepath.Join(callerDir(skip), InputFile)
}

// MustReadInput reads the input lines for the calling solution and panics on error.
func MustReadInput() []string {
	path := inputPath(3)
	lines, err := ReadLines(path)
	if err != nil {
		panic(fmt.Errorf("reading input %q (did you run `make input`?): %w", path, err))
	}
	return lines
}

// callerDir returns the directory of the source file `skip` frames up the stack.
func callerDir(skip int) string {
	_, file, _, ok := runtime.Caller(skip)
	if !ok {
		wd, _ := os.Getwd()
		return wd
	}
	return filepath.Dir(file)
}
