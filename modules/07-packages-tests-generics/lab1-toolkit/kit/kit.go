// Package kit holds small helpers that work with any type.
package kit

// Map returns a new slice with f applied to every item.
func Map[T, U any](items []T, f func(T) U) []U {
	// TODO
	return nil
}

// Filter returns a new slice with only the items that keep returns true for. It
// must not change items.
func Filter[T any](items []T, keep func(T) bool) []T {
	// TODO
	return nil
}

// CountBy counts items by the key that f returns for them. K must be comparable,
// because it's used as a map key.
func CountBy[T any, K comparable](items []T, f func(T) K) map[K]int {
	// TODO
	return nil
}

// Stack is a last-in, first-out list. The zero value is an empty stack, ready to
// use.
type Stack[T any] struct {
	// TODO: what does a stack need to remember? Keep it private.
}

// Push puts an item on top.
func (s *Stack[T]) Push(item T) {
	// TODO
}

// Pop removes the top item and returns it. ok is false if the stack is empty.
func (s *Stack[T]) Pop() (item T, ok bool) {
	// TODO: item is already the zero value of T, so you can return it as it is
	return item, false
}

// Len returns how many items are on the stack.
func (s *Stack[T]) Len() int {
	// TODO
	return -1
}
