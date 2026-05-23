package practice

import (
	"reflect"
	"testing"
)

func TestInvert(t *testing.T) {
	input := map[string]int{"a": 1, "b": 2, "c": 3}
	got := Invert(input)
	want := map[int]string{1: "a", 2: "b", 3: "c"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Invert(%v) = %v, want %v", input, got, want)
	}

	// empty map
	if got := Invert(map[string]int{}); len(got) != 0 {
		t.Errorf("Invert({}) = %v, want empty map", got)
	}
}
