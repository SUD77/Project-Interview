# Interfaces — Hard Questions (Gotchas)

---

**Q1. What does this print? (The typed nil trap)**

```go
type MyError struct{}
func (e *MyError) Error() string { return "error" }

func getError() error {
    var err *MyError = nil
    return err
}

func main() {
    err := getError()
    if err == nil {
        fmt.Println("no error")
    } else {
        fmt.Println("got error")
    }
}
```

A: Prints `"got error"`.

`getError` returns a `*MyError` nil pointer, but it's assigned to an `error` interface. The interface now holds `(*MyError, nil)` — the **type field is set**, so the interface is NOT nil.

```
returned interface:
┌──────────────────────────────┐
│   *MyError      │   nil      │  ← NOT nil (type pointer is set)
└──────────────────────────────┘
```

**Fix:** Return `nil` directly — never return a typed nil through an interface:
```go
func getError() error {
    // if no error:
    return nil  // returns true nil interface
}
```

---

**Q2. Does this compile? What's the fix?**

```go
type Counter struct{ n int }
func (c *Counter) Inc() { c.n++ }

type Incrementer interface{ Inc() }

var i Incrementer = Counter{}  // ?
```

A: **Compile error.** `Counter` (value) doesn't satisfy `Incrementer` because `Inc` has a pointer receiver. Only `*Counter` has `Inc` in its method set.

Fix:
```go
var i Incrementer = &Counter{}
```

The confusion: if `c` is an addressable variable (not an interface), Go auto-takes its address — `c.Inc()` works even on a value. But for interface assignment, Go does **not** auto-take the address.

---

**Q3. What is the performance cost of interface method dispatch?**

A: Interface method calls involve:
1. Load the type pointer from the interface value
2. Look up the method in the method table (itab)
3. Call through the function pointer

This is **~1 indirect function call** more than a direct call. In tight loops it matters; in normal code it's negligible.

Also: storing a value in an interface may **escape to the heap** (boxing), causing a GC allocation. Small values (pointer-sized) are stored inline.

---

**Q4. How does Go implement duck typing at runtime?**

A: When a concrete type is assigned to an interface, Go generates an **itab** (interface table) — a struct that holds:
- A pointer to the concrete type's type info
- A list of function pointers for each method in the interface

The itab is cached per (interface type, concrete type) pair. So the first assignment may have a small cost, but subsequent assignments of the same pair are fast (cache hit).

---

## Coding Questions

---

**C1. Detect and fix the typed nil bug**

The following function is buggy. Identify and fix it:

```go
type ValidationError struct{ Field string }
func (e *ValidationError) Error() string { return "invalid: " + e.Field }

func validate(name string) error {
    var err *ValidationError
    if name == "" {
        err = &ValidationError{Field: "name"}
    }
    return err  // bug!
}
```

A: When `name != ""`, `err` is a nil `*ValidationError` — but returning it through `error` creates a non-nil interface.

Fix:
```go
func validate(name string) error {
    if name == "" {
        return &ValidationError{Field: "name"}
    }
    return nil  // true nil interface
}
```

---

**C2. Implement a plugin system with interfaces**

Design a `Plugin` interface and a `Registry` that stores and runs plugins:

```go
type Plugin interface {
    Name() string
    Run() error
}
```

Implement the `Registry` with `Register(p Plugin)` and `RunAll() []error`.

A:
```go
type Registry struct {
    plugins []Plugin
}

func (r *Registry) Register(p Plugin) {
    r.plugins = append(r.plugins, p)
}

func (r *Registry) RunAll() []error {
    var errs []error
    for _, p := range r.plugins {
        if err := p.Run(); err != nil {
            errs = append(errs, fmt.Errorf("%s: %w", p.Name(), err))
        }
    }
    return errs
}
```
The key: `Registry` works with any `Plugin` implementation — it never needs to know the concrete type.

---

**C3. Interface upgrade check**

Write a function `TryClose(v interface{}) error` that closes `v` if it implements `io.Closer`, and returns nil if it doesn't.

A:
```go
func TryClose(v interface{}) error {
    if c, ok := v.(io.Closer); ok {
        return c.Close()
    }
    return nil
}
```
This is the "optional interface" pattern — check at runtime if something supports an extended capability without requiring it in the base interface.
