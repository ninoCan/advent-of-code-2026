package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/ninoCan/advent-of-code-2026/utils/parse"
	"github.com/ninoCan/advent-of-code-2026/utils/set"
)

type Buttons = set.Set[string]

type FancyMicrowave struct {
	value   int
	buttons Buttons
}

func NewFancyMicrowave(buttons Buttons) *FancyMicrowave {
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
	f.value = Excecute(f.value, operation)
	return f.value
}

func Excecute(value int, operation string) int {
	switch {
	case digitize.MatchString(operation):
		return Digitize(value, digitize.FindStringSubmatch(operation)[1])
	case multiply.MatchString(operation):
		return Multiply(value, multiply.FindStringSubmatch(operation)[1])
	case divide.MatchString(operation):
		return Divide(value, divide.FindStringSubmatch(operation)[1])
	case change.MatchString(operation):
		matches := change.FindStringSubmatch(operation)
		return Change(value, matches[1], matches[2])
	case operation == oct:
		return Octal(value)
	case operation == bksp:
		return Backspace(value)
	}
	panic("You shouldn't get here!")
}

func Digitize(current int, digit string) int {
	if current == 0 {
		return parse.MustAtoi(digit)
	}
	return parse.MustAtoi(fmt.Sprintf("%d%s", current, digit))
}

func Multiply(current int, digit string) int {
	num := parse.MustAtoi(digit)
	return current * num
}

func Divide(current int, digit string) int {
	num := parse.MustAtoi(digit)
	return current / num
}

func Change(current int, left, right string) int {
	as_string := fmt.Sprintf("%d", current)
	new_value := parse.MustAtoi(strings.ReplaceAll(as_string, left, right))
	return new_value
}

func Octal(current int) int {
	return parse.MustAtoi(strconv.FormatInt(int64(current), 8))
}

func Backspace(current int) int {
	as_string := fmt.Sprintf("%d", current)
	if len(as_string) == 1 {
		return 0
	}
	return parse.MustAtoi(as_string[:len(as_string)-1])
}
