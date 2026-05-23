package practice

import (
	"reflect"
	"testing"
)

func TestMergeSorted(t *testing.T) {
	tests := []struct {
		a, b []int
		want []int
	}{
		{[]int{1, 3, 5}, []int{2, 4, 6}, []int{1, 2, 3, 4, 5, 6}},
		{[]int{1, 2, 3}, []int{}, []int{1, 2, 3}},
		{[]int{}, []int{1, 2, 3}, []int{1, 2, 3}},
		{[]int{1, 1, 2}, []int{1, 3}, []int{1, 1, 1, 2, 3}},
	}
	for _, tt := range tests {
		got := MergeSorted(tt.a, tt.b)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("MergeSorted(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}
