# Slices — Learning Resources

Read in this order. Each one builds on the previous.

---

### 1. A Tour of Go — Slices (Start Here)
https://go.dev/tour/moretypes/7

Interactive browser-based tour. You can run every example live.
Covers: nil slices, slice literals, make, basic operations.
**Time: 15–20 min**

---

### 2. Go Slices: Usage and Internals — Official Go Blog
https://go.dev/blog/slices-intro

The canonical article from the Go team. Explains the internal 3-field struct
(pointer + len + cap), how reslicing works, and append behavior with the backing array.
**Time: 20–25 min**

---

### 3. Go by Example — Slices
https://gobyexample.com/slices

Code-first, minimal prose. Good for quickly seeing syntax and built-in functions
(append, copy, len, cap) in action.
**Time: 10 min**

---

### 4. Visual Guide to Slices in Go
https://sazak.io/articles/visual-guide-to-slices-in-go-2024-03-25

Uses diagrams to show what happens to the backing array during reslicing and append.
Best resource for building the mental picture of pointer + len + cap.
**Time: 15 min**

My Review - Best one. Read this first and you can ignore rest. 

---

### 5. Arrays, Slices and Strings: The Mechanics of append — Rob Pike
https://go.dev/blog/slices

Deeper official article by one of Go's creators. Explains exactly how append triggers
reallocation, how copy works, and why the growth strategy is what it is.
Read this after you feel solid on the basics.
**Time: 30 min**
