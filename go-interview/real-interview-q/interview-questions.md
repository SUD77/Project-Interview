# Go Interview Questions — Comprehensive Guide

> Organized by topic, difficulty, and company where data is available.
> Focus: real questions that appear in actual interviews.

---

## Company Focus Legend
- **G** = Google
- **U** = Uber
- **D** = Dropbox
- **CF** = Cloudflare
- **HC** = HashiCorp

---

## 80/20 Priority Guide

| Priority | Topics | Coverage |
|----------|--------|----------|
| P1 — Do first | Goroutines, Channels, Interfaces, Slices internals, Error handling | ~60% of all Go interviews |
| P2 — Week 2 | Value/Pointer receivers, sync package, Context, Closures trap | ~20% additional |
| P3 — Senior level | Escape analysis, Generics, pprof, Race detection, Patterns | Remaining 20% |

---

## 1. Goroutines & Concurrency

### Beginner
- What is a goroutine? How is it different from an OS thread? **[G, U]**
- What is the memory footprint of a goroutine vs a thread? *(~2KB stack vs ~1MB)*
- How do you create a goroutine?
- What happens if the main goroutine exits while other goroutines are running?

### Intermediate
- What is `GOMAXPROCS`? What does it control? **[G, CF]**
- How do you prevent goroutine leaks? **[U, CF]**
- What is the GMP model (G = goroutine, M = OS thread, P = processor)? **[G, CF]**
- How does Go schedule goroutines? (cooperative + preemptive since Go 1.14) **[G]**

### Advanced
- Explain work-stealing in the Go scheduler. **[G]**
- What triggers goroutine preemption? **[G, CF]**
- When can goroutines cause high latency spikes and how do you diagnose? **[U, CF]**

### Gotcha Code
```go
// Q: What gets printed?
func main() {
    for i := 0; i < 5; i++ {
        go func() {
            fmt.Println(i)
        }()
    }
    time.Sleep(time.Second)
}
// A: Likely prints 5,5,5,5,5 — all goroutines share the same `i` variable.
// Fix: pass i as argument → go func(i int) { fmt.Println(i) }(i)
```

```go
// Q: What happens here?
func main() {
    ch := make(chan int)
    go func() { ch <- 1 }()
    // main returns without reading
}
// A: Goroutine leaks — it blocks forever trying to send. No deadlock
// because main exits, but the goroutine is leaked.
```

---

## 2. Channels

### Beginner
- What is the difference between buffered and unbuffered channels? **[D, CF]**
- What happens when you send to a closed channel? *(panic)*
- What happens when you receive from a closed channel? *(returns zero value + false)*
- What is `select` and how does it work?

### Intermediate
- What is a nil channel? What happens if you send/receive on it? *(blocks forever — useful in select to disable a case)* **[G]**
- How do you implement a timeout on a channel receive? **[CF, U]**
- Explain the fan-out / fan-in pattern. **[G, HC]**
- What is the `done` channel pattern? **[G]**
- How do you close a channel safely when multiple goroutines write to it?

### Advanced
- Explain the internal implementation of a channel (ring buffer + mutex + goroutine queues). **[G, CF]**
- How do you implement a worker pool with channels? **[U, HC]**
- What is the memory cost of channels vs `sync.Mutex`? **[CF]**

### Gotcha Code
```go
// Q: What happens?
ch := make(chan int, 1)
ch <- 1
ch <- 2  // What does this line do?
// A: Deadlock — buffer is full (size 1), no goroutine is reading.
```

```go
// Q: Does this cause a deadlock?
var ch chan int
ch <- 1
// A: Yes — sending on nil channel blocks forever → deadlock.
```

```go
// Q: What does this select do when both channels are ready?
select {
case v := <-ch1:
    fmt.Println("ch1", v)
case v := <-ch2:
    fmt.Println("ch2", v)
}
// A: Picks one uniformly at random — Go's select is non-deterministic
// when multiple cases are ready.
```

```go
// Q: How do you use nil channel to disable a select case?
var ch chan int  // nil
select {
case v := <-ch:  // This case is permanently skipped
    fmt.Println(v)
case <-time.After(1 * time.Second):
    fmt.Println("timeout")
}
// A: nil channel receive blocks forever, so select always picks the other case.
// Useful when you want to "turn off" a case conditionally.
```

---

## 3. Sync Package

