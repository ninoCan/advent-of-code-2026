// Package pq is a generic min-priority queue (handy for Dijkstra / A*).
package pq

import "container/heap"

type item[T any] struct {
	value    T
	priority int
}

type items[T any] []item[T]

func (h items[T]) Len() int           { return len(h) }
func (h items[T]) Less(i, j int) bool { return h[i].priority < h[j].priority }
func (h items[T]) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *items[T]) Push(x any)        { *h = append(*h, x.(item[T])) }
func (h *items[T]) Pop() any {
	old := *h
	n := len(old)
	it := old[n-1]
	*h = old[:n-1]
	return it
}

// Queue pops values with the lowest priority first.
type Queue[T any] struct{ h items[T] }

func New[T any]() *Queue[T] { return &Queue[T]{} }

func (q *Queue[T]) Push(v T, priority int) { heap.Push(&q.h, item[T]{v, priority}) }
func (q *Queue[T]) Len() int               { return q.h.Len() }

// Pop removes and returns the value with the lowest priority.
func (q *Queue[T]) Pop() (T, int) {
	it := heap.Pop(&q.h).(item[T])
	return it.value, it.priority
}
