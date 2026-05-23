# Defer & Panic — Medium Questions

---

**Q1. Can deferred functions modify named return values?**

A: Yes. Deferred functions run after the return expression is evaluated but before the function actually returns. If the return variable is named, the deferred function can modify it.

```go
func f() (x int) {        // named return
    defer func() {
        x = 42            // overrides the return value
    }()
    return 10             // sets x = 10, then defer runs and sets x = 42
}
fmt.Println(f())          // 42
```

Compare with unnamed return:
```go
func g() int {
    x := 10
    defer func() {
        x = 42  // modifies local x, not the return value
    }()
    return x    // copies x (10) to return slot, then defer runs — too late
}
fmt.Println(g())  // 10
```

---

**Q2. What is the problem with `defer` in a loop?**

A: Deferred calls accumulate until the **function** returns, not each iteration. If the loop runs many times, you hold resources (file handles, locks) much longer than needed.

```go
// BAD — all files stay open until processAll returns
func processAll(paths []string) {
    for _, p := range paths {
        f, _ := os.Open(p)
        defer f.Close()  // deferred, not closed per iteration
        process(f)
    }
}

// FIX — close per iteration by wrapping in a closure
func processAll(paths []string) {
    for _, p := range paths {
        func(path string) {
            f, _ := os.Open(path)
            defer f.Close()  // runs when anonymous func returns
            process(f)
        }(p)
    }
}
```

---

**Q3. What is the difference between `defer f()` and `defer func() { f() }()`?**

A:
- `defer f()` — evaluates `f`'s arguments **now** (at the defer statement)
- `defer func() { f() }()` — a closure; `f` is called at defer-time, with any variables captured by reference

```go
x := 1
defer fmt.Println(x)           // prints 1 (x captured now)
defer func() { fmt.Println(x) }() // prints 100 (x captured by reference)
x = 100
```

---

## Coding Questions

---

**C1. Named return + defer — what prints?**

```go
func double(n int) (result int) {
    defer func() {
        result *= 2
    }()
    result = n
    return
}
fmt.Println(double(5))
```

A: Prints `10`. `result = 5` is set, then defer runs and multiplies by 2. Named return variables are part of the function's scope, visible to deferred closures.

---

**C2. Mutex unlock with defer**

Show the idiomatic way to lock a mutex and ensure it's unlocked even on early return.

A:
```go
func (s *SafeCounter) increment() {
    s.mu.Lock()
    defer s.mu.Unlock()  // always unlocks, even if a panic occurs below
    s.n++
}
```
Without defer, every early return path needs an explicit `Unlock()`. With defer, one line covers all paths.

---

**C3. HTTP middleware with recover**

Write an HTTP middleware that recovers from panics and returns a 500 error:

A:
```go
func RecoverMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if rec := recover(); rec != nil {
                log.Printf("panic recovered: %v", rec)
                http.Error(w, "Internal Server Error", http.StatusInternalServerError)
            }
        }()
        next.ServeHTTP(w, r)
    })
}
```
Standard pattern in Go web servers — wrap handlers so a panicking handler doesn't crash the whole server.
