# Context — Easy Questions

---

**Q1. What is the `context` package for?**

A: Carries request-scoped values, cancellation signals, and deadlines across API boundaries and goroutines. Solves: "how do I stop all goroutines started for this request when it's cancelled?"

Three things context carries:
1. **Cancellation** — signal to stop work
2. **Deadline/timeout** — automatic cancellation after a time
3. **Values** — request-scoped metadata (request ID, auth token)

---

**Q2. What are the four ways to create a context?**

A:
```go
context.Background()   // root context — use at top-level (main, tests, server entry)
context.TODO()         // placeholder — use when you're not sure yet which context to use

context.WithCancel(parent)              // returns ctx + cancel func
context.WithTimeout(parent, duration)   // auto-cancels after duration
context.WithDeadline(parent, time)      // auto-cancels at absolute time
context.WithValue(parent, key, value)   // adds a value
```

---

**Q3. What is the convention for context in function signatures?**

A: Always the **first parameter**, named `ctx`:

```go
func FetchUser(ctx context.Context, id int) (*User, error)
```

Never store context in a struct — it's request-scoped and must flow through the call chain explicitly.

---

**Q4. What happens if you forget to call cancel()?**

A: The context and all resources associated with it (goroutines waiting on `ctx.Done()`, timers) are not released until the parent context is cancelled. This is a **goroutine/memory leak**.

```go
ctx, cancel := context.WithCancel(parent)
defer cancel()  // always call cancel — even if WithTimeout would expire it anyway
```

Always `defer cancel()` immediately after creating a cancellable context.

---

## Coding Questions

---

**C1. Context-aware worker loop**

Write `DoWork(ctx context.Context) error` that loops doing work until ctx is cancelled.

A:
```go
func DoWork(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
            doOneUnit()
        }
    }
}
```
The `default` case makes this non-blocking — keeps working unless context is done.

---

**C2. HTTP handler with timeout**

Write an HTTP handler that has a 500ms timeout for its DB call.

A:
```go
func handler(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
    defer cancel()

    user, err := fetchUserFromDB(ctx, r.URL.Query().Get("id"))
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {
            http.Error(w, "request timeout", http.StatusGatewayTimeout)
            return
        }
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(user)
}
```

---

**C3. Cancel when done**

Show parent cancellation propagating to a child:

A:
```go
parent, cancelParent := context.WithCancel(context.Background())
child, cancelChild := context.WithCancel(parent)
defer cancelChild()

cancelParent()  // cancels parent

select {
case <-child.Done():
    fmt.Println("child also cancelled:", child.Err())  // context canceled
}
```
Cancellation flows **downward** — from parent to all children. Children cannot cancel their parent.
