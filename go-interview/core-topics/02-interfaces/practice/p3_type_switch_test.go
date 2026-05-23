package practice

import "testing"

func TestDescribe(t *testing.T) {
	tests := []struct {
		input interface{}
		want  string
	}{
		{42, "int: 42"},
		{"hello", "string: hello"},
		{true, "bool: true"},
		{false, "bool: false"},
		{3.14, "unknown"},
		{[]int{1}, "unknown"},
	}
	for _, tt := range tests {
		if got := Describe(tt.input); got != tt.want {
			t.Errorf("Describe(%v) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
