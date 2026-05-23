package practice

import "sync"

// P1. Thread-safe counter
//
// Implement SafeCounter with:
//   Inc()         — increments the counter by 1
//   Value() int   — returns the current count
//
// Must be safe for concurrent use. Use sync.Mutex.

type SafeCounter struct {
	// TODO: add mu sync.Mutex and count int
}

func (c *SafeCounter) Inc() {
	// TODO: implement
}

func (c *SafeCounter) Value() int {
	// TODO: implement
	return 0
}

var _ = sync.Mutex{} // keep import used
