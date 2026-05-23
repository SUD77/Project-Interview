# Error Handling — Real Interview Questions

Questions from real Go interviews at Google, Uber, Dropbox, Cloudflare, HashiCorp.
No answers — attempt first, then check easy/medium/hard.

---

## Theory Questions

1. What is the `error` interface in Go? What method does it have?

2. Why does Go use return values for errors instead of exceptions?

3. What is the idiomatic way to check for an error in Go?

4. What is the difference between `panic` and returning an error?

5. When should you use `panic`? Give a real example.

6. What does `defer` have to do with error handling?

7. What are sentinel errors? Give two examples from the standard library.

8. How do you create a custom error type in Go?

9. What is `fmt.Errorf` with the `%w` verb? What does it do?

10. What is the difference between `errors.Is` and `errors.As`?

11. What is error unwrapping? How does `errors.Is` traverse the error chain?

12. What is the difference between `errors.New` and `fmt.Errorf`?

13. What does `recover()` do? Where must it be called?

14. How do you propagate errors from goroutines back to the parent?

15. What is `golang.org/x/sync/errgroup`? When would you use it?

---

## Coding Questions — "What does this print?"

**C1.**
```go
err := errors.New("something went wrong")
fmt.Println(err)
fmt.Println(err == errors.New("something went wrong"))
```

---

**C2.**
```go
type NotFoundError struct{ Name string }
func (e *NotFoundError) Error() string { return e.Name + " not found" }

err := fmt.Errorf("lookup failed: %w", &NotFoundError{Name: "user"})
fmt.Println(err)

var nfe *NotFoundError
fmt.Println(errors.As(err, &nfe))
fmt.Println(nfe.Name)
```

---

**C3.**
```go
func riskyOp() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("recovered:", r)
        }
    }()
    panic("something bad")
    fmt.Println("after panic")
}

func main() {
    riskyOp()
    fmt.Println("after riskyOp")
}
```

---

**C4.**
```go
var ErrNotFound = errors.New("not found")

err := fmt.Errorf("db query: %w", ErrNotFound)
fmt.Println(errors.Is(err, ErrNotFound))
fmt.Println(err == ErrNotFound)
```

---

**C5.**
```go
type MyError struct{ msg string }
func (e *MyError) Error() string { return e.msg }

func getErr() error {
    var e *MyError
    return e
}

func main() {
    err := getErr()
    fmt.Println(err == nil)
    fmt.Println(err)
}
```

---

## Coding Problems — Implementation

**P1. Custom error type**
Create a `ValidationError` struct with `Field` and `Message` fields. Implement the `error` interface. Write a `validate(age int) error` function that returns this error when age < 0.

---

**P2. Error wrapping chain**
Write a function `fetchUser(id int) error` that wraps a `sql.ErrNoRows` with context. Then write a caller that uses `errors.Is` to check if the error is `sql.ErrNoRows`.

---

**P3. Retry with error handling**
Write `Retry(n int, fn func() error) error` that calls `fn` up to `n` times, stopping on success. Return the last error if all attempts fail.

---

**P4. Collect multiple errors**
Write `RunAll(fns []func() error) []error` that runs all functions and collects every error, not stopping on the first failure.
