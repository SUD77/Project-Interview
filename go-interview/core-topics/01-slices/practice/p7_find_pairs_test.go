package practice

import (
	"testing"
)

func TestFindPairs(t *testing.T) {
	tests := []struct {
		s      []int
		target int
		count  int // expected number of pairs
	}{
		{[]int{2, 7, 11, 15}, 9, 1},  // [0,1]
		{[]int{1, 2, 3, 4, 5}, 6, 2}, // [1,4],[2,3]
		{[]int{1, 1, 2, 3}, 4, 1},    // [1,3] or [2,3] depending on indices — count check only
		{[]int{1, 2, 3}, 10, 0},
	}
	for _, tt := range tests {
		got := FindPairs(tt.s, tt.target)
		if len(got) != tt.count {
			t.Errorf("FindPairs(%v, %d) returned %d pairs, want %d — got %v", tt.s, tt.target, len(got), tt.count, got)
		}
		for _, pair := range got {
			if tt.s[pair[0]]+tt.s[pair[1]] != tt.target {
				t.Errorf("pair %v does not sum to %d", pair, tt.target)
			}
		}
	}
}
