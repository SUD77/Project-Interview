# Defer & Panic — Hard Questions

---

**Q1. What does this print?**

```go
func a() {
    defer fmt.Println("a: defer")
    b()
    fmt.Println("a: after b")
}

func b() {
    defer fmt.Println("b: defer")
    panic("something went wrong")
}

func main() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("main: recovered:", r)
        }
    }()
    a()
    fmt.Println("main: after a")
}
```

A:
```
b: defer
a: defer
main: recovered: something went wrong
```

Panic in `b` unwinds the stack: runs `b`'s defers, then `a`'s defers, then reaches `main`'s deferred recover. `"a: after b"` and `"main: after a"` never print.

---

**Q2. What is the performance cost of `defer`?**

A: Before Go 1.14, each `defer` allocated a struct on the heap — measurable overhead in tight loops. Since Go 1.14, most defers are **inlined** by the compiler (no heap allocation), making them nearly free in the common case.

When to avoid: inside a very tight inner loop where you're calling millions of iterations/second and profiling shows defer overhead. In that case, manage cleanup manually.

---

**Q3. Can you call `recover()` outside a deferred function?**

A: Yes, but it does nothing — returns `nil`. `recover` only intercepts a panic when called directly inside a deferred function that is running during a panic unwind.

```go
func bad() {
    recover()  // does nothing — not in a defer
    panic("crash")
}

func good() {
    defer func() {
        recover()  // actually catches the panic
    }()
    panic("caught")
}
```

---

## Coding Questions

---

**C1. Stacked panics and recover**

What does this print? Explain.

```go
func main() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("outer recovered:", r)
            panic("second panic")  // panics again!
        }
    }()
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("inner recovered:", r)
        }
    }()
    panic("first panic")
}
```

A:
```
inner recovered: first panic
```

LIFO: the second defer (inner) runs first, recovers "first panic". After recover, the function continues normally — the outer defer's recover is never needed because no panic propagates to it.

If inner did NOT recover, outer would get "first panic". If inner re-panicked, outer would get the new panic value.

---

**C2. Ensure exactly-once cleanup with defer + sync.Once**

Write a `Connection` that guarantees `Close()` is called exactly once even if called from multiple goroutines:

A:
```go
type Connection struct {
    once   sync.Once
    closed bool
}

func (c *Connection) Close() {
    c.once.Do(func() {
        c.closed = true
        fmt.Println("connection closed")
    })
}

func useConn(conn *Connection) {
    defer conn.Close()
    defer conn.Close()  // called twice — only runs once
    // ... do work
}
```

---

**C3. Named return defer for error wrapping (real pattern)**

Implement a function that uses named returns + defer to automatically wrap all errors with context:

A:
```go
func queryDB(userID int) (user User, err error) {
    defer func() {
        if err != nil {
            err = fmt.Errorf("queryDB(userID=%d): %w", userID, err)
        }
    }()

    row := db.QueryRow("SELECT * FROM users WHERE id = ?", userID)
    err = row.Scan(&user.ID, &user.Name)
    return  // naked return — defer can see and modify err
}
```
One defer handles context-wrapping for all error paths. Seen frequently in production Go services at Google and Uber.
