# Goroutines & Channels — Learning Resources

Read in this order.

---

### 1. A Tour of Go — Concurrency (Start Here)
https://go.dev/tour/concurrency/1

Interactive tour covering goroutines, channels, select, and sync primitives with runnable examples.
**Time: 30 min**

---

### 2. Effective Go — Concurrency
https://go.dev/doc/effective_go#concurrency

The canonical Go team guide on goroutines and channels. Covers "Do not communicate by sharing memory; share memory by communicating."
**Time: 20 min**

---

### 3. Go Concurrency Patterns — Rob Pike (Talk)
https://go.dev/talks/2012/concurrency.slide

Classic Google I/O talk introducing generator, fan-out, fan-in, and timeout patterns using channels. Must-watch for senior interviews.
**Time: 45 min**

---

### 4. Goroutines in Go — GetStream Practical Guide
https://getstream.io/blog/goroutines-go-concurrency-guide/

Practical walkthrough of goroutines, WaitGroups, and channels with real-world use cases. Good balance of theory and code.
**Time: 25 min**

---

### 5. Understanding and Visualizing Goroutines and Channels
https://dev.to/souvikinator/understanding-goroutines-and-channels-in-golang-with-intuitive-visuals-16gj

Visual diagrams showing what happens inside channels — buffered vs unbuffered, blocking behavior, closing. Best for building the mental model.
**Time: 20 min**

---

### 6. Go Concurrency Patterns: Pipelines and Cancellation — Official Blog
https://go.dev/blog/pipelines

Official walkthrough of the pipeline pattern with cancellation via done channels. Senior-level reading.
**Time: 30 min**
