package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/ninoCan/advent-of-code-2026/utils/parse"
	"github.com/ninoCan/advent-of-code-2026/utils/set"
)

type FancyMicrowave struct {
	value   int
	buttons set.Set[string]
}

func NewFancyMicrowave(buttons set.Set[string]) *FancyMicrowave {
	return &FancyMicrowave{value: 0, buttons: buttons}
}

var (
	digitize = regexp.MustCompile(`^\[(\d)\]$`)
	multiply = regexp.MustCompile(`^\[\*(\d)\]$`)
	divide   = regexp.MustCompile(`^\[/(\d)\]$`)
	change   = regexp.MustCompile(`^\[(\d)->(\d)\]$`)
	oct      = "[oct]"
	bksp     = "[bksp]"
)

func (f *FancyMicrowave) Call(operation string) int {
	if !f.buttons.Has(operation) {
		panic(fmt.Sprintf("button `%s` not available", operation))
	}
	switch {
	case digitize.MatchString(operation):
		return f.Digitize(digitize.FindStringSubmatch(operation)[1])
	case multiply.MatchString(operation):
		return f.Multiply(multiply.FindStringSubmatch(operation)[1])
	case divide.MatchString(operation):
		return f.Divide(divide.FindStringSubmatch(operation)[1])
	case change.MatchString(operation):
		matches := change.FindStringSubmatch(operation)
		return f.Change(matches[1], matches[2])
	case operation == oct:
		return f.Octal()
	case operation == bksp:
		return f.Backspace()
	}
	panic("You shouldn't get here!")

}

func (f *FancyMicrowave) Digitize(digit string) int {
	if f.value == 0 {
		return parse.MustAtoi(digit)
	}
	return parse.MustAtoi(fmt.Sprintf("%d%s", f.value, digit))
}

func (f *FancyMicrowave) Multiply(digit string) int {
	num := parse.MustAtoi(digit)
	return f.value * num
}

func (f *FancyMicrowave) Divide(digit string) int {
	num := parse.MustAtoi(digit)
	return f.value / num
}

func (f *FancyMicrowave) Change(left, right string) int {
	as_string := fmt.Sprintf("%d", f.value)
	new_value := parse.MustAtoi(strings.ReplaceAll(as_string, left, right))
	return new_value
}

func (f *FancyMicrowave) Octal() int {
	return parse.MustAtoi(strconv.FormatInt(int64(f.value), 8))
}

func (f *FancyMicrowave) Backspace() int {
	as_string := fmt.Sprintf("%d", f.value)
	if len(as_string) == 1 {
		return 0
	}
	return parse.MustAtoi(as_string[:len(as_string)-1])
}
