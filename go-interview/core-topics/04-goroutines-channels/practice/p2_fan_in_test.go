package practice

import (
	"sort"
	"testing"
)

func makeIntChan(vals ...int) <-chan int {
	ch := make(chan int, len(vals))
	for _, v := range vals {
		ch <- v
	}
	close(ch)
	return ch
}

func TestMerge(t *testing.T) {
	merged := Merge(
		makeIntChan(1, 2),
		makeIntChan(3, 4),
		makeIntChan(5),
	)

	var got []int
	for v := range merged {
		got = append(got, v)
	}
	sort.Ints(got)

	want := []int{1, 2, 3, 4, 5}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}
