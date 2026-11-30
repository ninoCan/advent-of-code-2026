package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateLanguages(t *testing.T) {
	t.Chdir(t.TempDir())
	cfg := config{year: 2026, day: 7}
	if err := os.MkdirAll(cfg.dir(), 0o755); err != nil {
		t.Fatal(err)
	}

	for _, language := range []string{"go", "python"} {
		cfg.language = language
		if err := generate(cfg); err != nil {
			t.Fatal(err)
		}
		files := []string{"main.go", "main_test.go"}
		other := "main.py"
		if language == "python" {
			files = []string{"main.py", "test_main.py"}
			other = "main.go"
		}
		for _, name := range files {
			path := filepath.Join(cfg.dir(), name)
			contents, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(contents), "{{") {
				t.Errorf("unexpanded template in %s", path)
			}
		}
		if language == "go" && exists(filepath.Join(cfg.dir(), other)) {
			t.Fatal("Go generation also generated Python")
		}
	}

	path := filepath.Join(cfg.dir(), "main.py")
	if err := os.WriteFile(path, []byte("# my solution\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generate(cfg); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(path)
	if err != nil || string(contents) != "# my solution\n" {
		t.Fatal("existing Python solution was not preserved", err)
	}
	cfg.force = true
	if err := generate(cfg); err != nil {
		t.Fatal(err)
	}
	contents, err = os.ReadFile(path)
	if err != nil || !strings.Contains(string(contents), "Advent of Code 2026 - Day 7") {
		t.Fatal("forced generation did not render the Python template", err)
	}
}

func TestGenerateRejectsUnknownLanguage(t *testing.T) {
	if err := generate(config{language: "unknown"}); err == nil {
		t.Fatal("expected unsupported language error")
	}
}
