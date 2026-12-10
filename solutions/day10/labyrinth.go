package main

import (
	"strings"
)

type Sprite = rune

type Labyrinth struct {
	lines               []string
	matrix              map[[2]int]Sprite
	dimensions          [2]int
	minimalInstructions []string
}

func (l Labyrinth) String() string { return strings.Join(l.lines, "\n") }
