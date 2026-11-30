package main

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var (
	dashes     = regexp.MustCompile(`^-+\s*|\s*-+$`)
	multiBlank = regexp.MustCompile(`\n{3,}`)
)

// toMarkdown converts the <main> section of an AoC puzzle page into GitHub
// flavoured markdown: puzzle descriptions plus the "Your puzzle answer was"
// paragraphs. Example inputs (<pre><code>) become ``` fenced blocks, which
// is what aoc.Example relies on.
func toMarkdown(page []byte, url string) (string, error) {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return "", err
	}
	main := find(doc, func(n *html.Node) bool { return n.DataAtom == atom.Main })
	if main == nil {
		return "", errors.New("no <main> element in puzzle page")
	}

	var sb strings.Builder
	for c := main.FirstChild; c != nil; c = c.NextSibling {
		switch {
		case c.DataAtom == atom.Article && hasClass(c, "day-desc"):
			block(&sb, c)
		case c.DataAtom == atom.P && strings.Contains(text(c), "Your puzzle answer was"):
			sb.WriteString("> " + strings.TrimSpace(inline(c)) + "\n\n")
		}
	}
	if sb.Len() == 0 {
		return "", errors.New("no puzzle description found (is the day unlocked?)")
	}
	out := multiBlank.ReplaceAllString(sb.String(), "\n\n")
	return strings.TrimSpace(out) + fmt.Sprintf("\n\n---\nSource: <%s>\n", url), nil
}

func block(sb *strings.Builder, n *html.Node) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch c.DataAtom {
		case atom.H2:
			title := dashes.ReplaceAllString(strings.TrimSpace(text(c)), "")
			level := "#"
			if attr(c, "id") == "part2" {
				level = "##"
			}
			sb.WriteString("\n" + level + " " + title + "\n\n")
		case atom.P:
			sb.WriteString(strings.TrimSpace(inline(c)) + "\n\n")
		case atom.Pre:
			code := text(c)
			if !strings.HasSuffix(code, "\n") {
				code += "\n"
			}
			sb.WriteString("```\n" + code + "```\n\n")
		case atom.Ul, atom.Ol:
			for i, li := 1, c.FirstChild; li != nil; li = li.NextSibling {
				if li.DataAtom != atom.Li {
					continue
				}
				bullet := "- "
				if c.DataAtom == atom.Ol {
					bullet = fmt.Sprintf("%d. ", i)
					i++
				}
				sb.WriteString(bullet + strings.TrimSpace(inline(li)) + "\n")
			}
			sb.WriteString("\n")
		default:
			if c.Type == html.ElementNode {
				block(sb, c)
			}
		}
	}
}

func inline(n *html.Node) string {
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch {
		case c.Type == html.TextNode:
			sb.WriteString(strings.ReplaceAll(c.Data, "\n", " "))
		case c.DataAtom == atom.Code:
			sb.WriteString("`" + text(c) + "`")
		case c.DataAtom == atom.Em:
			sb.WriteString("**" + inline(c) + "**")
		case c.DataAtom == atom.A:
			href := attr(c, "href")
			if strings.HasPrefix(href, "/") {
				href = "https://adventofcode.com" + href
			}
			sb.WriteString("[" + inline(c) + "](" + href + ")")
		case c.Type == html.ElementNode:
			sb.WriteString(inline(c))
		}
	}
	return sb.String()
}

func text(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		sb.WriteString(text(c))
	}
	return sb.String()
}

func find(n *html.Node, match func(*html.Node) bool) *html.Node {
	if match(n) {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if f := find(c, match); f != nil {
			return f
		}
	}
	return nil
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasClass(n *html.Node, class string) bool {
	return strings.Contains(" "+attr(n, "class")+" ", " "+class+" ")
}
