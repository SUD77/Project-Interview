# Sync Basics — Hard Questions

---

**Q1. What is `sync.Pool`? When does it help?**

A: A pool of reusable objects. Get retrieves an object from the pool (or creates one); Put returns it. Reduces GC pressure by reusing allocations.

```go
var bufPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

func process(data []byte) string {
    buf := bufPool.Get().(*bytes.Buffer)
    buf.Reset()
    defer bufPool.Put(buf)

    buf.Write(data)
    return buf.String()
}
```

Gotcha: Pool objects may be evicted by GC at any time. Never store objects you can't afford to lose. Best for short-lived, frequently allocated objects (buffers, scratch structs).

---

**Q2. When are atomic operations better than a mutex?**

A: For simple operations on a single value (increment, compare-and-swap, load, store). Atomics are lock-free — no blocking, no goroutine context switch.

```go
var counter int64

// Atomic — faster for single-value counters
atomic.AddInt64(&counter, 1)

// Mutex — needed when protecting multiple values or complex logic
mu.Lock()
counter++
other++
mu.Unlock()
```

Atomics don't work for protecting multiple related values at once — you'd need a mutex to keep them consistent.

---

**Q3. What does `-race` detect? How does it work?**

A: The race detector instruments memory accesses at compile time. At runtime, it tracks every read and write and reports if two goroutines access the same memory without synchronization and at least one is a write.

```
$ go run -race main.go
WARNING: DATA RACE
Write at 0x... by goroutine N:
...
Previous read at 0x... by goroutine M:
...
```

Cost: ~5–10x slowdown, 5–10x more memory. Use in testing, not production.

---

## Coding Questions

---

**C1. Thread-safe cache with TTL**

Implement a simple in-memory cache where entries expire after a duration.

A:
```go
type entry struct {
    value     interface{}
    expiresAt time.Time
}

type TTLCache struct {
    mu    sync.RWMutex
    items map[string]entry
}

func NewTTLCache() *TTLCache {
    return &TTLCache{items: make(map[string]entry)}
}

func (c *TTLCache) Set(key string, value interface{}, ttl time.Duration) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.items[key] = entry{value: value, expiresAt: time.Now().Add(ttl)}
}

func (c *TTLCache) Get(key string) (interface{}, bool) {
    c.mu.RLock()
    e, ok := c.items[key]
    c.mu.RUnlock()
    if !ok || time.Now().After(e.expiresAt) {
        return nil, false
    }
    return e.value, true
}
```

---

**C2. sync.Pool for buffer reuse**

Write a `JSONEncoder` that reuses `bytes.Buffer` from a pool to avoid allocations on every encode.

A:
```go
var bufPool = sync.Pool{
    New: func() interface{} { return new(bytes.Buffer) },
}

func EncodeJSON(v interface{}) ([]byte, error) {
    buf := bufPool.Get().(*bytes.Buffer)
    buf.Reset()
    defer bufPool.Put(buf)

    if err := json.NewEncoder(buf).Encode(v); err != nil {
        return nil, err
    }
    result := make([]byte, buf.Len())
    copy(result, buf.Bytes())
    return result, nil
}
```
Must `copy` before returning — the buffer goes back to the pool and will be reused.

---

**C3. Deadlock — identify and fix**

```go
func transfer(from, to *Account, amount int) {
    from.mu.Lock()
    to.mu.Lock()
    from.balance -= amount
    to.balance += amount
    from.mu.Unlock()
    to.mu.Unlock()
}
```

If two goroutines call `transfer(A, B, 100)` and `transfer(B, A, 50)` simultaneously, they deadlock. Fix:

A:
```go
func transfer(from, to *Account, amount int) {
    // consistent lock ordering by address prevents deadlock
    first, second := from, to
    if uintptr(unsafe.Pointer(from)) > uintptr(unsafe.Pointer(to)) {
        first, second = to, from
    }
    first.mu.Lock()
    defer first.mu.Unlock()
    second.mu.Lock()
    defer second.mu.Unlock()

    from.balance -= amount
    to.balance += amount
}
```
Always acquire locks in a consistent global order. Both goroutines will acquire the same lock first, eliminating the circular wait.
