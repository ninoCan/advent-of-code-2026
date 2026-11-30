package main

import (
	"strings"
	"testing"
)

const page = `<html><body><main>
<article class="day-desc"><h2>--- Day 1: Test ---</h2>
<p>Hello <em>world</em>, see <a href="/2026/about">this</a> and <code>x</code>.</p>
<pre><code>L68
R30
</code></pre>
<ul><li>one</li><li>two</li></ul>
</article>
<p>Your puzzle answer was <code>42</code>.</p>
<article class="day-desc"><h2 id="part2">--- Part Two ---</h2><p>More.</p></article>
</main></body></html>`

func TestToMarkdown(t *testing.T) {
	md, err := toMarkdown([]byte(page), "https://adventofcode.com/2026/day/1")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# Day 1: Test\n",
		"Hello **world**, see [this](https://adventofcode.com/2026/about) and `x`.",
		"```\nL68\nR30\n```",
		"- one\n- two",
		"> Your puzzle answer was `42`.",
		"## Part Two\n\nMore.",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in:\n%s", want, md)
		}
	}
}
