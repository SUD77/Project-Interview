package practice

import "context"

// P2. Context-aware worker
//
// Write DoWork(ctx context.Context) error that simulates work in a loop.
// It must exit and return ctx.Err() as soon as the context is cancelled.
//
// Hint: use a select with ctx.Done() and a time.After (or default) for the
// work tick.

func DoWork(ctx context.Context) error {
	// TODO: implement — loop until ctx is cancelled
	return nil
}