### Intermediate
- What is `sync.Mutex` vs `sync.RWMutex`? When do you use each? **[G, U]**
- What is `sync.WaitGroup`? How does it work? **[G, HC]**
- What is `sync.Once`? Give a real use case. *(singleton initialization)* **[G]**
- What is `sync.Map`? When would you use it over a regular map + mutex? **[U, CF]**

### Advanced
- What are atomic operations (`sync/atomic`)? When are they faster than mutex? **[G, CF]**
- What is `sync.Pool`? Why is it useful? **[CF, U]**
- What is a deadlock? How does it happen in Go? How do you detect it? **[G, U]**
- How does `-race` flag work? What does it detect? **[G, U, CF]**

### Gotcha Code
```go
// Q: What's wrong with this code?
var mu sync.Mutex
var counter int

func increment() {
    go func() {
        mu.Lock()
        counter++
        mu.Unlock()
    }()
}
// A: Goroutine leak risk — if this function is called many times without
// waiting. Also, no WaitGroup to know when goroutines finish.
```

---

## 4. Interfaces

### Beginner
- What is an interface in Go? How does it differ from Java/C#? **[G, D]**
- What is implicit implementation? (no `implements` keyword) **[G]**
- Can you call a pointer receiver method on a value type? *(no — but Go auto-dereferences variables, not interface values)*

### Intermediate
- Explain the empty interface `interface{}` (or `any`). **[G, HC]**
- What is a type assertion? What is a type switch? **[CF, D]**
- Can you assign `[]string` to `[]interface{}`? Why not? **[G]** *(different memory layouts)*
- What is the difference between `(T)(nil)` and a nil interface? **[G, CF]**

### Advanced
- Explain how interface values are stored in memory (type pointer + value pointer). **[G]**
- What is the performance cost of interface method dispatch vs direct call? **[CF]**
- How does Go implement duck typing at runtime? **[G]**

### Gotcha Code
```go
// Q: What does this print?
var r io.Reader  // nil interface
if r == nil {
    fmt.Println("nil")
} else {
    fmt.Println("not nil")
}
// A: "nil" — the interface itself is nil (no type, no value).
```

```go
// Q: What does this print? (classic gotcha)
type MyError struct{}
func (e *MyError) Error() string { return "error" }

func getError() error {
    var err *MyError = nil
    return err  // returns non-nil error!
}

func main() {
    err := getError()
    if err == nil {
        fmt.Println("no error")
    } else {
        fmt.Println("got error")  // This prints!
    }
}
// A: "got error" — the interface holds (*MyError, nil). The interface value
// itself is NOT nil because it has a type. This is one of Go's most common bugs.
// Fix: return nil directly, not a typed nil.
```

```go
// Q: Does this compile?
type Reader interface { Read([]byte) error }
type MyReader struct{}
func (r *MyReader) Read(b []byte) error { return nil }

var r Reader = MyReader{}  // error or not?
// A: Compile error — MyReader (value type) doesn't implement Reader.
// *MyReader does. Fix: var r Reader = &MyReader{}
```

---

## 5. Slices

### Beginner
- What is the difference between an array and a slice? **[G, U, D]**
- What are `len` and `cap` of a slice?
- What is the zero value of a slice? *(nil — len=0, cap=0)*

### Intermediate
- Explain slice internals (3-word header: pointer + len + cap). **[G, CF]**
- What happens to the backing array when you `append` beyond capacity? **[G, CF]**
- Explain the capacity growth strategy. *(roughly doubles for small slices, ~1.25x for large)* **[G]**
- How can reslicing cause a memory leak? **[G, U]**

### Advanced
- What is the three-index slice `s[low:high:max]`? When would you use it? **[G]**
- How do you safely copy a portion of a large slice without holding the backing array? **[U]**

### Gotcha Code
```go
// Q: What do both print?
s := []int{1, 2, 3}
s2 := s[1:]
s2[0] = 999
fmt.Println(s)   // ?
fmt.Println(s2)  // ?
// A: [1 999 3] and [999 3] — they share the same backing array.
```

```go
// Q: What about after append?
a := []int{1, 2, 3}
b := a
b = append(b, 4)
a[0] = 999
fmt.Println(a)  // [999 2 3]
fmt.Println(b)  // [1 2 3 4]
// A: After append, b gets a new backing array (capacity was 3, needed 4).
// Changes to a no longer affect b and vice versa.
```

