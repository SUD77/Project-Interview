package practice

import "context"

// P4. Cancel child when parent is cancelled
//
// Show how cancelling a parent context automatically cancels its child.
//
// Write IsChildCancelled(cancelParent func()) bool that:
//   1. Creates a parent context with cancel
//   2. Derives a child context from it
//   3. Calls cancelParent (which cancels the parent)
//   4. Returns true if the child's Done channel is also closed
//
// This demonstrates that context cancellation propagates down the tree.

func IsChildCancelled(cancelParent func()) bool {
	// TODO: implement — create parent+child, cancel parent, check child.Done()
	_ = context.Background // hint
	return false
}
