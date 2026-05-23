package practice

import "sync"

// P3. Concurrent map aggregation
//
// Write MergeWordCounts(segments []string) map[string]int that:
//   1. Launches one goroutine per segment
//   2. Each goroutine counts words in its segment
//   3. Merges all results into a single map safely
//
// Use sync.Mutex or sync.WaitGroup to coordinate.

func MergeWordCounts(segments []string) map[string]int {
	// TODO: implement
	return nil
}

var _ = sync.WaitGroup{} // keep import used
