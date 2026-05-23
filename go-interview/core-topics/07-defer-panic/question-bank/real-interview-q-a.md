# Defer & Panic — Real Interview Questions

No answers — attempt first, then check easy/medium/hard.

---

## Theory Questions

1. What does `defer` do? When does the deferred function execute?

2. In what order do multiple deferred functions in one function run?

3. When are the arguments to a deferred function evaluated?

4. Can deferred functions modify the return value of the enclosing function?

5. What is the difference between `defer f()` and `defer func() { f() }()`?

6. What is `panic`? What happens to the call stack when panic is called?

7. What happens to deferred functions when a panic occurs?

8. What is `recover()`? Where must it be called to work?

9. What is the idiomatic use case for defer?

10. What is the problem with using `defer` inside a loop?

---

## Coding Questions — "What does this print?"

**C1.**
```go
func main() {
    fmt.Println("start")
    defer fmt.Println("deferred 1")
    defer fmt.Println("deferred 2")
    defer fmt.Println("deferred 3")
    fmt.Println("end")
}
```

---

**C2.**
```go
func f() (x int) {
    defer func() {
        x = 42
    }()
    return 10
}
func main() {
    fmt.Println(f())
}
```

---

**C3.**
```go
func f() int {
    x := 10
    defer func() {
        x = 42
    }()
    return x
}
func main() {
    fmt.Println(f())
}
```

---

**C4.**
```go
func main() {
    for i := 0; i < 3; i++ {
        defer fmt.Println(i)
    }
}
```

---

**C5.**
```go
func main() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("recovered:", r)
        }
    }()
    panic("oops")
    fmt.Println("after panic")
}
```

---

**C6.** (Argument evaluation timing)
```go
func main() {
    x := 1
    defer fmt.Println(x)
    x = 100
    fmt.Println(x)
}
```

---

## Coding Problems — Implementation

**P1. Timed function**
Write `Timed(name string, fn func())` that prints how long `fn` took using `defer`.

**P2. Safe division**
Write `SafeDiv(a, b int) (result int, err error)` that uses recover to catch division-by-zero panics.

**P3. Defer in loop — fix it**
Fix this resource leak:
```go
func processFiles(paths []string) {
    for _, p := range paths {
        f, _ := os.Open(p)
        defer f.Close()  // bug!
        process(f)
    }
}
```
