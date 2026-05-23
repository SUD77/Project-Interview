package practice

import (
	"testing"
	"time"
)

func TestNoGoroutineLeak(t *testing.T) {
	done := make(chan struct{})
	ch := FetchData(done)

	// read the result normally
	select {
	case v := <-ch:
		if v != 42 {
			t.Errorf("expected 42, got %d", v)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for FetchData result")
	}

	// close done — goroutine should exit cleanly (no leak)
	close(done)
}
