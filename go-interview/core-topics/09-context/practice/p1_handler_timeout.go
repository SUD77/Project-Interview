package practice

import (
	"context"
	"time"
)

// P1. Context timeout
//
// Write RunWithTimeout(timeout time.Duration, fn func(ctx context.Context) error) error
// that runs fn with a context that cancels after timeout.
// Return ctx.Err() if the deadline is exceeded, or fn's error otherwise.
//
// (In a real HTTP handler you'd use r.Context() — here we isolate the pattern.)

func RunWithTimeout(timeout time.Duration, fn func(ctx context.Context) error) error {
	// TODO: implement using context.WithTimeout
	return nil
}
