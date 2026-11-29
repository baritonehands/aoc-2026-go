package utils

import "iter"

type RingBuffer[T any] struct {
	data  []T
	size  int
	head  int // read index
	tail  int // write index
	count int
}

func NewRingBuffer[T any](size int) *RingBuffer[T] {
	return &RingBuffer[T]{
		data: make([]T, size),
		size: size,
	}
}

// Push adds an item, overwriting the oldest item if full.
func (r *RingBuffer[T]) Push(val T) {
	r.data[r.tail] = val
	r.tail = (r.tail + 1) % r.size
	if r.count == r.size {
		r.head = (r.head + 1) % r.size // advance read pointer on overwrite
	} else {
		r.count++
	}
}

// Pop removes and returns the oldest item.
func (r *RingBuffer[T]) Pop() (T, bool) {
	var zero T
	if r.count == 0 {
		return zero, false
	}
	val := r.data[r.head]
	r.data[r.head] = zero // clear reference for GC
	r.head = (r.head + 1) % r.size
	r.count--
	return val, true
}

func (r *RingBuffer[T]) Len() int {
	return r.count
}

// All returns a non-destructive iterator over elements from oldest to newest.
func (r *RingBuffer[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := 0; i < r.count; i++ {
			idx := (r.head + i) % r.size
			if !yield(r.data[idx]) {
				return
			}
		}
	}
}
