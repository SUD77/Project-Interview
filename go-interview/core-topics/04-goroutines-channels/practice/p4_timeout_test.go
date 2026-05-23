package practice

import (
	"errors"
	"testing"
	"time"
)

func TestReceiveWithTimeout(t *testing.T) {
	// channel with value — should return it
	ch := make(chan int, 1)
	ch <- 99
	v, err := ReceiveWithTimeout(ch, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if v != 99 {
		t.Errorf("expected 99, got %d", v)
	}

	// empty channel — should timeout
	empty := make(chan int)
	_, err = ReceiveWithTimeout(empty, 50*time.Millisecond)
	if !errors.Is(err, ErrTimeout) {
		t.Errorf("expected ErrTimeout, got %v", err)
	}
}
