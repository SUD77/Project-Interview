package practice

import (
	"sync"
	"testing"
)

func TestSafeMap(t *testing.T) {
	m := NewSafeMap()
	if m == nil {
		t.Fatal("NewSafeMap() returned nil")
	}

	// basic set/get
	m.Set("key", "value")
	if v, ok := m.Get("key"); !ok || v != "value" {
		t.Errorf("Get(key) = %q, %v; want %q, true", v, ok, "value")
	}

	// missing key
	if _, ok := m.Get("missing"); ok {
		t.Error("Get(missing) should return ok=false")
	}

	// delete
	m.Delete("key")
	if _, ok := m.Get("key"); ok {
		t.Error("Get after Delete should return ok=false")
	}

	// concurrent access
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			k := "k"
			m.Set(k, "v")
			m.Get(k)
		}(i)
	}
	wg.Wait()
}
