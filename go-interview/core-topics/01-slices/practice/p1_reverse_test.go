package practice

import (
	"reflect"
	"testing"
)

func TestReverse(t *testing.T) {
	tests := []struct {
		input []int
		want  []int
	}{
		{[]int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
		{[]int{1, 2}, []int{2, 1}},
		{[]int{1}, []int{1}},
		{[]int{}, []int{}},
	}
	for _, tt := range tests {
		s := make([]int, len(tt.input))
		copy(s, tt.input)
		Reverse(s)
		if !reflect.DeepEqual(s, tt.want) {
			t.Errorf("Reverse(%v) = %v, want %v", tt.input, s, tt.want)
		}
	}
}
