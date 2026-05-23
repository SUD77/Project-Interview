package practice

import (
	"errors"
	"testing"
)

func TestRetry(t *testing.T) {
	errBoom := errors.New("boom")

	// always fails — should return last error after n attempts
	calls := 0
	err := Retry(3, func() error {
		calls++
		return errBoom
	})
	if calls != 3 {
		t.Errorf("expected 3 calls, got %d", calls)
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("expected errBoom, got %v", err)
	}

	// succeeds on 3rd attempt
	attempt := 0
	err = Retry(5, func() error {
		attempt++
		if attempt < 3 {
			return errBoom
		}
		return nil
	})
	if err != nil {
		t.Errorf("expected nil after success, got %v", err)
	}
	if attempt != 3 {
		t.Errorf("expected 3 attempts, got %d", attempt)
	}
}
