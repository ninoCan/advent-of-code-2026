package main

import (
	"maps"
	"slices"
	"strings"
)

type TrieNode struct {
	label      string
	value      int
	children   map[string]*TrieNode
	isTerminal bool
}

type ButtonTrie struct {
	root   *TrieNode
	values map[int][]string
}

func NewButtonTrie() *ButtonTrie {
	root_label := "(no buttons pushed)"
	return new(ButtonTrie{
		new(TrieNode{root_label, 0, make(map[string]*TrieNode), true}),
		map[int][]string{0: {}},
	})
}

func (t *ButtonTrie) Walk(buttons []string) *TrieNode {
	current := t.root
	for _, button := range buttons {
		if _, ok := current.children[button]; ok {
			current = current.children[button]
			continue
		}
		return nil	
	}
	return current
}

func (t *ButtonTrie) PressSequence(buttons []string) *ButtonTrie {
	index := len(buttons) -1
	current := t.Walk(buttons[:index])
	if current == nil {
		return t
	}

	button := buttons[index]
	if _, ok := current.children[button]; !ok {
		result := Excecute(current.value, button)
		if result > 9999 {
			return t
		}
		_, found := t.values[result]
		if !found {
			t.values[result] = append(t.values[result], buttons...)
			label := strings.Builder{}
			if current == t.root {
				label.WriteString(button)
			} else {
				label.WriteString(current.label)
				label.WriteString(button)
			}
			current.children[button] = new(TrieNode{button, result, make(map[string]*TrieNode), true})
			current.isTerminal = false
		}
	}
	return t
}

func (t *ButtonTrie) PressAgain(button string, depth int) *ButtonTrie {
	buttonSequence := slices.Clone(slices.Collect(maps.Values(t.values)))
	for _, sequence := range buttonSequence {
		new := slices.Clone(sequence)
		new = append(new, button)
		if len(new) >= depth {
			t = t.PressSequence(new)
		}
	}
	depth += 1
	return t
}
