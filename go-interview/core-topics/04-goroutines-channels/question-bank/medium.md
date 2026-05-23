# Goroutines & Channels — Medium Questions

---

**Q1. What is a goroutine leak? How do you prevent it?**

A: A goroutine leak happens when a goroutine is started but never terminates — it blocks forever on a send, receive, or other operation with no way to unblock.

```go
// LEAK — goroutine blocks forever if nobody reads ch
func leak() {
    ch := make(chan int)
    go func() {
        ch <- compute()  // blocks if caller abandons ch
    }()
}
```

Prevention:
1. Use buffered channels so sends don't block: `make(chan int, 1)`
2. Use a `done` channel or `context.Context` to signal cancellation
3. Always ensure every goroutine has a path to exit

```go
func noLeak(ctx context.Context) {
    ch := make(chan int, 1)
    go func() {
        select {
        case ch <- compute():
        case <-ctx.Done():  // exit if cancelled
        }
    }()
}
```

---

**Q2. What is a nil channel? Why is it useful in select?**

A: A nil channel (`var ch chan int`) blocks forever on both send and receive. In a `select`, a nil channel case is permanently skipped — it never fires.

This is useful to dynamically disable a select case:

```go
var ch1, ch2 chan int = make(chan int), make(chan int)

// disable ch2 after some condition:
ch2 = nil

select {
case v := <-ch1:  // can fire
    fmt.Println(v)
case v := <-ch2:  // never fires — ch2 is nil
    fmt.Println(v)
}
```

Pattern: set a channel to nil to "turn off" a case without restructuring the select.

---

**Q3. How do you safely close a channel when multiple goroutines write to it?**

A: Only the sender should close a channel. When multiple goroutines send, designate one as the closer using a `sync.WaitGroup`:

```go
func fanIn(inputs []<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    for _, in := range inputs {
        wg.Add(1)
        go func(ch <-chan int) {
            defer wg.Done()
            for v := range ch {
                out <- v
            }
        }(in)
    }
    go func() {
        wg.Wait()
        close(out)  // close only when all senders are done
    }()
    return out
}
```

Never close from a receiver — it races with the sender.

---

**Q4. What does `GOMAXPROCS` do?**

A: Controls the number of OS threads that can execute Go code simultaneously. Defaults to the number of logical CPUs.

```go
runtime.GOMAXPROCS(4)  // use 4 OS threads
```

- `GOMAXPROCS=1` → single-threaded; goroutines take turns on one thread
- `GOMAXPROCS=N` → true parallelism up to N goroutines at once

For I/O-bound work, increasing `GOMAXPROCS` past CPU count rarely helps. For CPU-bound work, it matches CPU count by default.

---

## Coding Questions

---

**C1. Pipeline — generate and square**

Implement a two-stage pipeline: `generate` produces values, `square` transforms them.

A:
```go
func generate(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range nums {
            out <- n
        }
        close(out)
    }()
    return out
}

func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            out <- n * n
        }
        close(out)
    }()
    return out
}

// Usage:
for v := range square(generate(2, 3, 4)) {
    fmt.Println(v)  // 4, 9, 16
}
```

---

**C2. Fan-out / Fan-in merge**

Write `merge(cs ...<-chan int) <-chan int` that merges multiple channels into one.

A:
```go
func merge(cs ...<-chan int) <-chan int {
    var wg sync.WaitGroup
    out := make(chan int)

    forward := func(c <-chan int) {
        defer wg.Done()
        for v := range c {
            out <- v
        }
    }

    wg.Add(len(cs))
    for _, c := range cs {
        go forward(c)
    }

    go func() {
        wg.Wait()
        close(out)
    }()
    return out
}
```

---

**C3. Done channel for cancellation**

Modify `generate` to stop early when a `done` channel is closed.

A:
```go
func generate(done <-chan struct{}, nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for _, n := range nums {
            select {
            case out <- n:
            case <-done:
                return
            }
        }
    }()
    return out
}
```
The `done` channel is closed by the caller to signal cancellation. This is the predecessor to `context.Context`.
