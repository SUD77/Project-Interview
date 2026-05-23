# Error Handling — Hard Questions

---

**Q1. What does this print? (Typed nil trap)**

```go
type MyError struct{ msg string }
func (e *MyError) Error() string { return e.msg }

func getErr() error {
    var e *MyError
    return e
}

func main() {
    err := getErr()
    fmt.Println(err == nil)
    fmt.Println(err)
}
```

A:
```
false
<nil>
```

`err == nil` is **false** — the interface holds `(*MyError, nil)`. The type field is set, so the interface is not nil. But `fmt.Println(err)` prints `<nil>` because the underlying value is a nil pointer.

This is one of the most common real bugs in Go codebases. Fix: return `nil` directly instead of a typed nil.

---

**Q2. How do you propagate errors from goroutines?**

A: Three common patterns:

**1. Channel:**
```go
errCh := make(chan error, 1)
go func() {
    errCh <- doWork()
}()
if err := <-errCh; err != nil { ... }
```

**2. errgroup (preferred for multiple goroutines):**
```go
g, ctx := errgroup.WithContext(context.Background())
g.Go(func() error { return doWork1(ctx) })
g.Go(func() error { return doWork2(ctx) })
if err := g.Wait(); err != nil { ... }
```

`errgroup` cancels the shared context when any goroutine returns an error, stopping the others automatically.

---

**Q3. What is the problem with this pattern?**

```go
func process() error {
    f, err := os.Open("file.txt")
    if err != nil {
        return err
    }
    // ... use f
    return nil
    f.Close()  // unreachable!
}
```

A: `f.Close()` is unreachable — the function returns before it. The file handle leaks.

Fix using `defer`:
```go
func process() error {
    f, err := os.Open("file.txt")
    if err != nil {
        return err
    }
    defer f.Close()  // always runs, even on early return
    // ... use f
    return nil
}
```

Also: `f.Close()` can itself return an error — check it if writes matter:
```go
defer func() {
    if cerr := f.Close(); cerr != nil && err == nil {
        err = cerr
    }
}()
```

---

**Q4. How does `errors.Is` traverse a chain?**

A: `errors.Is(err, target)` calls `err.Is(target)` if `err` implements `Is(error) bool`, otherwise uses `==`. Then it calls `errors.Unwrap(err)` and repeats on the unwrapped error.

To make a custom error type work with `errors.Is` for semantic matching (not just equality):
```go
type TemporaryError struct{ err error }
func (e *TemporaryError) Unwrap() error { return e.err }
func (e *TemporaryError) Is(target error) bool {
    _, ok := target.(*TemporaryError)
    return ok
}
```

---

## Coding Questions

---

**C1. errgroup fan-out**

Write a function `FetchAll(urls []string) error` that fetches all URLs concurrently using `errgroup`. Cancel remaining fetches if any one fails.

A:
```go
import "golang.org/x/sync/errgroup"

func FetchAll(urls []string) error {
    g, ctx := errgroup.WithContext(context.Background())
    for _, url := range urls {
        url := url // capture loop variable
        g.Go(func() error {
            req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
            if err != nil {
                return err
            }
            resp, err := http.DefaultClient.Do(req)
            if err != nil {
                return err
            }
            defer resp.Body.Close()
            return nil
        })
    }
    return g.Wait()
}
```

---

**C2. Error chain with multiple layers**

Write `readConfig(path string) error` that wraps errors at each layer — OS read error, then parse error — and show how a caller uses `errors.As` to reach the root cause.

A:
```go
type ParseError struct{ Line int; Msg string }
func (e *ParseError) Error() string { return fmt.Sprintf("line %d: %s", e.Line, e.Msg) }

func parseConfig(data []byte) error {
    if len(data) == 0 {
        return &ParseError{Line: 1, Msg: "empty config"}
    }
    return nil
}

func readConfig(path string) error {
    data, err := os.ReadFile(path)
    if err != nil {
        return fmt.Errorf("readConfig: %w", err)
    }
    if err := parseConfig(data); err != nil {
        return fmt.Errorf("readConfig: %w", err)
    }
    return nil
}

func main() {
    err := readConfig("missing.yaml")
    var pe *ParseError
    if errors.As(err, &pe) {
        fmt.Printf("parse failure at line %d\n", pe.Line)
    } else if errors.Is(err, os.ErrNotExist) {
        fmt.Println("config file not found")
    }
}
```

---

**C3. Named return + defer for error enrichment**

Write a function that uses named returns and defer to add context to any error returned:

A:
```go
func processFile(path string) (err error) {
    defer func() {
        if err != nil {
            err = fmt.Errorf("processFile %s: %w", path, err)
        }
    }()

    f, err := os.Open(path)
    if err != nil {
        return err  // defer will wrap this
    }
    defer f.Close()
    // ... do work
    return nil
}
```
The deferred function sees the named return `err` after all return statements have set it — a powerful pattern for adding context at one central place.
