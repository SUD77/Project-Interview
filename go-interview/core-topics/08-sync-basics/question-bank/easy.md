# Sync Basics — Easy Questions

---

**Q1. What is a race condition?**

A: When two goroutines access shared data concurrently and at least one writes, with no synchronization. The result depends on scheduling order — it's non-deterministic and causes data corruption.

```go
var counter int  // shared, unprotected

go func() { counter++ }()
go func() { counter++ }()

// counter might be 1 or 2 — race condition
```

Detect with: `go run -race main.go`

---

**Q2. What is `sync.Mutex`?**

A: A mutual exclusion lock. Only one goroutine can hold the lock at a time. Others block until it's released.

```go
var mu sync.Mutex
var counter int

mu.Lock()
counter++
mu.Unlock()

// Idiomatic with defer:
mu.Lock()
defer mu.Unlock()
counter++
```

Never copy a `sync.Mutex` — always pass by pointer.

---

**Q3. What is `sync.WaitGroup`?**

A: Waits for a collection of goroutines to finish. Three methods:
- `Add(n)` — increment counter by n
- `Done()` — decrement by 1 (call when goroutine finishes)
- `Wait()` — block until counter reaches 0

```go
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        doWork()
    }()
}
wg.Wait()  // blocks until all 5 goroutines call Done()
```

Critical rule: call `wg.Add` **before** starting the goroutine, not inside it.

---

**Q4. What is `sync.Once`?**

A: Ensures a function is called exactly once, even from multiple goroutines.

```go
var once sync.Once
var instance *DB

func GetDB() *DB {
    once.Do(func() {
        instance = connectDB()
    })
    return instance
}
```

`once.Do(fn)` — `fn` runs exactly once. Subsequent calls are no-ops. Thread-safe singleton initialization.

---

## Coding Questions

---

**C1. Thread-safe counter**

Implement `SafeCounter` with `Inc()` and `Value() int`.

A:
```go
type SafeCounter struct {
    mu sync.Mutex
    n  int
}

func (c *SafeCounter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.n++
}

func (c *SafeCounter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.n
}
```

---

**C2. Wait for N goroutines**

Launch 5 goroutines, each sleeping 100ms and printing their index. Wait for all to finish.

A:
```go
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        time.Sleep(100 * time.Millisecond)
        fmt.Println("done:", id)
    }(i)
}
wg.Wait()
fmt.Println("all finished")
```

---

**C3. Singleton DB connection**

A:
```go
var (
    once sync.Once
    db   *sql.DB
)

func GetDB() *sql.DB {
    once.Do(func() {
        var err error
        db, err = sql.Open("postgres", dsn)
        if err != nil {
            panic(err)
        }
    })
    return db
}
```
