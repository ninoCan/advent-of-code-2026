package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Identify the tool as requested by https://www.reddit.com/r/adventofcode/wiki/faqs/automation
const userAgent = "github.com/ninoCan/advent-of-code-2026 by ninocangialosi@yahoo.it"

var client = &http.Client{Timeout: 30 * time.Second}

func get(url string, withSession bool) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	if withSession {
		session, err := sessionCookie()
		if err != nil {
			return nil, err
		}
		req.AddCookie(&http.Cookie{Name: "session", Value: session})
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return body, nil
}

// fetchPrompt downloads the puzzle page and stores it as markdown. When a
// session is available it is used, so part two shows up once unlocked.
func fetchPrompt(cfg config) error {
	dest := filepath.Join(cfg.dir(), "README.md")
	if exists(dest) && !cfg.force {
		fmt.Printf("%s already exists, use -force (or `make update-prompt`) to refresh\n", dest)
		return nil
	}
	_, sessionErr := sessionCookie()
	page, err := get(cfg.url(), sessionErr == nil)
	if err != nil {
		return err
	}
	md, err := toMarkdown(page, cfg.url())
	if err != nil {
		return err
	}
	if err := os.WriteFile(dest, []byte(md), 0o644); err != nil {
		return err
	}
	fmt.Printf("Saved prompt for day %d to %s\n", cfg.day, dest)
	return nil
}

// fetchInput downloads the personal input once (AoC asks to cache it).
func fetchInput(cfg config) error {
	dest := filepath.Join(cfg.dir(), "input.txt")
	if exists(dest) && !cfg.force {
		fmt.Printf("%s already exists, skipping download\n", dest)
		return nil
	}
	body, err := get(cfg.url()+"/input", true)
	if err != nil {
		return err
	}
	if err := os.WriteFile(dest, body, 0o644); err != nil {
		return err
	}
	fmt.Printf("Fetched input for day %d to %s\n", cfg.day, dest)
	return nil
}
