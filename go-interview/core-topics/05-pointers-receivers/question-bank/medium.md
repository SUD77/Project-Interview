# Pointers & Receivers — Medium Questions

---

**Q1. Does `T` satisfy an interface with pointer receiver methods?**

A: No. `T` only has value receiver methods in its method set. `*T` has both.

```go
type Counter struct{ n int }
func (c *Counter) Inc() { c.n++ }

type Incrementer interface{ Inc() }

var i Incrementer = Counter{}   // COMPILE ERROR
var i Incrementer = &Counter{}  // OK
```

The confusion: Go auto-takes the address of addressable variables for method calls (`c.Inc()` works). But for interface assignment, the value must already have the method in its method set — no auto-addressing.

---

**Q2. What happens when you copy a struct containing a mutex?**

A: Copying a `sync.Mutex` creates a new, unlocked mutex. If one goroutine holds the original lock and another goroutine uses the copy, they're using different locks — no mutual exclusion, data race.

```go
type Safe struct {
    mu sync.Mutex
    n  int
}

s1 := Safe{}
s2 := s1  // copies the mutex — BUG

s1.mu.Lock()
// s2.mu is unlocked — completely separate
```

Fix: always pass structs containing mutexes by pointer:
```go
func use(s *Safe) { ... }
```
`go vet` will warn about copying a mutex.

---

**Q3. What is `new(T)` vs `&T{}`?**

A: Both allocate a `T` on the heap and return a `*T`.

- `new(T)` — zero-initializes `T`
- `&T{}` — also zero-initializes, but allows field initialization: `&T{Field: val}`

In practice, `&T{}` is preferred because it's more explicit and allows field initialization. `new` is rarely used except for basic types like `new(int)`.

---

## Coding Questions

---

**C1. Interface satisfaction — value vs pointer**

Why does this fail? Fix it.

```go
type Writer interface{ Write(data string) }
type File struct{ buf string }
func (f *File) Write(data string) { f.buf += data }

var w Writer = File{}  // ?
```

A: `File` (value) doesn't implement `Writer` — `Write` has a pointer receiver, so only `*File` does.

Fix: `var w Writer = &File{}`

---

**C2. Linked list append**

Implement `Append(val int)` on `*Node` that adds a new node at the end.

A:
```go
type Node struct {
    Val  int
    Next *Node
}

func (n *Node) Append(val int) {
    for n.Next != nil {
        n = n.Next
    }
    n.Next = &Node{Val: val}
}
```

Must use pointer receiver — we modify `n.Next`, changing the struct's state.

---

**C3. Why this doesn't work — and fix**

```go
type Config struct{ data map[string]string }
func (c Config) Set(k, v string) { c.data[k] = v }

cfg := Config{data: make(map[string]string)}
cfg.Set("key", "val")
fmt.Println(cfg.data["key"])  // prints "" ?
```

A: Actually this **does** work — maps are reference types, so `c.data` in the copy still points to the same map. But the method is misleading: if `Set` also needed to reassign `c.data`, it would fail.

Correct approach — use pointer receiver to be explicit about mutation:
```go
func (c *Config) Set(k, v string) { c.data[k] = v }
```
