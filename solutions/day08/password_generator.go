package main

import "slices"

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
	return tape[p.pivot - 1 : p.pivot+p.lenght - 1]
}

func (p *PasswordGenerator) Scramble(base string, step int) string {
	cipher := []rune(base[step : 2*step+1])
	slices.Reverse(cipher)
	return string(cipher)
}
