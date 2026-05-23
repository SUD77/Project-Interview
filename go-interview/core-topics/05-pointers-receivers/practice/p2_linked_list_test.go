package practice

import (
	"reflect"
	"testing"
)

func TestNode(t *testing.T) {
	head := &Node{}
	head.Val = 1
	head.Append(2)
	head.Append(3)
	head.Append(4)

	got := head.ToSlice()
	want := []int{1, 2, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ToSlice() = %v, want %v", got, want)
	}
}
