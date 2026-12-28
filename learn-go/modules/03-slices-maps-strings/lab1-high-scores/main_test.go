package main

import (
	"slices"
	"testing"
)

func TestTopScores(t *testing.T) {
	tests := []struct {
		name   string
		scores []int
		n      int
		want   []int
	}{
		{"best three", []int{420, 9001, 128, 777, 3000}, 3, []int{9001, 3000, 777}},
		{"keeps duplicates", []int{5, 9, 9}, 2, []int{9, 9}},
		{"asks for too many", []int{1, 2}, 10, []int{2, 1}},
		{"empty board", nil, 3, nil},
		{"wants none", []int{1, 2}, 0, nil},
	}
	for _, tt := range tests {
		// slices.Equal treats nil and empty as the same.
		if got := TopScores(tt.scores, tt.n); !slices.Equal(got, tt.want) {
			t.Errorf("%s: TopScores(..., %d) = %v, want %v", tt.name, tt.n, got, tt.want)
		}
	}
}

func TestTopScoresLeavesInputAlone(t *testing.T) {
	scores := []int{1, 3, 2}
	top := TopScores(scores, 2)
	if !slices.Equal(scores, []int{1, 3, 2}) {
		t.Errorf("your function reordered the caller's slice: it is now %v, want [1 3 2]", scores)
	}
	if len(top) != 2 {
		t.Fatalf("TopScores([1 3 2], 2) returned %d scores, want 2", len(top))
	}
	top[0] = -1
	if slices.Contains(scores, -1) {
		t.Error("the result shares memory with the caller's slice: changing one changed the other")
	}
}

func TestRemoveAt(t *testing.T) {
	tests := []struct {
		name string
		i    int
		want []int
	}{
		{"first", 0, []int{20, 30}},
		{"middle", 1, []int{10, 30}},
		{"last", 2, []int{10, 20}},
		{"too big", 3, []int{10, 20, 30}},
		{"negative", -1, []int{10, 20, 30}},
	}
	for _, tt := range tests {
		if got := RemoveAt([]int{10, 20, 30}, tt.i); !slices.Equal(got, tt.want) {
			t.Errorf("%s: RemoveAt([10 20 30], %d) = %v, want %v", tt.name, tt.i, got, tt.want)
		}
	}
}

func TestRemoveAtLeavesInputAlone(t *testing.T) {
	for _, i := range []int{0, 1, 99} {
		scores := []int{10, 20, 30, 40}
		got := RemoveAt(scores, i)
		if !slices.Equal(scores, []int{10, 20, 30, 40}) {
			t.Fatalf("RemoveAt(scores, %d) changed the caller's slice to %v", i, scores)
		}
		if len(got) == 0 {
			t.Fatalf("RemoveAt(scores, %d) returned nothing", i)
		}
		got[0] = -1
		if slices.Contains(scores, -1) {
			t.Errorf("RemoveAt(scores, %d) shares memory with the caller's slice", i)
		}
	}
}
