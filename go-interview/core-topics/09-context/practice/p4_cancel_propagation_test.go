package practice

import (
	"context"
	"testing"
)

func TestCancelPropagation(t *testing.T) {
	_, cancel := context.WithCancel(context.Background())

	result := IsChildCancelled(cancel)
	if !result {
		t.Error("expected child to be cancelled when parent is cancelled")
	}
}
