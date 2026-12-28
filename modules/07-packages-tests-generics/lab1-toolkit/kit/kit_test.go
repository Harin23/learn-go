package kit

import (
	"maps"
	"slices"
	"testing"
)

func TestMap(t *testing.T) {
	words := []string{"go", "gopher", ""}
	lengths := Map(words, func(s string) int { return len(s) })
	if want := []int{2, 6, 0}; !slices.Equal(lengths, want) {
		t.Errorf("lengths of %q = %v, want %v", words, lengths, want)
	}
}

func TestFilter(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5, 6}
	even := Filter(nums, func(n int) bool { return n%2 == 0 })
	if want := []int{2, 4, 6}; !slices.Equal(even, want) {
		t.Errorf("even numbers = %v, want %v", even, want)
	}
	if want := []int{1, 2, 3, 4, 5, 6}; !slices.Equal(nums, want) {
		t.Errorf("Filter changed the caller's slice to %v", nums)
	}
}

func TestCountBy(t *testing.T) {
	got := CountBy([]int{5, 12, 7, 30}, func(n int) bool { return n >= 10 })
	if want := map[bool]int{true: 2, false: 2}; !maps.Equal(got, want) {
		t.Errorf("counting big numbers = %v, want %v", got, want)
	}
}

func TestStack(t *testing.T) {
	var s Stack[string]
	if item, ok := s.Pop(); item != "" || ok {
		t.Errorf("Pop on an empty stack = %q, %t, want \"\", false", item, ok)
	}
	s.Push("a")
	s.Push("b")
	if s.Len() != 2 {
		t.Errorf("Len() = %d after two pushes, want 2", s.Len())
	}
	for _, want := range []string{"b", "a"} {
		if item, ok := s.Pop(); item != want || !ok {
			t.Errorf("Pop() = %q, %t, want %q, true", item, ok, want)
		}
	}
	if s.Len() != 0 {
		t.Errorf("Len() = %d after popping everything, want 0", s.Len())
	}
	s.Push("again")
	if item, _ := s.Pop(); item != "again" {
		t.Errorf("the stack doesn't work after being emptied: got %q", item)
	}
}
