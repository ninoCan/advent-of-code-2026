package main

import (
	"math"
	"slices"
)

type PasswordGenerator struct {
	seed   string
	pivot  int
	lenght int
}

func (p *PasswordGenerator) Generate() string {
	minLen := p.pivot + p.lenght
	tape := p.seed

	for i := 0; len(tape) < minLen; i++ {
		tape += p.Scramble(tape, i)
	}
	return tape[p.pivot-1 : p.pivot+p.lenght-1]
}

func (p *PasswordGenerator) Scramble(base string, step int) string {
	cipher := []rune(base[step : 2*step+1])
	slices.Reverse(cipher)
	return string(cipher)
}

func (p *PasswordGenerator) GeneratingFunction(index int) int {
	reducedIndex := index
	modulo := len(p.seed)
	for reducedIndex >= modulo {
		reducedIndex = p.findPreviousIndex(reducedIndex)
	}
	return reducedIndex
}

func (p *PasswordGenerator) findPreviousIndex(index int) int {
	modulo := len(p.seed)
	stepsToGenerate := int(math.Floor((1 + math.Sqrt(1+8*(float64(index-modulo)))) / 2))
	currentBlocFisrtIndex := (stepsToGenerate)*(stepsToGenerate-1)/2 + modulo
	relativeBlockPosition := index - currentBlocFisrtIndex
	sourceBlockLastIndex := 2*(stepsToGenerate - 1)
	return sourceBlockLastIndex - relativeBlockPosition
}
