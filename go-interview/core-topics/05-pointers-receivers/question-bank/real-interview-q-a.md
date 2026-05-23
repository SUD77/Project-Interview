# Pointers & Receivers — Real Interview Questions

Questions from real Go interviews. The value vs pointer receiver question is asked at nearly every company.
No answers — attempt first, then check easy/medium/hard.

---

## Theory Questions

1. What is the difference between a value receiver and a pointer receiver?

2. When should you use a pointer receiver? Give the three rules.

3. When should you use a value receiver?

4. What is the consistency rule for receivers?

5. Can you call a pointer receiver method on a non-pointer value? Under what conditions?

6. Does `T` satisfy an interface with pointer receiver methods? Does `*T`?

7. What is pass-by-value in Go? Is anything truly passed by reference?

8. What happens when you copy a struct that contains a mutex?

9. Why does Go have pointers but no pointer arithmetic?

10. What is the difference between `new(T)` and `&T{}`?

---

## Coding Questions — "What does this print?"

**C1.**
```go
type Counter struct{ n int }
func (c Counter) Inc() { c.n++ }

func main() {
    c := Counter{}
    c.Inc()
    fmt.Println(c.n)
}
```

---

**C2.**
```go
type Counter struct{ n int }
func (c *Counter) Inc() { c.n++ }

func main() {
    c := Counter{}
    c.Inc()
    fmt.Println(c.n)
}
```

---

**C3.**
```go
type Counter struct{ n int }
func (c *Counter) Inc() { c.n++ }

type Incrementer interface{ Inc() }

func main() {
    var i Incrementer = Counter{}
    i.Inc()
    fmt.Println("ok")
}
```

---

**C4.**
```go
type Counter struct{ n int }
func (c *Counter) Inc() { c.n++ }

func increment(c Counter) {
    c.Inc()
}

func main() {
    c := Counter{}
    increment(c)
    fmt.Println(c.n)
}
```

---

**C5.**
```go
type S struct{ val int }

func double(s *S) {
    s.val *= 2
}

func main() {
    s := S{val: 5}
    double(&s)
    fmt.Println(s.val)
}
```

---

## Coding Problems — Implementation

**P1. Stack with pointer receiver**
Implement a `Stack[int]` with `Push` and `Pop` using a pointer receiver. Show why a value receiver breaks it.

**P2. Linked list node**
Implement `type Node struct { Val int; Next *Node }` and `func (n *Node) Append(val int)`.

**P3. Immutable vs mutable**
Implement a `Config` struct with a value receiver `Get(key string) string` and a pointer receiver `Set(key, val string)`. Explain the design choice.