```go
// Q: Memory leak — what's the problem?
func processLargeData(data []byte) []byte {
    return data[:10]  // returns small slice
}
// A: The returned slice still holds a reference to the full backing array.
// The GC cannot free the large array.
// Fix: return append([]byte{}, data[:10]...)  — forces a new allocation
```

---

## 6. Maps

### Beginner
- What is the zero value of a map? *(nil — reads work, writes panic)*
- How do you check if a key exists in a map?
- Is it safe to delete from a map while iterating? *(yes in Go)*

### Intermediate
- Are maps thread-safe? **[G, U, CF]** *(No — concurrent reads are OK, concurrent read+write is a race condition)*
- What are the options for concurrent map access? (`sync.Mutex`, `sync.RWMutex`, `sync.Map`) **[U]**
- Why is map iteration order non-deterministic in Go? **[G]**

### Gotcha Code
```go
// Q: What happens?
var m map[string]int
m["key"] = 1  // panic!
// A: Writing to nil map panics. Must initialize: m = make(map[string]int)

// But reading from nil map is safe:
v := m["key"]  // returns 0, no panic
```

---

## 7. Error Handling

### Beginner
- How do you handle errors in Go? **[G, U, D, HC]**
- What is the difference between `panic` and returning an error? **[CF, HC]**
- When should you use `panic`? *(only for unrecoverable programmer errors)*

### Intermediate
- Explain `errors.Is()` and `errors.As()` (Go 1.13+). **[G, CF]**
- How do you create custom error types? **[U, HC]**
- What are sentinel errors? Give an example. *(`io.EOF`, `sql.ErrNoRows`)* **[G]**
- What is the `%w` verb and when do you use it? **[G, CF]**

### Advanced
- How do you propagate errors from goroutines? **[G, U]** *(channels, errgroup)*
- What is `golang.org/x/sync/errgroup`? **[U, HC]**

### Gotcha Code
```go
// Q: Is this a nil error or not?
var err error = (*MyError)(nil)
if err == nil {
    fmt.Println("nil")
} else {
    fmt.Println("not nil")  // This prints!
}
// A: "not nil" — the interface has a concrete type set, so it's non-nil
// even though the underlying pointer is nil. Same as the interface gotcha above.
```

---

## 8. Defer, Panic, Recover

### Beginner
- What does `defer` do? In what order do deferred functions run? *(LIFO)* **[G, U]**
- What is `recover()`? Where must it be called? *(inside a deferred function)*

### Intermediate
- Can deferred functions modify named return values? **[G, CF]**
- What is the performance cost of `defer`? *(negligible since Go 1.14 inline optimization)*  **[U]**
- What are the common use cases for `defer`? *(file.Close, mu.Unlock, span.End)*

### Advanced
- When should you avoid `defer` in a hot loop? **[CF]**

### Gotcha Code
```go
// Q: What does this return?
func test() (x int) {
    defer func() {
        x = 42
    }()
    return 10
}
// A: Returns 42 — the named return variable `x` is set to 10 by return,
// then the deferred function changes it to 42. Named returns are addressable.
```

```go
// Q: What does this return?
func test() int {
    x := 10
    defer func() {
        x = 42  // modifies local x, not the return value
    }()
    return x
}
// A: Returns 10 — `x` is a local variable, not a named return.
// The defer modifies the local copy but not the already-copied return value.
```

```go
// Q: What's wrong with defer in a loop?
for _, f := range files {
    defer f.Close()  // All closes happen when function returns, not each iteration!
}
// A: All defers accumulate and run at function exit. For loops, wrap in a
// function: func() { defer f.Close(); process(f) }()
```

---

## 9. Value vs Pointer Receivers

> The #1 interview question about Go methods. **[G, U, HC, CF]**

### Rules
1. Use **pointer receiver** when: method needs to mutate the struct, struct is large (avoid copy), struct has a mutex or similar.
2. Use **value receiver** when: method is read-only, struct is small and cheap to copy, value is a basic type or small immutable struct.
3. **Consistency rule**: if any method on a type uses pointer receiver, all methods should (for consistent interface implementation).

### Intermediate
- Does a value type implement an interface that has pointer receiver methods? *(No)*
- Does a pointer type implement an interface with value receiver methods? *(Yes — pointer types have value method set + pointer method set)*

