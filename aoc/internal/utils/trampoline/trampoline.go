package trampoline

import "fmt"

// Bounce represents a single step in a trampolined computation.
// It either holds a final result or the next function to call.
type Bounce[T any] struct {
	Result T
	Next   func() Bounce[T]
}

// Done wraps a final value to signal the trampoline to stop.
func Done[T any](result T) Bounce[T] {
	fmt.Println("done", result)
	return Bounce[T]{Result: result}
}

// Call wraps the next recursive step in a closure.
func Call[T any](next func() Bounce[T]) Bounce[T] {
	return Bounce[T]{Next: next}
}

// Trampoline executes the loop until a Done state is reached.
func Trampoline[T any](b Bounce[T]) T {
	for b.Next != nil {
		b = b.Next()
	}
	return b.Result
}
