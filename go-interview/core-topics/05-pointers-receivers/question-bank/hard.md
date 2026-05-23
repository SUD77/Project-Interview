# Pointers & Receivers — Hard Questions

---

**Q1. Why does Go have pointers but no pointer arithmetic?**

A: Pointers allow efficient in-place mutation and sharing without copying. Pointer arithmetic is excluded because:
1. It would break the garbage collector — the GC needs to track all pointers to manage memory; arithmetic could create untracked pointers
2. It's a major source of memory safety bugs in C/C++

Go achieves the same goals (e.g. efficient array traversal) using slices, which are safe wrappers over pointers.

---

**Q2. What is escape analysis? How does it relate to pointers?**

A: The compiler decides whether a variable lives on the **stack** or **heap**. A variable *escapes* to the heap when:
- Its address is returned or stored in a longer-lived location
- It's stored in an interface (boxing)
- A closure captures it
- It's too large for the stack

```go
func newCounter() *Counter {
    c := Counter{}  // c escapes to heap — its address is returned
    return &c
}
```

Heap allocations increase GC pressure. Use `go build -gcflags="-m"` to see escape decisions.

---

**Q3. What does this print?**

```go
type Counter struct{ n int }
func (c *Counter) Inc() { c.n++ }

type Incrementer interface{ Inc() }

func increment(i Incrementer) {
    i.Inc()
}

func main() {
    c := Counter{}
    increment(&c)
    fmt.Println(c.n)
}
```

A: Prints `1`. `&c` is passed as an `Incrementer`. Inside `increment`, `i.Inc()` calls the pointer receiver method on `c`. The change is visible in main because `&c` points to the original `c`.

---

## Coding Questions

---

**C1. Safe struct with mutex — pointer receiver**

Implement a thread-safe counter. Show why value receiver breaks it.

A:
```go
type SafeCounter struct {
    mu sync.Mutex
    n  int
}

// WRONG — copies the mutex on every call
// func (c SafeCounter) Inc() { c.mu.Lock(); c.n++; c.mu.Unlock() }

// CORRECT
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

**C2. Functional options with pointer receiver**

Implement `NewServer` using the functional options pattern:

A:
```go
type Server struct {
    host    string
    port    int
    timeout time.Duration
}

type Option func(*Server)

func WithHost(h string) Option    { return func(s *Server) { s.host = h } }
func WithPort(p int) Option       { return func(s *Server) { s.port = p } }
func WithTimeout(d time.Duration) Option { return func(s *Server) { s.timeout = d } }

func NewServer(opts ...Option) *Server {
    s := &Server{host: "localhost", port: 8080, timeout: 30 * time.Second}
    for _, opt := range opts {
        opt(s)
    }
    return s
}

// Usage:
srv := NewServer(WithPort(9090), WithTimeout(10*time.Second))
```
Each option is a function that takes `*Server` — pointer receiver semantics applied to functional configuration.
