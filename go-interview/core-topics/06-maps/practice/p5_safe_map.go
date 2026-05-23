package practice

import "sync"

// P5. Thread-safe map
//
// Implement SafeMap with Set, Get, and Delete methods that are safe
// for concurrent use. Use sync.RWMutex — reads can happen concurrently
// but writes need exclusive access.

type SafeMap struct {
	// TODO: add mu sync.RWMutex and data map[string]string
}

func NewSafeMap() *SafeMap {
	// TODO: return an initialised SafeMap
	return nil
}

func (m *SafeMap) Set(key, val string) {
	// TODO: implement with write lock
}

func (m *SafeMap) Get(key string) (string, bool) {
	// TODO: implement with read lock
	return "", false
}

func (m *SafeMap) Delete(key string) {
	// TODO: implement with write lock
}

var _ sync.Locker = (*sync.RWMutex)(nil) // keep import used
