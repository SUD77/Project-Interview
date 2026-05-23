package practice

import "sync"

// P4. Read-heavy cache
//
// Implement Cache with Get and Set using sync.RWMutex.
// Reads are 100x more frequent than writes, so multiple goroutines
// should be able to read concurrently without blocking each other.
//
//   Set(key, val string)
//   Get(key string) (string, bool)

type Cache struct {
	// TODO: add mu sync.RWMutex and data map[string]string
}

func NewCache() *Cache {
	// TODO: return an initialised Cache
	return nil
}

func (c *Cache) Set(key, val string) {
	// TODO: implement with write lock
}

func (c *Cache) Get(key string) (string, bool) {
	// TODO: implement with read lock
	return "", false
}

var _ = sync.RWMutex{} // keep import used
