# Pointers & Receivers — Easy Questions

---

**Q1. What is the difference between a value receiver and a pointer receiver?**

A:
- **Value receiver** — method gets a copy of the struct. Mutations don't affect the original.
- **Pointer receiver** — method gets a pointer to the original. Mutations persist.

```go
type Counter struct{ n int }

func (c Counter) IncValue()  { c.n++ }   // copy — caller unchanged
func (c *Counter) IncPtr()   { c.n++ }   // pointer — caller changed

c := Counter{}
c.IncValue()
fmt.Println(c.n)  // 0 — mutation lost

c.IncPtr()
fmt.Println(c.n)  // 1 — mutation persists
```

---

**Q2. When should you use a pointer receiver?**

A: Three rules (from Effective Go):

1. **Method mutates the struct** — you need the pointer to change the original
2. **Struct is large** — avoid the cost of copying on every call
3. **Struct has a mutex or similar** — copying a mutex breaks its locking semantics

If any of these apply, use a pointer receiver.

---

**Q3. Can you call a pointer receiver method on a value variable?**

A: Yes, if the variable is **addressable**. Go auto-takes the address:

```go
c := Counter{}    // addressable variable
c.IncPtr()        // Go rewrites as (&c).IncPtr()
```

But an interface value is NOT addressable — see medium.md for why this matters.

---

**Q4. What is the consistency rule?**

A: If any method on a type uses a pointer receiver, all methods should use pointer receivers. Mixing value and pointer receivers on the same type leads to confusion about interface satisfaction and addressability.

---

## Coding Questions

---

**C1. Value vs pointer receiver — spot the bug**

```go
type Counter struct{ n int }
func (c Counter) Inc() { c.n++ }

c := Counter{}
c.Inc()
c.Inc()
fmt.Println(c.n)  // what prints?
```

A: Prints `0`. Value receiver gets a copy each time. Fix: use `func (c *Counter) Inc()`.

---

**C2. Implement a counter with pointer receiver**

```go
type Counter struct{ n int }
// implement Inc() and Value() with appropriate receivers
```

A:
```go
func (c *Counter) Inc()      { c.n++ }
func (c Counter) Value() int { return c.n }

c := &Counter{}
c.Inc()
c.Inc()
fmt.Println(c.Value())  // 2
```
`Inc` mutates — pointer receiver. `Value` is read-only — value receiver is fine, but pointer is also OK per consistency rule.

---

**C3. Pass pointer to modify**

Write `double(n *int)` that doubles the value at the pointer.

A:
```go
func double(n *int) {
    *n *= 2
}

x := 5
double(&x)
fmt.Println(x)  // 10
```
