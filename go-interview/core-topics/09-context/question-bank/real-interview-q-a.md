# Context — Real Interview Questions

No answers — attempt first, then check easy/medium/hard.

---

## Theory Questions

1. What is the `context` package used for? What problems does it solve?

2. What are the four functions for creating a context?

3. What is the difference between `WithCancel`, `WithTimeout`, and `WithDeadline`?

4. What does `context.Background()` return? What about `context.TODO()`?

5. What is the convention for passing context to functions? Where in the argument list?

6. Why should you never store a context inside a struct?

7. What happens if you forget to call the `cancel` function returned by `WithCancel`?

8. What does `ctx.Done()` return? What does it signal?

9. What is `context.WithValue`? What are its anti-patterns?

10. How do you check if a context has been cancelled inside a goroutine?

11. How does context cancellation propagate to child contexts?

---

## Coding Questions — "What does this print?"

**C1.**
```go
ctx, cancel := context.WithCancel(context.Background())
cancel()
select {
case <-ctx.Done():
    fmt.Println("cancelled:", ctx.Err())
default:
    fmt.Println("not cancelled")
}
```

---

**C2.**
```go
ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
defer cancel()

select {
case <-time.After(100 * time.Millisecond):
    fmt.Println("timer fired")
case <-ctx.Done():
    fmt.Println("context done:", ctx.Err())
}
```

---

**C3.**
```go
type key string
ctx := context.WithValue(context.Background(), key("userID"), 42)
fmt.Println(ctx.Value(key("userID")))
fmt.Println(ctx.Value("userID"))  // different type
```

---

## Coding Problems — Implementation

**P1. HTTP handler with context timeout**
Write an HTTP handler that calls a slow database function but cancels it after 500ms using context.

**P2. Context-aware worker**
Write a `DoWork(ctx context.Context) error` that does work in a loop but exits when ctx is cancelled.

**P3. Request ID in context**
Define a typed key, store a request ID in context using `WithValue`, and write a `GetRequestID(ctx context.Context) string` extractor.

**P4. Cancel child when parent is cancelled**
Show how cancelling a parent context automatically cancels its child.
