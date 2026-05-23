# Interfaces — Learning Resources

Read in this order. Each one builds on the previous.

---

### 1. A Tour of Go — Interfaces (Start Here)
https://go.dev/tour/methods/9

Interactive browser-based. Covers interface basics, implicit implementation, and the empty interface.
**Time: 20 min**

---

### 2. Effective Go — Interfaces and Methods
https://go.dev/doc/effective_go#interfaces_and_types

The canonical Go style guide section on interfaces. Covers interface conventions, small interfaces, and the Go philosophy of "accept interfaces, return structs."
**Time: 15 min**

---

### 3. Go Data Structures: Interfaces — Russ Cox
https://research.swtch.com/interfaces

Deep dive into how interface values are represented in memory (the two-word type+value struct). Written by one of Go's core contributors. Essential for understanding the typed nil gotcha.
**Time: 20 min**

---

### 4. How Interfaces Work in Go — Intermediate
https://www.alexedwards.net/blog/interfaces-explained

Practical walkthrough of interface satisfaction, method sets (T vs *T), and type assertions with real code examples.
**Time: 15 min**

---

### 5. Golang Interfaces — Dave Cheney
https://dave.cheney.net/2016/08/20/solid-go-design

Senior-level read on interface design — why small interfaces (io.Reader, io.Writer) are more powerful. Good context for "how would you design this?" interview questions.
**Time: 20 min**
