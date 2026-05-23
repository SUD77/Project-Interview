package practice

import (
	"errors"
	"testing"
)

func TestRunAll(t *testing.T) {
	e1 := errors.New("e1")
	e2 := errors.New("e2")

	fns := []func() error{
		func() error { return e1 },
		func() error { return nil },
		func() error { return e2 },
	}

	errs := RunAll(fns)
	if len(errs) != 2 {
		t.Fatalf("expected 2 errors, got %d: %v", len(errs), errs)
	}
	if !errors.Is(errs[0], e1) {
		t.Errorf("expected e1, got %v", errs[0])
	}
	if !errors.Is(errs[1], e2) {
		t.Errorf("expected e2, got %v", errs[1])
	}

	// all pass
	if errs := RunAll([]func() error{func() error { return nil }}); len(errs) != 0 {
		t.Errorf("expected no errors, got %v", errs)
	}
}
