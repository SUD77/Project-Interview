package practice

import (
	"reflect"
	"testing"
)

func TestWordCount(t *testing.T) {
	tests := []struct {
		input string
		want  map[string]int
	}{
		{"hello world hello", map[string]int{"hello": 2, "world": 1}},
		{"a a a", map[string]int{"a": 3}},
		{"", map[string]int{}},
		{"one", map[string]int{"one": 1}},
	}
	for _, tt := range tests {
		got := WordCount(tt.input)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("WordCount(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
