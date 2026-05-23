# Goroutines & Channels — Hard Questions

---

**Q1. Explain the GMP model.**

A: Go's scheduler has three components:

- **G (Goroutine)** — the unit of work; has its own stack (~2KB, grows dynamically)
- **M (Machine)** — an OS thread; executes Go code
- **P (Processor)** — a logical processor that holds a run queue of goroutines; required for an M to execute Go code

Each P has a local run queue. There is also a global run queue.

**Work stealing:** When a P's local queue is empty, it steals goroutines from another P's queue — this keeps all P's busy and avoids idle CPUs.

**Preemption (Go 1.14+):** Goroutines are preempted at safe points (function calls, GC checkpoints) so a CPU-bound goroutine can't starve others.

Number of P's = `GOMAXPROCS`. Number of M's grows dynamically as needed (when goroutines block on syscalls).

---

**Q2. What does this print?**

```go
func main() {
    ch := make(chan int, 1)
    go func() {
        ch <- 1
        ch <- 2  // what happens here?
    }()
    time.Sleep(10 * time.Millisecond)
    fmt.Println(<-ch)
}
```

A: Prints `1`. The goroutine sends `1` (buffered, succeeds), then tries to send `2` (buffer full, blocks). The main goroutine reads one value and exits — the blocked goroutine leaks.

Fix: use a buffered channel of size 2, or read both values.

---

**Q3. What is work-stealing and why does it matter?**

A: When a P exhausts its local run queue, it randomly picks another P and steals half its goroutines. This keeps all available OS threads busy and avoids the situation where some goroutines wait on an idle P while a busy P is overloaded.

Without work-stealing, a single P with thousands of goroutines would block others starving for work. Work-stealing achieves near-linear scaling with `GOMAXPROCS`.

---

**Q4. What triggers goroutine preemption?**

A: Before Go 1.14, preemption only happened at function call sites. A tight loop with no function calls (e.g. `for {}`) would never yield, starving other goroutines.

Since Go 1.14: **asynchronous preemption** via signals (SIGURG on Unix). The runtime can preempt any goroutine at almost any instruction, not just function calls. This eliminated the "infinite loop starvation" problem.

---

## Coding Questions

---

**C1. Worker pool**

Implement a worker pool with `n` workers, a jobs channel, and a results channel.

A:
```go
func workerPool(n int, jobs <-chan int, results chan<- int) {
    var wg sync.WaitGroup
    for i := 0; i < n; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobs {
                results <- job * job  // do work
            }
        }()
    }
    go func() {
        wg.Wait()
        close(results)
    }()
}

func main() {
    jobs := make(chan int, 10)
    results := make(chan int, 10)

    workerPool(3, jobs, results)

    for i := 1; i <= 5; i++ {
        jobs <- i
    }
    close(jobs)

    for r := range results {
        fmt.Println(r)
    }
}
```

---

**C2. Rate limiter using a ticker**

Write `RateLimited(n int, fn func(int)) ` that calls `fn(i)` for i in [0,n) but at most once per 100ms.

A:
```go
func RateLimited(n int, fn func(int)) {
    ticker := time.NewTicker(100 * time.Millisecond)
    defer ticker.Stop()
    for i := 0; i < n; i++ {
        <-ticker.C
        fn(i)
    }
}
```

---

**C3. Context-aware worker pool**

Extend the worker pool to stop all workers when a context is cancelled.

A:
```go
func workerPoolCtx(ctx context.Context, n int, jobs <-chan int, results chan<- int) {
    var wg sync.WaitGroup
    for i := 0; i < n; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for {
                select {
                case job, ok := <-jobs:
                    if !ok {
                        return
                    }
                    results <- job * job
                case <-ctx.Done():
                    return
                }
            }
        }()
    }
    go func() {
        wg.Wait()
        close(results)
    }()
}
```
Each worker selects between a job and context cancellation — whichever fires first.