### Gotcha Code
```go
// Q: Does this compile?
type Counter struct{ n int }
func (c *Counter) Inc() { c.n++ }
func (c Counter) Value() int { return c.n }

type Incrementer interface { Inc() }
var i Incrementer = Counter{}  // Compile error or not?
// A: Compile error — Counter (value) doesn't implement Incrementer
// because Inc() has a pointer receiver.
// Fix: var i Incrementer = &Counter{}
```

---

## 10. Closures

### Intermediate
- What is a closure? **[G, D]**
- What is the loop variable capture trap? **[G, U]**

### Gotcha Code
```go
// Q: What does this print?
funcs := make([]func(), 5)
for i := 0; i < 5; i++ {
    funcs[i] = func() { fmt.Println(i) }
}
for _, f := range funcs {
    f()
}
// A: 5, 5, 5, 5, 5 — all closures capture the same variable `i`,
// which is 5 after the loop ends.
// Fix: funcs[i] = func(i int) func() { return func() { fmt.Println(i) } }(i)
// Or in Go 1.22+: loop variable is per-iteration scoped (behavior changed).
```

---

## 11. Context Package

### Intermediate
- What is the `context` package used for? **[G, CF]**
- What is the difference between `context.WithCancel`, `context.WithTimeout`, `context.WithDeadline`? **[G, U]**
- How do you propagate cancellation across goroutines? **[G]**
- What is `context.WithValue`? What are its anti-patterns? **[G, HC]**

### Advanced
- Why should context always be the first parameter? *(convention, not enforced)*
- Why should you never store context in a struct? **[G]**
- What happens if you don't cancel a context created with `WithCancel`? *(goroutine/memory leak)*

### Gotcha Code
```go
// Q: What's wrong with this pattern?
type Server struct {
    ctx context.Context  // storing context in struct
}
// A: Context is for request-scoped cancellation — it should flow through
// function call chains, not be stored. If stored, you lose the ability
// to cancel it per-request.
```

---

## 12. Memory Management

### Intermediate
- What is escape analysis? How does the compiler decide stack vs heap? **[G, CF]**
- What causes a variable to escape to the heap? *(returned pointer, interface boxing, closures capturing it)*
- How does Go's garbage collector work? (tricolor mark-and-sweep) **[G, CF]**

### Advanced
- What are stop-the-world pauses in Go's GC? How does Go minimize them? **[G]**
- How do you use `go build -gcflags="-m"` to check escape analysis? **[G, CF]**
- What is `pprof` and how do you use it? **[G, CF, U]**
- What is `sync.Pool` and when does it help GC pressure? **[CF, U]**

---

## 13. make vs new

> Commonly asked beginner/intermediate question. **[G, U]**

```go
// new(T) — allocates zeroed T, returns *T
p := new(int)     // *int pointing to 0
s := new([]int)   // *[]int pointing to nil slice

// make(T, ...) — only for slice, map, chan; returns initialized T (not pointer)
s := make([]int, 5, 10)       // slice: len=5, cap=10
m := make(map[string]int)     // initialized (usable) map
ch := make(chan int, 1)        // buffered channel
```

**Key difference:** `make` returns the type itself (initialized), `new` returns a pointer to a zeroed value.

---

## 14. init() Function

### Intermediate
- What is `init()`? When is it called? **[U]**
- Can you have multiple `init()` functions in one file? *(yes)*
- In what order do `init()` functions across packages run? *(dependency order, then file order)*
- Can you call `init()` explicitly? *(no)*

---

## 15. Type System

### Intermediate
- What is the difference between type alias and type definition? **[G]**
  ```go
  type Celsius float64     // new type — methods, conversions needed
  type MyFloat = float64   // alias — exactly the same type
  ```
- What is a type assertion vs a type conversion?
- Explain type switches.

---

## 16. Generics (Go 1.18+)

### Intermediate
- What is the syntax for a generic function? **[G, D]**
- What are constraints? What is `comparable`? `any`? **[G]**
- What is the difference between `any` and `interface{}`? *(just an alias since Go 1.18)*

### Advanced
- When should you use generics vs interface? **[G]**
- What are the performance implications of generics? *(GC shapes — may share code)*

```go
// Generic function example
func Map[T, U any](s []T, f func(T) U) []U {
    result := make([]U, len(s))
    for i, v := range s {
        result[i] = f(v)
    }
    return result
}
```

---

## 17. Testing

