package practice

import (
	"reflect"
	"testing"
)

func TestRotateLeft(t *testing.T) {
	tests := []struct {
		input []int
		k     int
		want  []int
	}{
		{[]int{1, 2, 3, 4, 5}, 2, []int{3, 4, 5, 1, 2}},
		{[]int{1, 2, 3, 4, 5}, 0, []int{1, 2, 3, 4, 5}},
		{[]int{1, 2, 3, 4, 5}, 5, []int{1, 2, 3, 4, 5}},
		{[]int{1, 2, 3, 4, 5}, 7, []int{3, 4, 5, 1, 2}}, // k > len
		{[]int{1}, 3, []int{1}},
	}
	for _, tt := range tests {
		got := RotateLeft(tt.input, tt.k)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("RotateLeft(%v, %d) = %v, want %v", tt.input, tt.k, got, tt.want)
		}
	}
}
