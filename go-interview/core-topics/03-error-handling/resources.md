# Error Handling — Learning Resources

Read in this order.

---

### 1. Error Handling and Go — Official Go Blog (Start Here)
https://go.dev/blog/error-handling-and-go

The foundational article from the Go team. Explains the `error` interface, why Go uses return values instead of exceptions, and common patterns.
**Time: 15 min**

---

### 2. Working with Errors in Go 1.13 — Official Go Blog
https://go.dev/blog/go1.13-errors

Covers `errors.Is`, `errors.As`, `fmt.Errorf` with `%w`, and error unwrapping. Mandatory reading — this is what interviews test.
**Time: 20 min**

---

### 3. Error Handling Best Practices — BytesizeGo
https://www.bytesizego.com/blog/error-handling-golang

Practical guide to production error handling patterns: sentinel errors, custom types, wrapping, and when to panic.
**Time: 20 min**

---

### 4. Defer, Panic, and Recover — Official Go Blog
https://go.dev/blog/defer-panic-and-recover

Explains when to use panic/recover vs returning errors. Important for the "when to panic" interview question.
**Time: 10 min**

---

### 5. Practical Go Error Handling — Datadog
https://www.datadoghq.com/blog/go-error-handling/

Production-grade patterns. Good for senior-level interviews that ask "how do you handle errors in a real service?"
**Time: 15 min**
