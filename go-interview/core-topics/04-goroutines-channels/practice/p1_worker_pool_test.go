package practice

import (
	"sort"
	"testing"
)

func TestWorkerPool(t *testing.T) {
	jobs := make(chan int, 5)
	results := make(chan int, 5)

	for _, v := range []int{1, 2, 3, 4, 5} {
		jobs <- v
	}
	close(jobs)

	WorkerPool(3, jobs, results)

	var got []int
	for v := range results {
		got = append(got, v)
	}

	sort.Ints(got)
	want := []int{1, 4, 9, 16, 25}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}
