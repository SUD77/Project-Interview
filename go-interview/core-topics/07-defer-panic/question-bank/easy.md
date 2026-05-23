# Defer & Panic — Easy Questions

---

**Q1. What does `defer` do?**

A: Schedules a function call to run immediately before the surrounding function returns — regardless of how it returns (normal, error, panic).

```go
func readFile(path string) error {
    f, err := os.Open(path)
    if err != nil {
        return err
    }
    defer f.Close()  // runs when readFile returns, no matter what
    // ... use f
    return nil
}
```

Primary use cases: closing files, unlocking mutexes, ending spans, releasing resources.

---

**Q2. In what order do multiple defers run?**

A: **LIFO** — last in, first out. Like a stack.

```go
defer fmt.Println("1")
defer fmt.Println("2")
defer fmt.Println("3")
// prints: 3, 2, 1
```

---

**Q3. When are deferred function arguments evaluated?**

A: **Immediately** — at the point of the `defer` statement, not when the function runs.

```go
x := 1
defer fmt.Println(x)  // x is captured as 1 right now
x = 100
fmt.Println(x)        // prints 100
// deferred prints 1 (the value at defer time)
```

To capture the current value at execution time, use a closure:
```go
defer func() { fmt.Println(x) }()  // captures x by reference — prints 100
```

---

**Q4. What is `panic`? When should you use it?**

A: Stops normal execution, unwinds the stack (running deferred functions), and crashes unless `recover()` catches it.

Use only for **programmer errors** that should never happen in correct code — nil pointer when a value is guaranteed, assertion violations, initialization failures.

Never use panic to handle expected errors like network failures or bad user input — return an error instead.

---

## Coding Questions

---

**C1. Resource cleanup with defer**

Write `copyFile(src, dst string) error` using defer to ensure both files are closed.

A:
```go
func copyFile(src, dst string) error {
    in, err := os.Open(src)
    if err != nil {
        return err
    }
    defer in.Close()

    out, err := os.Create(dst)
    if err != nil {
        return err
    }
    defer out.Close()

    _, err = io.Copy(out, in)
    return err
}
```

---

**C2. Timed function**

Write `Timed(name string, fn func())` that prints how long fn took.

A:
```go
func Timed(name string, fn func()) {
    start := time.Now()
    defer func() {
        fmt.Printf("%s took %v\n", name, time.Since(start))
    }()
    fn()
}
```
Uses a closure so `time.Since(start)` is evaluated when the defer runs (after fn), not at defer time.

---

**C3. SafeDiv using recover**

Write `SafeDiv(a, b int) (result int, err error)`.

A:
```go
func SafeDiv(a, b int) (result int, err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("panic: %v", r)
        }
    }()
    return a / b, nil
}
```
