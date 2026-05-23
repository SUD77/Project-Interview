# Error Handling — Easy Questions

---

**Q1. What is the `error` interface?**

A: A built-in interface with a single method:

```go
type error interface {
    Error() string
}
```

Any type that has an `Error() string` method satisfies it. `errors.New` and `fmt.Errorf` return values that implement this interface.

---

**Q2. What is the idiomatic way to handle errors in Go?**

A: Check immediately after the call, handle or return:

```go
result, err := doSomething()
if err != nil {
    return fmt.Errorf("doSomething failed: %w", err)
}
// use result
```

Go has no exceptions. Errors are just values — they're returned, checked, and propagated explicitly.

---

**Q3. What is `panic`? When should you use it?**

A: `panic` stops the current goroutine's normal execution, unwinds the stack running deferred functions, and crashes the program unless `recover()` catches it.

Use it **only for unrecoverable programmer errors** — index out of bounds, nil pointer dereference, impossible state. Never use it as a substitute for returning an error.

```go
// OK to panic:
if config == nil {
    panic("config must not be nil")
}

// Not OK to panic:
data, err := readFile("x.txt")
if err != nil {
    panic(err)  // should return the error instead
}
```

---

**Q4. What does `recover()` do?**

A: Catches a panic and lets the program continue. Must be called inside a `defer`:

```go
func safeDiv(a, b int) (result int, err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("recovered: %v", r)
        }
    }()
    return a / b, nil
}
```

If called outside a deferred function, `recover()` returns nil and has no effect.

---

**Q5. How do you create a simple error?**

A: Two ways:

```go
// errors.New — for static messages
var ErrNotFound = errors.New("not found")

// fmt.Errorf — for dynamic messages
err := fmt.Errorf("user %d not found", userID)
```

---

## Coding Questions

---

**C1. Custom error type**

Create `ValidationError` with `Field` and `Message`. Implement `error`. Write `validate(age int) error`.

A:
```go
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation error: %s — %s", e.Field, e.Message)
}

func validate(age int) error {
    if age < 0 {
        return &ValidationError{Field: "age", Message: "must be non-negative"}
    }
    return nil
}
```

---

**C2. Retry function**

Write `Retry(n int, fn func() error) error` that calls `fn` up to `n` times, returns nil on first success, last error otherwise.

A:
```go
func Retry(n int, fn func() error) error {
    var err error
    for i := 0; i < n; i++ {
        err = fn()
        if err == nil {
            return nil
        }
    }
    return err
}
```

---

**C3. Safe panic recovery**

Write `SafeRun(fn func()) (err error)` that runs `fn` and recovers any panic, returning it as an error.

A:
```go
func SafeRun(fn func()) (err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("panic: %v", r)
        }
    }()
    fn()
    return nil
}
```
