// Package kit holds small helpers that work with any type.
package kit

// Map returns a new slice with f applied to every item.
func Map[T, U any](items []T, f func(T) U) []U {
	out := make([]U, 0, len(items))
	for _, item := range items {
		out = append(out, f(item))
	}
	return out
}

// Filter returns a new slice with only the items that keep returns true for. It
// must not change items.
func Filter[T any](items []T, keep func(T) bool) []T {
	var out []T
	for _, item := range items {
		if keep(item) {
			out = append(out, item)
		}
	}
	return out
}

// CountBy counts items by the key that f returns for them. K must be comparable,
// because it's used as a map key.
func CountBy[T any, K comparable](items []T, f func(T) K) map[K]int {
	counts := map[K]int{}
	for _, item := range items {
		counts[f(item)]++
	}
	return counts
}

// Stack is a last-in, first-out list. The zero value is an empty stack, ready to
// use.
type Stack[T any] struct {
	items []T
}

// Push puts an item on top.
func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Pop removes the top item and returns it. ok is false if the stack is empty.
func (s *Stack[T]) Pop() (item T, ok bool) {
	if len(s.items) == 0 {
		return item, false
	}
	last := len(s.items) - 1
	item = s.items[last]
	s.items = s.items[:last]
	return item, true
}

// Len returns how many items are on the stack.
func (s *Stack[T]) Len() int {
	return len(s.items)
}
