// Package fn provides generic functional and numeric helpers.
package fn

import (
	"cmp"
	"fmt"
	"slices"
)

// Number is any integer or float type.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Integer is any integer type.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

func Filter[T any](xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	acc := init
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}

func Count[T any](xs []T, pred func(T) bool) int {
	n := 0
	for _, x := range xs {
		if pred(x) {
			n++
		}
	}
	return n
}

func Sum[T Number](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

func Product[T Number](xs []T) T {
	var p T = 1
	for _, x := range xs {
		p *= x
	}
	return p
}

// Flatten concatenates nested slices into one.
func Flatten[T any](nested [][]T) []T {
	var out []T
	for _, xs := range nested {
		out = append(out, xs...)
	}
	return out
}

// ApplyN applies f n times starting from x (2025's apply_n_times).
func ApplyN[T any](n int, f func(T) T, x T) T {
	for range n {
		x = f(x)
	}
	return x
}

// Transpose swaps rows and columns of a rectangular matrix.
func Transpose[T any](m [][]T) [][]T {
	if len(m) == 0 {
		return nil
	}
	out := make([][]T, len(m[0]))
	for c := range out {
		out[c] = make([]T, len(m))
		for r := range m {
			out[c][r] = m[r][c]
		}
	}
	return out
}

func Abs[T Number](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

func Sign[T Number](x T) T {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return T(0) - 1
	}
	return 0
}

// Mod is the always non-negative modulo (Python's %).
func Mod[T Integer](a, m T) T {
	return ((a % m) + m) % m
}

func GCD[T Integer](a, b T) T {
	for b != 0 {
		a, b = b, a%b
	}
	return Abs(a)
}

func LCM[T Integer](xs ...T) T {
	if len(xs) == 0 {
		return 0
	}
	l := xs[0]
	for _, x := range xs[1:] {
		l = l / GCD(l, x) * x
	}
	return l
}

// MinMax returns the minimum and maximum of a non-empty slice.
func MinMax[T cmp.Ordered](xs []T) (T, T) {
	lo, hi := xs[0], xs[0]
	for _, x := range xs[1:] {
		lo, hi = min(lo, x), max(hi, x)
	}
	return lo, hi
}

// Combine a sequence of elements a repated number of times.
// Supposet to return all the choose(n, k) k-combinations of set.
// EG. choose(ABCD, 3) -> ABC ACD ABD BCD
func Combinations[T any](items []T, repeat int) [][]T {
	var result [][]T

	var generate func(start int, current []T)
	generate = func(start int, current []T) {
		if len(current) == repeat {
			result = append(result, slices.Clone(current))
			return
		}

		for i := start; i < len(items); i++ {
			generate(i+1, append(current, items[i]))
		}
	}

	generate(0, nil)
	return result
}

// Combine a sequence of elements up a max repated number of times.
// Supposet to return all the up-to k-combinations of set.
// EG. comb(ABCD, 3) -> . A B C D AB AC AD BC BD CD ABC ACD ABD BCD
func UpToCombinations[T any](items []T, max int) [][]T {
	var result [][]T

	var generate func(start int, current []T)
	generate = func(start int, current []T) {
		result = append(result, slices.Clone(current))

		if len(current) == max {
			return
		}

		for i := start; i < len(items); i++ {
			generate(i+1, append(current, items[i]))
		}
	}

	generate(0, nil)
	return result
}

// Stop execution, prints the line and wait for user input
func AskMe(line string) int {
	fmt.Println(line)
	var input string
	fmt.Scanln(&input)
	return 0
}
