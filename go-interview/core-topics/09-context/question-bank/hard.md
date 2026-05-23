# Context — Hard Questions

---

**Q1. Why should you never store a context in a struct?**

A: Context is **request-scoped** — it represents the lifetime of one request/operation. Storing it in a struct breaks this in two ways:

1. **Staleness** — the struct may outlive the request. A cancelled context stored in a struct would incorrectly cancel future operations.
2. **API clarity** — passing context as a parameter makes the flow explicit and lets callers control cancellation per-call. A struct field hides this.

```go
// BAD
type Server struct {
    ctx context.Context  // which request? for how long?
}

// GOOD — context flows per call
func (s *Server) Handle(ctx context.Context, req *Request) error {
    return s.db.Query(ctx, req.Query)
}
```

Official Go docs: "Do not store Contexts inside a struct type; instead, pass a Context explicitly to each function that needs it."

---

**Q2. How does `ctx.Err()` differ from `ctx.Done()`?**

A:
- `ctx.Done()` — returns a **channel** that is closed when the context is cancelled. Use in `select` to react to cancellation.
- `ctx.Err()` — returns the **reason**: `context.Canceled` (manual cancel) or `context.DeadlineExceeded` (timeout/deadline). Returns nil if not cancelled.

```go
select {
case <-ctx.Done():
    switch ctx.Err() {
    case context.Canceled:
        return errors.New("request cancelled by client")
    case context.DeadlineExceeded:
        return errors.New("request timed out")
    }
}
```

---

**Q3. What happens when you pass a cancelled context to a function?**

A: The function (and anything it calls that respects context) will see the context as already cancelled and return `ctx.Err()` immediately — without doing any work.

This is intentional — it prevents "zombie" work from continuing after the caller has given up.

Libraries like `database/sql`, `net/http`, and `google.golang.org/grpc` all check the context before and during operations.

---

## Coding Questions

---

**C1. Context-propagated tracing**

Implement a tracing middleware that stores a trace ID in context and logs it on every DB call.

A:
```go
type traceKey struct{}

func WithTraceID(ctx context.Context, id string) context.Context {
    return context.WithValue(ctx, traceKey{}, id)
}

func TraceIDFrom(ctx context.Context) string {
    id, _ := ctx.Value(traceKey{}).(string)
    return id
}

// HTTP middleware
func TraceMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        id := r.Header.Get("X-Trace-ID")
        if id == "" {
            id = uuid.New().String()
        }
        ctx := WithTraceID(r.Context(), id)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// DB call logs the trace ID
func queryUser(ctx context.Context, id int) (*User, error) {
    log.Printf("traceID=%s querying user %d", TraceIDFrom(ctx), id)
    // ... actual query with ctx
}
```

---

**C2. Context with errgroup for parallel fetches**

Fetch multiple URLs in parallel; cancel all if any fails or times out.

A:
```go
func FetchAll(urls []string, timeout time.Duration) ([][]byte, error) {
    ctx, cancel := context.WithTimeout(context.Background(), timeout)
    defer cancel()

    g, ctx := errgroup.WithContext(ctx)
    results := make([][]byte, len(urls))

    for i, url := range urls {
        i, url := i, url
        g.Go(func() error {
            data, err := FetchURL(ctx, url)
            if err != nil {
                return fmt.Errorf("fetch %s: %w", url, err)
            }
            results[i] = data
            return nil
        })
    }

    if err := g.Wait(); err != nil {
        return nil, err
    }
    return results, nil
}
```
`errgroup.WithContext` creates a context that is cancelled when any goroutine returns an error — all other fetches abort automatically.

---

**C3. Context leak detection**

What is wrong, and how do you fix it?

```go
func handleRequest(w http.ResponseWriter, r *http.Request) {
    ctx, _ := context.WithTimeout(r.Context(), 5*time.Second)
    // note: cancel func is discarded with _

    result, err := doWork(ctx)
    // ...
}
```

A: The `cancel` function is discarded. Even though the timeout will eventually fire, the resources (goroutines waiting on `ctx.Done()`, internal timer) are held until then. If requests pile up, this leaks.

Fix:
```go
func handleRequest(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
    defer cancel()  // always release, even if timeout fires first

    result, err := doWork(ctx)
    // ...
}
```
