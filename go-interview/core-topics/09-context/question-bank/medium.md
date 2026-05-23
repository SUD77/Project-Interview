# Context — Medium Questions

---

**Q1. What is the difference between `WithCancel`, `WithTimeout`, and `WithDeadline`?**

A:
- **`WithCancel`** — manual cancellation. You call the returned `cancel()` function.
- **`WithTimeout(parent, d)`** — auto-cancels after duration `d`. Equivalent to `WithDeadline(parent, time.Now().Add(d))`.
- **`WithDeadline(parent, t)`** — auto-cancels at absolute time `t`.

All three return a new context and a `cancel` function. Always call cancel — even for timeout/deadline contexts, calling cancel early releases resources.

```go
// timeout
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
defer cancel()

// deadline
ctx, cancel := context.WithDeadline(ctx, time.Now().Add(5*time.Second))
defer cancel()
```

Check which fired: `ctx.Err()` returns `context.DeadlineExceeded` or `context.Canceled`.

---

**Q2. What is `context.WithValue`? What are its anti-patterns?**

A: Attaches a key-value pair to the context, propagating it through the call chain.

```go
type ctxKey string
ctx = context.WithValue(ctx, ctxKey("requestID"), "abc-123")

// Later:
id := ctx.Value(ctxKey("requestID")).(string)
```

**Anti-patterns:**
1. Using built-in types (string, int) as keys — risks collisions across packages. Always use a private custom type.
2. Storing function parameters in context — pass them as regular args instead
3. Overusing for "global state" — context values are for cross-cutting concerns (trace IDs, auth tokens), not business logic

---

**Q3. How does context cancellation propagate?**

A: Contexts form a tree. When a parent is cancelled, **all children and descendants** are cancelled automatically. Cancellation flows down, never up.

```
Background
  └── WithCancel (A)
        ├── WithTimeout (B)  ← cancelled when A is cancelled
        └── WithValue (C)    ← cancelled when A is cancelled
```

Cancelling B does not affect A or C.

---

## Coding Questions

---

**C1. Request ID in context**

Define a typed key. Store and retrieve a request ID from context.

A:
```go
type contextKey string

const requestIDKey contextKey = "requestID"

func WithRequestID(ctx context.Context, id string) context.Context {
    return context.WithValue(ctx, requestIDKey, id)
}

func GetRequestID(ctx context.Context) string {
    if id, ok := ctx.Value(requestIDKey).(string); ok {
        return id
    }
    return ""
}
```
Using a private type for the key prevents any other package from accidentally using the same key.

---

**C2. Context-aware HTTP client**

Write `FetchURL(ctx context.Context, url string) ([]byte, error)` that respects context cancellation.

A:
```go
func FetchURL(ctx context.Context, url string) ([]byte, error) {
    req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
    if err != nil {
        return nil, err
    }
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    return io.ReadAll(resp.Body)
}
```
`NewRequestWithContext` binds the context to the request — if ctx is cancelled, the HTTP call is aborted.

---

**C3. Timeout check in goroutine**

Write a goroutine that does periodic work and stops when ctx is cancelled or times out.

A:
```go
func periodicWorker(ctx context.Context, interval time.Duration, fn func()) {
    ticker := time.NewTicker(interval)
    defer ticker.Stop()
    for {
        select {
        case <-ticker.C:
            fn()
        case <-ctx.Done():
            fmt.Println("worker stopped:", ctx.Err())
            return
        }
    }
}
```
