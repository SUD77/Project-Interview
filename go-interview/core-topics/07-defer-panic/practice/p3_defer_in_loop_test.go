package practice

import (
	"reflect"
	"testing"
)

func TestProcessLines(t *testing.T) {
	input := []string{"hello", "world", "go"}
	got := ProcessLines(input)
	want := []string{"HELLO", "WORLD", "GO"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ProcessLines(%v) = %v, want %v", input, got, want)
	}

	if got := ProcessLines([]string{}); len(got) != 0 {
		t.Errorf("ProcessLines([]) = %v, want []", got)
	}
}
