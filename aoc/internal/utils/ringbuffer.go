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

func (r *RingBuffer[T]) Push(val T) {
	if r.size == 0 {
		return
	}
	r.data[r.tail] = val
	r.tail = (r.tail + 1) % r.size
	if r.count == r.size {
		r.head = (r.head + 1) % r.size
	} else {
		r.count++
	}
}

func (r *RingBuffer[T]) Pop() (T, bool) {
	var zero T
	if r.count == 0 {
		return zero, false
	}
	val := r.data[r.head]
	r.data[r.head] = zero
	r.head = (r.head + 1) % r.size
	r.count--
	return val, true
}

// PushAll consumes an iter.Seq[T] and pushes each item into the buffer,
// overwriting the oldest items if capacity is exceeded.
func (r *RingBuffer[T]) PushAll(seq iter.Seq[T]) {
	if seq == nil || r.size == 0 {
		return
	}
	for val := range seq {
		r.data[r.tail] = val
		r.tail = (r.tail + 1) % r.size
		if r.count == r.size {
			r.head = (r.head + 1) % r.size
		} else {
			r.count++
		}
	}
}

// PeekN returns a non-destructive iterator over up to n oldest items.
func (r *RingBuffer[T]) PeekN(n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		limit := min(n, r.count)
		for i := 0; i < limit; i++ {
			idx := (r.head + i) % r.size
			if !yield(r.data[idx]) {
				return
			}
		}
	}
}

// PeekNBackward returns a non-destructive iterator over the first n oldest items,
// yielding them in reverse order (from the nth oldest back to the oldest).
func (r *RingBuffer[T]) PeekNBackward(n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		limit := min(n, r.count)
		for i := limit - 1; i >= 0; i-- {
			idx := (r.head + i) % r.size
			if !yield(r.data[idx]) {
				return
			}
		}
	}
}

// PopN removes and returns up to n oldest items as a new slice.
func (r *RingBuffer[T]) PopN(n int) []T {
	if n <= 0 || r.count == 0 {
		return nil
	}
	if n > r.count {
		n = r.count
	}

	out := make([]T, n)
	firstChunk := min(n, r.size-r.head)
	copy(out, r.data[r.head:r.head+firstChunk])
	clear(r.data[r.head : r.head+firstChunk]) // clear references for GC

	if firstChunk < n {
		rem := n - firstChunk
		copy(out[firstChunk:], r.data[0:rem])
		clear(r.data[0:rem]) // clear references for GC
	}

	r.head = (r.head + n) % r.size
	r.count -= n
	return out
}

// DiscardN removes up to n oldest items without returning them.
// Returns the actual number of items discarded.
func (r *RingBuffer[T]) DiscardN(n int) int {
	if n <= 0 || r.count == 0 {
		return 0
	}
	if n > r.count {
		n = r.count
	}

	firstChunk := min(n, r.size-r.head)
	clear(r.data[r.head : r.head+firstChunk])

	if firstChunk < n {
		clear(r.data[0 : n-firstChunk])
	}

	r.head = (r.head + n) % r.size
	r.count -= n
	return n
}

// Len returns the number of elements currently stored in the buffer.
func (r *RingBuffer[T]) Len() int {
	return r.count
}

// Cap returns the maximum capacity of the buffer.
func (r *RingBuffer[T]) Cap() int {
	return r.size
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
