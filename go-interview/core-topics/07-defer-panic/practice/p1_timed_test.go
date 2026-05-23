package practice

import (
	"testing"
	"time"
)

func TestTimed(t *testing.T) {
	// Timed should run fn and not panic
	ran := false
	Timed("test", func() {
		ran = true
		time.Sleep(10 * time.Millisecond)
	})
	if !ran {
		t.Error("Timed did not call fn")
	}
}
