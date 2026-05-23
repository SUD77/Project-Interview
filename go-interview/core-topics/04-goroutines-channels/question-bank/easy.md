# Goroutines & Channels — Easy Questions

---

**Q1. What is a goroutine?**

A: A lightweight, concurrent function managed by the Go runtime — not an OS thread.

```go
go doWork()       // launch goroutine
go func() { ... }() // anonymous goroutine
```

Memory footprint: ~2KB initial stack (grows as needed). An OS thread is typically ~1MB. You can run millions of goroutines where thousands of OS threads would crash the system.

---

**Q2. What happens when main() returns while goroutines are still running?**

A: The program exits immediately. All goroutines are killed with no cleanup. You must explicitly wait for goroutines using `sync.WaitGroup` or a channel.

```go
var wg sync.WaitGroup
wg.Add(1)
go func() {
    defer wg.Done()
    doWork()
}()
wg.Wait()  // main blocks here until goroutine finishes
```

---

**Q3. What is the difference between buffered and unbuffered channels?**

A:
| | Unbuffered | Buffered |
|---|---|---|
| Created with | `make(chan T)` | `make(chan T, n)` |
| Send blocks when | No receiver is ready | Buffer is full |
| Receive blocks when | No sender is ready | Buffer is empty |
| Synchronization | Sender and receiver synchronize at send/receive | Sender and receiver are decoupled |

```go
ch1 := make(chan int)     // unbuffered — synchronous handoff
ch2 := make(chan int, 10) // buffered — up to 10 items queued
```

---

**Q4. What happens when you send to or receive from a closed channel?**

A:
- **Send to closed** → `panic`
- **Receive from closed** → returns zero value + `false` (using two-value receive), never blocks

```go
ch := make(chan int, 1)
ch <- 42
close(ch)

v, ok := <-ch
fmt.Println(v, ok)   // 42 true  (buffered value still drains)

v, ok = <-ch
fmt.Println(v, ok)   // 0 false  (channel closed, zero value)
```

---

**Q5. What is `select`?**

A: Waits on multiple channel operations simultaneously. Picks one that's ready at random if multiple are ready. Uses `default` for non-blocking behavior.

```go
select {
case v := <-ch1:
    fmt.Println("got from ch1:", v)
case ch2 <- 99:
    fmt.Println("sent to ch2")
case <-time.After(1 * time.Second):
    fmt.Println("timeout")
default:
    fmt.Println("nothing ready")
}
```

---

## Coding Questions

---

**C1. Fix the loop variable capture**

What is wrong, and how do you fix it?

```go
for i := 0; i < 3; i++ {
    go func() { fmt.Println(i) }()
}
```

A: All goroutines share the same `i` variable. By the time they run, the loop has finished and `i` is 3. Prints `3 3 3` (or similar).

Fix — pass `i` as an argument:
```go
for i := 0; i < 3; i++ {
    go func(i int) { fmt.Println(i) }(i)
}
// In Go 1.22+, loop variables are scoped per iteration — no fix needed.
```

---

**C2. Implement timeout on channel receive**

Write `ReceiveWithTimeout(ch <-chan int, d time.Duration) (int, error)`.

A:
```go
func ReceiveWithTimeout(ch <-chan int, d time.Duration) (int, error) {
    select {
    case v := <-ch:
        return v, nil
    case <-time.After(d):
        return 0, errors.New("timeout")
    }
}
```

---

**C3. Non-blocking send**

Write `TrySend(ch chan<- int, v int) bool` that sends to a channel without blocking. Returns true if sent.

A:
```go
func TrySend(ch chan<- int, v int) bool {
    select {
    case ch <- v:
        return true
    default:
        return false
    }
}
```
The `default` case makes the select non-blocking — if the channel isn't ready, it falls through immediately.
