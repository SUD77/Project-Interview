package practice

import (
	"reflect"
	"testing"
)

func TestRemoveDuplicatesSorted(t *testing.T) {
	tests := []struct {
		input []int
		want  []int
	}{
		{[]int{1, 1, 2, 3, 3, 3, 4}, []int{1, 2, 3, 4}},
		{[]int{1, 1, 1}, []int{1}},
		{[]int{1, 2, 3}, []int{1, 2, 3}},
		{[]int{}, []int{}},
	}
	for _, tt := range tests {
		got := RemoveDuplicatesSorted(tt.input)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("RemoveDuplicatesSorted(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