### Beginner
- What is the naming convention for test files and functions? **[G, D, HC]**
- What is `t.Fatal` vs `t.Error`? *(Fatal stops the test, Error continues)*

### Intermediate
- What is a table-driven test? Write an example. **[G]**
- How do you write a benchmark? **[G, CF]**
- What is `testify` and when would you use it? **[U, D]**

---

## 18. Concurrency Patterns (Design Patterns)

### Worker Pool **[U, HC]**
```go
func workerPool(jobs <-chan int, results chan<- int, workers int) {
    var wg sync.WaitGroup
    for i := 0; i < workers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for j := range jobs {
                results <- process(j)
            }
        }()
    }
    wg.Wait()
    close(results)
}
```

### Pipeline **[G, HC]**
```go
func generator(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range nums { out <- n }
        close(out)
    }()
    return out
}

func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in { out <- n * n }
        close(out)
    }()
    return out
}
```

### Fan-Out / Fan-In **[G, CF]**
```go
func merge(cs ...<-chan int) <-chan int {
    var wg sync.WaitGroup
    merged := make(chan int)
    output := func(c <-chan int) {
        defer wg.Done()
        for v := range c { merged <- v }
    }
    wg.Add(len(cs))
    for _, c := range cs { go output(c) }
    go func() { wg.Wait(); close(merged) }()
    return merged
}
```

---

## 19. Strings & Runes

### Intermediate
- What is the difference between `byte` and `rune`? **[G, D]**
- Why is iterating a string with index different from `range`? *(index gives bytes, range gives runes)*
- What is `strings.Builder`? Why use it over `+` concatenation? *(avoids O(n²) allocations)*

```go
// Iterating bytes vs runes
s := "héllo"
for i := 0; i < len(s); i++ {
    fmt.Println(s[i])  // prints bytes, é is 2 bytes
}
for i, r := range s {
    fmt.Println(i, r)  // prints rune + byte offset
}
```

---

## 20. Common Gotchas Summary

| Gotcha | The Trap | The Fix |
|--------|----------|---------|
| Loop variable capture in goroutine | All goroutines share the same variable | Pass as argument |
| Typed nil interface | `(*T)(nil)` is not nil when stored in interface | Return `nil` directly |
| Slice memory leak | Small reslice holds large backing array | `append([]T{}, s[:n]...)` |
| defer in loop | Defers accumulate until function returns | Wrap loop body in closure |
| Named return + defer | Defer can change named return value | Intentional — document it |
| Map write without make | Writing to nil map panics | Always `make(map[K]V)` |
| Send on closed channel | Always panics | Only sender closes; use sync |
| Struct value receiver for mutex | Copies mutex, breaks locking | Always use pointer receiver with mutex |

---

## Interview Question Bank by Company

### Google (depth on internals)
1. Explain the GMP scheduler model
2. How does escape analysis decide stack vs heap?
3. Walk me through what happens when you call a method on an interface value
4. What is the tricolor GC algorithm?
5. Can you assign `[]ConcreteType` to `[]interface{}`? Why?
6. What is the nil interface vs interface with nil concrete value?
7. Implement a concurrent-safe cache with TTL

### Uber (concurrency & production reliability)
1. How do you prevent goroutine leaks in a long-running service?
2. Explain the difference between `sync.Mutex` and `sync.RWMutex`
3. How do you propagate errors from a goroutine back to the parent?
4. What is `errgroup`? Implement fan-out with error collection
5. Describe how you'd implement rate limiting in Go
6. What causes a data race? Show a code example and fix it

### Dropbox (systems & interfaces)
1. Explain slice internals and how capacity growth works
2. What is the difference between value and pointer receiver? How does it affect interface satisfaction?
3. Design a file processing pipeline using channels
4. Explain `errors.Is` vs `errors.As`

### Cloudflare (performance & systems)
1. How does `pprof` work? Walk me through profiling a CPU-heavy service
2. When would you use `sync.Pool`? What problem does it solve?
3. Explain channel internals (ring buffer, goroutine queues)
4. How do you tune `GOMAXPROCS` for a CPU-bound vs I/O-bound service?
5. What are stop-the-world pauses and how does Go minimize them?

### HashiCorp (systems design & error handling)
1. Design a retry mechanism with exponential backoff and context cancellation
2. How do you structure Go packages for testability?
3. What are sentinel errors and when do you use them?
4. Implement a worker pool that handles errors gracefully
