# Goroutines & Channels — Real Interview Questions

Questions from real Go interviews at Google, Uber, Dropbox, Cloudflare, HashiCorp.
No answers — attempt first, then check easy/medium/hard.

---

## Theory Questions

1. What is a goroutine? How does it differ from an OS thread?

2. What is the memory footprint of a goroutine vs an OS thread?

3. What happens if the main goroutine exits while other goroutines are still running?

4. What is the difference between a buffered and unbuffered channel?

5. What happens when you send to a full buffered channel with no reader?

6. What happens when you send to a closed channel?

7. What happens when you receive from a closed channel?

8. What is a nil channel? What happens if you send or receive on it?

9. Why is a nil channel useful in a `select` statement?

10. What is `select`? What happens when multiple cases are ready at the same time?

11. What is a goroutine leak? How do you detect and prevent one?

12. What is `GOMAXPROCS`? What does it control?

13. Explain the GMP model (G = goroutine, M = OS thread, P = processor).

14. What is work-stealing in Go's scheduler?

15. How do you implement a timeout on a channel operation?

16. What is the fan-out / fan-in pattern?

17. What is the done channel pattern for cancellation?

18. How do you safely close a channel when multiple goroutines write to it?

19. What is the difference between a channel and a mutex for synchronization?

---

## Coding Questions — "What does this print?"

**C1.** (Loop variable capture)
```go
func main() {
    for i := 0; i < 3; i++ {
        go func() {
            fmt.Println(i)
        }()
    }
    time.Sleep(time.Second)
}
```

---

**C2.**
```go
func main() {
    ch := make(chan int, 1)
    ch <- 1
    ch <- 2
    fmt.Println(<-ch)
}
```

---

**C3.**
```go
func main() {
    ch := make(chan int)
    go func() { ch <- 42 }()
    fmt.Println(<-ch)
}
```

---

**C4.**
```go
func main() {
    ch := make(chan int, 3)
    ch <- 1
    ch <- 2
    ch <- 3
    close(ch)
    for v := range ch {
        fmt.Println(v)
    }
}
```

---

**C5.**
```go
func main() {
    var ch chan int
    select {
    case v := <-ch:
        fmt.Println("received", v)
    case <-time.After(100 * time.Millisecond):
        fmt.Println("timeout")
    }
}
```

---

**C6.**
```go
func main() {
    ch := make(chan int, 1)
    select {
    case ch <- 1:
        fmt.Println("sent")
    default:
        fmt.Println("dropped")
    }
    select {
    case ch <- 2:
        fmt.Println("sent")
    default:
        fmt.Println("dropped")
    }
}
```

---

## Coding Problems — Implementation

**P1. Worker pool**
Implement a worker pool: `n` workers read from a jobs channel and send results to a results channel.

**P2. Fan-out / fan-in**
Write a `merge` function that merges multiple `<-chan int` into one.

**P3. Pipeline**
Implement a two-stage pipeline: `generate(nums ...int) <-chan int` and `square(in <-chan int) <-chan int`.

**P4. Timeout on channel**
Write `ReceiveWithTimeout(ch <-chan int, d time.Duration) (int, error)` that returns an error if no value arrives within `d`.

**P5. Goroutine leak — fix it**
```go
func leak() {
    ch := make(chan int)
    go func() {
        ch <- heavyCompute()
    }()
    // caller never reads ch
}
```
Fix this so the goroutine doesn't leak.
