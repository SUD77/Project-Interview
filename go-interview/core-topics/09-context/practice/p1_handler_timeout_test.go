package practice

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestHandlerTimeout(t *testing.T) {
	// fn completes before timeout
	err := RunWithTimeout(100*time.Millisecond, func(ctx context.Context) error {
		return nil
	})
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	// fn exceeds timeout
	err = RunWithTimeout(50*time.Millisecond, func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
			return nil
		}
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected DeadlineExceeded, got %v", err)
	}
}
