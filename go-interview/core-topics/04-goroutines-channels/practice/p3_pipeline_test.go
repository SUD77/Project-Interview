package practice

import "testing"

func TestPipeline(t *testing.T) {
	out := Square(Generate(1, 2, 3, 4, 5))

	want := []int{1, 4, 9, 16, 25}
	i := 0
	for v := range out {
		if i >= len(want) {
			t.Fatalf("too many values from pipeline")
		}
		if v != want[i] {
			t.Errorf("value[%d] = %d, want %d", i, v, want[i])
		}
		i++
	}
	if i != len(want) {
		t.Errorf("got %d values, want %d", i, len(want))
	}
}
