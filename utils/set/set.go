// Package set implements a generic hash set.
package set

import (
	"iter"
	"maps"
	"slices"
)

type Set[T comparable] map[T]struct{}

func (s Set[T]) First() T {
	return slices.Collect(maps.Keys(s))[0]
}

func New[T comparable](items ...T) Set[T] {
	s := make(Set[T], len(items))
	for _, it := range items {
		s.Add(it)
	}
	return s
}

func (s Set[T]) Add(items ...T) {
	for _, it := range items {
		s[it] = struct{}{}
	}
}

func (s Set[T]) Remove(item T)    { delete(s, item) }
func (s Set[T]) Has(item T) bool  { _, ok := s[item]; return ok }
func (s Set[T]) Len() int         { return len(s) }
func (s Set[T]) All() iter.Seq[T] { return maps.Keys(s) }
func (s Set[T]) Clone() Set[T]    { return maps.Clone(s) }

// Items returns the elements in no particular order.
func (s Set[T]) Items() []T {
	out := make([]T, 0, len(s))
	for it := range s {
		out = append(out, it)
	}
	return out
}

func (s Set[T]) Union(o Set[T]) Set[T] {
	out := s.Clone()
	for it := range o {
		out.Add(it)
	}
	return out
}

func (s Set[T]) Intersection(o Set[T]) Set[T] {
	out := New[T]()
	for it := range s {
		if o.Has(it) {
			out.Add(it)
		}
	}
	return out
}

func (s Set[T]) Difference(o Set[T]) Set[T] {
	out := New[T]()
	for it := range s {
		if !o.Has(it) {
			out.Add(it)
		}
	}
	return out
}
