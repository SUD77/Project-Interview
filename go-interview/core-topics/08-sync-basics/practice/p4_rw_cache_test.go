package practice

import (
	"sync"
	"testing"
)

func TestCache(t *testing.T) {
	c := NewCache()
	if c == nil {
		t.Fatal("NewCache() returned nil")
	}

	c.Set("name", "gopher")
	if v, ok := c.Get("name"); !ok || v != "gopher" {
		t.Errorf("Get(name) = %q, %v; want gopher, true", v, ok)
	}

	if _, ok := c.Get("missing"); ok {
		t.Error("Get(missing) should return ok=false")
	}

	// concurrent reads and writes
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); c.Set("k", "v") }()
		go func() { defer wg.Done(); c.Get("k") }()
	}
	wg.Wait()
}
