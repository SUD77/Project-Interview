package practice

import (
	"reflect"
	"testing"
)

func TestRemoveDuplicates(t *testing.T) {
	tests := []struct {
		input []int
		want  []int
	}{
		{[]int{3, 1, 2, 1, 3, 5}, []int{3, 1, 2, 5}},
		{[]int{1, 1, 1}, []int{1}},
		{[]int{1, 2, 3}, []int{1, 2, 3}},
		{[]int{}, []int{}},
	}
	for _, tt := range tests {
		got := RemoveDuplicates(tt.input)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("RemoveDuplicates(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
