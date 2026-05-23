package practice

import (
	"reflect"
	"testing"
)

func TestFlatten(t *testing.T) {
	tests := []struct {
		input [][]int
		want  []int
	}{
		{[][]int{{1, 2}, {3, 4}, {5}}, []int{1, 2, 3, 4, 5}},
		{[][]int{{1}, {2}, {3}}, []int{1, 2, 3}},
		{[][]int{{}, {1}, {}}, []int{1}},
		{[][]int{}, []int{}},
	}
	for _, tt := range tests {
		got := Flatten(tt.input)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Flatten(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
