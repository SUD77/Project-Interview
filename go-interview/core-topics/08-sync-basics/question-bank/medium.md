# Sync Basics — Medium Questions

---

**Q1. What is the difference between `sync.Mutex` and `sync.RWMutex`?**

A:
- **`sync.Mutex`** — exclusive lock. Only one goroutine at a time, whether reading or writing.
- **`sync.RWMutex`** — allows multiple concurrent **readers** OR one exclusive **writer**. Writers block all readers and other writers.

```go
var rw sync.RWMutex

// Multiple goroutines can hold RLock at the same time
rw.RLock()
value := cache[key]
rw.RUnlock()

// Lock blocks until all RLocks are released
rw.Lock()
cache[key] = newValue
rw.Unlock()
```

Use `RWMutex` when reads are much more frequent than writes. In write-heavy workloads, `Mutex` can be faster due to lower overhead.

---

**Q2. What is the common mistake with `sync.WaitGroup`?**

A: Calling `wg.Add` **inside** the goroutine instead of before launching it. If the scheduler runs `wg.Wait()` before the goroutine calls `wg.Add`, `Wait` returns immediately with a count of 0.

```go
// BUG
var wg sync.WaitGroup
go func() {
    wg.Add(1)   // too late — wg.Wait() might have already returned
    defer wg.Done()
    doWork()
}()
wg.Wait()

// CORRECT
wg.Add(1)
go func() {
    defer wg.Done()
    doWork()
}()
wg.Wait()
```

---

**Q3. What is a deadlock? How does it happen?**

A: All goroutines are blocked waiting for each other — nobody can make progress.

Common causes:
1. **Lock ordering** — goroutine A locks mu1 then mu2; goroutine B locks mu2 then mu1
2. **Forgetting to unlock** — lock acquired, unlock never called
3. **Send with no receiver** on an unbuffered channel

Go's runtime detects deadlocks when ALL goroutines are blocked and throws `fatal error: all goroutines are asleep - deadlock!`.

```go
var mu sync.Mutex
mu.Lock()
mu.Lock()  // deadlock — trying to lock an already-held non-reentrant mutex
```

---

## Coding Questions

---

**C1. Read-heavy cache with RWMutex**

Implement a `Cache` with `Get` and `Set`, optimized for read-heavy workloads.

A:
```go
type Cache struct {
    mu    sync.RWMutex
    items map[string]string
}

func NewCache() *Cache {
    return &Cache{items: make(map[string]string)}
}

func (c *Cache) Get(key string) (string, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    v, ok := c.items[key]
    return v, ok
}

func (c *Cache) Set(key, value string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.items[key] = value
}
```

---

**C2. Concurrent word count merge**

Launch N goroutines to count words in text segments, merge results safely.

A:
```go
func countWords(segments []string) map[string]int {
    var mu sync.Mutex
    var wg sync.WaitGroup
    total := make(map[string]int)

    for _, seg := range segments {
        wg.Add(1)
        go func(text string) {
            defer wg.Done()
            local := make(map[string]int)
            for _, word := range strings.Fields(text) {
                local[word]++
            }
            mu.Lock()
            for k, v := range local {
                total[k] += v
            }
            mu.Unlock()
        }(seg)
    }
    wg.Wait()
    return total
}
```
Each goroutine builds a local map (no contention), then merges into the shared map under a lock (brief critical section).

---

**C3. Detect a data race**

What is wrong with this code and how do you fix it?

```go
var hits int

func handler(w http.ResponseWriter, r *http.Request) {
    hits++
    fmt.Fprintf(w, "hits: %d", hits)
}
```

A: `hits++` is a read-modify-write on a shared variable with no synchronization — data race under concurrent requests.

Fix with atomic or mutex:
```go
var hits int64

func handler(w http.ResponseWriter, r *http.Request) {
    n := atomic.AddInt64(&hits, 1)
    fmt.Fprintf(w, "hits: %d", n)
}
```
`sync/atomic` operations are lock-free and faster than mutex for simple counters.
