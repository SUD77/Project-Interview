# Error Handling — Medium Questions

---

**Q1. What are sentinel errors? When do you use them?**

A: Package-level error variables that callers compare against to identify specific error conditions.

```go
var ErrNotFound = errors.New("not found")
var ErrPermission = errors.New("permission denied")

// caller:
if errors.Is(err, ErrNotFound) {
    // handle not found
}
```

Standard library examples: `io.EOF`, `sql.ErrNoRows`, `os.ErrNotExist`.

Use sentinel errors when the caller needs to distinguish between specific error conditions and take different actions for each.

---

**Q2. What is `fmt.Errorf` with `%w`? What does wrapping do?**

A: `%w` wraps an error, preserving the original while adding context:

```go
err := fmt.Errorf("fetchUser: %w", sql.ErrNoRows)
```

The wrapped error maintains a chain. `errors.Is` and `errors.As` traverse this chain. Without `%w` (using `%v`), the original error is just formatted as a string and the chain is lost.

```go
fmt.Println(errors.Is(err, sql.ErrNoRows))  // true — chain traversal works
```

---

**Q3. What is the difference between `errors.Is` and `errors.As`?**

A:
- **`errors.Is(err, target)`** — checks if any error in the chain **equals** the target. Used for sentinel errors.
- **`errors.As(err, &target)`** — checks if any error in the chain **is of a specific type** and sets target to it. Used for custom error types.

```go
// errors.Is — sentinel check
if errors.Is(err, io.EOF) { ... }

// errors.As — type extraction
var ve *ValidationError
if errors.As(err, &ve) {
    fmt.Println(ve.Field)  // access fields of the concrete error
}
```

---

**Q4. What is the difference between `errors.New` and `fmt.Errorf`?**

A:
- `errors.New("msg")` — creates a simple error with a static message. Each call creates a distinct value.
- `fmt.Errorf("msg: %v", val)` — creates an error with a formatted message. Use `%w` to wrap another error.

```go
var ErrTimeout = errors.New("timeout")  // sentinel — one value, compare with ==

err := fmt.Errorf("connection to %s: %w", host, ErrTimeout)  // adds context
```

---

**Q5. What does this print?**

```go
var ErrNotFound = errors.New("not found")
err := fmt.Errorf("db query: %w", ErrNotFound)

fmt.Println(errors.Is(err, ErrNotFound))
fmt.Println(err == ErrNotFound)
```

A:
```
true
false
```

`errors.Is` traverses the chain — it finds `ErrNotFound` wrapped inside. Direct `==` fails because `err` is a different value (the wrapped one).

---

## Coding Questions

---

**C1. Wrapping and unwrapping errors**

Write `fetchUser(id int) error` that wraps `sql.ErrNoRows` with context. Write a caller using `errors.Is` to detect it.

A:
```go
import "database/sql"

func fetchUser(id int) error {
    // simulate no row found
    return fmt.Errorf("fetchUser id=%d: %w", id, sql.ErrNoRows)
}

func main() {
    err := fetchUser(42)
    if errors.Is(err, sql.ErrNoRows) {
        fmt.Println("user not found")
    }
}
```

---

**C2. `errors.As` to extract custom type**

Write `process(input string) error` that returns a `*ValidationError`. Show how to extract it with `errors.As` from a wrapped error.

A:
```go
type ValidationError struct{ Field string }
func (e *ValidationError) Error() string { return "invalid: " + e.Field }

func process(input string) error {
    if input == "" {
        return fmt.Errorf("process failed: %w", &ValidationError{Field: "input"})
    }
    return nil
}

func main() {
    err := process("")
    var ve *ValidationError
    if errors.As(err, &ve) {
        fmt.Println("validation error on field:", ve.Field)
    }
}
```

---

**C3. Collect multiple errors**

Write `RunAll(fns []func() error) []error` that runs all functions and collects every non-nil error.

A:
```go
func RunAll(fns []func() error) []error {
    var errs []error
    for _, fn := range fns {
        if err := fn(); err != nil {
            errs = append(errs, err)
        }
    }
    return errs
}
```
Unlike early-return error handling, this pattern runs everything and reports all failures — common in validation and batch processing.
