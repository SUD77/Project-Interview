package practice

import "sync"

// P2. Singleton with sync.Once
//
// Implement GetDB() *DB that initialises the database connection exactly once,
// no matter how many goroutines call it concurrently.
// Use sync.Once.
//
// DB is a stand-in for a real connection — just store a name field.

type DB struct {
	Name string
}

var (
	dbInstance *DB
	dbOnce     sync.Once
)

func GetDB() *DB {
	// TODO: implement using dbOnce.Do(...)
	return nil
}
