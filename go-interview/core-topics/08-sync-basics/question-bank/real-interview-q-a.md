# Sync Basics — Real Interview Questions

No answers — attempt first, then check easy/medium/hard.

---

## Theory Questions

1. What is a race condition? Give a code example.

2. What is `sync.Mutex`? What methods does it have?

3. What is the difference between `sync.Mutex` and `sync.RWMutex`? When do you use each?

4. What is `sync.WaitGroup`? What are its three methods?

5. What is the common mistake when using `wg.Add`?

6. What is `sync.Once`? Give a real use case.

7. What is `sync.Map`? When is it preferred over map + mutex?

8. What are atomic operations? When are they faster than a mutex?

9. What is a deadlock? How does it happen in Go?

10. How does the `-race` flag work? What does it detect?

---

## Coding Questions — "What does this print?"

**C1.**
```go
var counter int
var wg sync.WaitGroup
for i := 0; i < 1000; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        counter++
    }()
}
wg.Wait()
fmt.Println(counter)
```

---

**C2.**
```go
var mu sync.Mutex
var counter int
var wg sync.WaitGroup
for i := 0; i < 1000; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        mu.Lock()
        counter++
        mu.Unlock()
    }()
}
wg.Wait()
fmt.Println(counter)
```

---

**C3.**
```go
var once sync.Once
for i := 0; i < 5; i++ {
    once.Do(func() {
        fmt.Println("initialized")
    })
}
```

---

**C4.** (Deadlock)
```go
var mu sync.Mutex
mu.Lock()
mu.Lock()  // what happens?
fmt.Println("done")
```

---

## Coding Problems — Implementation

**P1. Thread-safe counter**
Implement `SafeCounter` with `Inc()` and `Value() int` using a mutex.

**P2. Singleton with sync.Once**
Implement a `GetDB() *DB` function that initializes the database connection exactly once.

**P3. Concurrent map aggregation**
Write a function that launches N goroutines, each counting words in a text segment, then merges all maps safely.

**P4. Read-heavy cache**
Implement a `Cache` with `Get` and `Set` using `sync.RWMutex` since reads are 100x more frequent than writes.
