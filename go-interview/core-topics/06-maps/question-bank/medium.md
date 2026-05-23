# Maps — Medium Questions

---

**Q1. Are maps thread-safe? What are the options for concurrent access?**

A: No. Concurrent reads are fine, but a concurrent read + write (or write + write) is a **data race** and will crash with `fatal error: concurrent map read and map write`.

Three options:
1. **`sync.Mutex`** — wrap every access with Lock/Unlock. Full control.
2. **`sync.RWMutex`** — allows multiple concurrent readers, exclusive writers. Better for read-heavy workloads.
3. **`sync.Map`** — built-in concurrent map. Best for stable key sets with infrequent writes (e.g. caches, registries).

```go
// Option 1: sync.Mutex
type SafeMap struct {
    mu sync.Mutex
    m  map[string]int
}
func (s *SafeMap) Set(k string, v int) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.m[k] = v
}
```

---

**Q2. Why is map iteration order non-deterministic?**

A: Go deliberately randomizes map iteration order starting in Go 1.0 to prevent programs from accidentally depending on a particular order (which could differ across platforms or Go versions).

If you need sorted keys:
```go
keys := make([]string, 0, len(m))
for k := range m {
    keys = append(keys, k)
}
sort.Strings(keys)
for _, k := range keys {
    fmt.Println(k, m[k])
}
```

---

**Q3. Can you use a slice as a map key?**

A: No. Map keys must be **comparable** (`==` must be defined). Slices, maps, and functions are not comparable in Go.

Valid key types: `int`, `string`, `bool`, arrays (`[N]T`), structs (if all fields are comparable), pointers.

```go
m := map[[]int]string{}  // COMPILE ERROR
m := map[[3]int]string{} // OK — arrays are comparable
```

---

## Coding Questions

---

**C1. Thread-safe map**

Implement `SafeMap` with `Set`, `Get`, `Delete` using `sync.RWMutex`.

A:
```go
type SafeMap struct {
    mu sync.RWMutex
    m  map[string]int
}

func NewSafeMap() *SafeMap {
    return &SafeMap{m: make(map[string]int)}
}

func (s *SafeMap) Set(k string, v int) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.m[k] = v
}

func (s *SafeMap) Get(k string) (int, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    v, ok := s.m[k]
    return v, ok
}

func (s *SafeMap) Delete(k string) {
    s.mu.Lock()
    defer s.mu.Unlock()
    delete(s.m, k)
}
```

---

**C2. GroupBy**

Write `GroupBy(items []string, key func(string) string) map[string][]string`.

A:
```go
func GroupBy(items []string, key func(string) string) map[string][]string {
    result := make(map[string][]string)
    for _, item := range items {
        k := key(item)
        result[k] = append(result[k], item)
    }
    return result
}

// Usage — group words by first letter:
words := []string{"apple", "ant", "banana", "avocado"}
grouped := GroupBy(words, func(s string) string {
    return string(s[0])
})
// {"a": ["apple", "ant", "avocado"], "b": ["banana"]}
```

---

**C3. Top-N most frequent**

Write `TopN(words []string, n int) []string` that returns the n most frequent words.

A:
```go
func TopN(words []string, n int) []string {
    counts := make(map[string]int)
    for _, w := range words {
        counts[w]++
    }
    type pair struct{ word string; count int }
    pairs := make([]pair, 0, len(counts))
    for w, c := range counts {
        pairs = append(pairs, pair{w, c})
    }
    sort.Slice(pairs, func(i, j int) bool {
        return pairs[i].count > pairs[j].count
    })
    result := make([]string, 0, n)
    for i := 0; i < n && i < len(pairs); i++ {
        result = append(result, pairs[i].word)
    }
    return result
}
```
