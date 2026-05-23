package practice

import (
	"context"
	"testing"
)

func TestGetRequestID(t *testing.T) {
	ctx := context.Background()

	if id := GetRequestID(ctx); id != "" {
		t.Errorf("GetRequestID on plain ctx = %q, want empty", id)
	}

	ctx = WithRequestID(ctx, "req-123")
	if id := GetRequestID(ctx); id != "req-123" {
		t.Errorf("GetRequestID = %q, want req-123", id)
	}
}
