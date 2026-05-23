package practice

import "testing"

func TestConcurrentWordCount(t *testing.T) {
	segments := []string{
		"hello world",
		"hello go",
		"world go go",
	}
	got := MergeWordCounts(segments)

	want := map[string]int{"hello": 2, "world": 2, "go": 3}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("count[%q] = %d, want %d", k, got[k], v)
		}
	}
}
