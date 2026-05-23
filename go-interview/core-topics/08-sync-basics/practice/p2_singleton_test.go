package practice

import (
	"sync"
	"testing"
)

func TestGetDB(t *testing.T) {
	// reset for test isolation
	dbInstance = nil
	dbOnce = sync.Once{}

	var wg sync.WaitGroup
	results := make([]*DB, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = GetDB()
		}(i)
	}
	wg.Wait()

	first := results[0]
	if first == nil {
		t.Fatal("GetDB() returned nil")
	}
	for i, db := range results {
		if db != first {
			t.Errorf("results[%d] is a different pointer — singleton broken", i)
		}
	}
}
