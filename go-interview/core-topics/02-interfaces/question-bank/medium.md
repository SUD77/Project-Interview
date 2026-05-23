# Interfaces — Medium Questions

---

**Q1. What are the two internal fields of an interface value?**

A: Every interface value is a two-word struct:
- **type pointer** — points to the concrete type's metadata (method table, type info)
- **value** — holds the actual data (or a pointer to it for large types)

```
interface value:
┌──────────────────────────────┐
│   type pointer  │   value    │
│   (*Dog)        │   Dog{}    │
└──────────────────────────────┘
```

A nil interface has BOTH set to nil.

---

**Q2. What is the method set of `T` vs `*T`? Why does it matter?**

A:
| Type | Method set includes |
|---|---|
| `T` | Only value receiver methods |
| `*T` | Both value and pointer receiver methods |

This matters for interface satisfaction:
- `T` can only satisfy interfaces whose methods all have value receivers
- `*T` can satisfy interfaces with either value or pointer receivers

```go
type Writer interface { Write([]byte) }

type File struct{}
func (f *File) Write(b []byte) {}   // pointer receiver

var w Writer = File{}   // COMPILE ERROR
var w Writer = &File{}  // OK
```

---

**Q3. What is interface composition?**

A: Interfaces can embed other interfaces to combine their method sets.

```go
type Reader interface { Read(p []byte) (n int, err error) }
type Writer interface { Write(p []byte) (n int, err error) }

type ReadWriter interface {
    Reader
    Writer
}
```

`io.ReadWriter` in the standard library is exactly this. A type must implement all methods of all embedded interfaces.

---

**Q4. Can you assign `[]string` to `[]interface{}`?**

A: No — compile error. Even though `string` implements `interface{}`, `[]string` and `[]interface{}` are different types with different memory layouts.

- Each `interface{}` element is **2 words** (type ptr + value ptr)
- Each `string` element is **2 words** (data ptr + len) but with a different layout

Go would need to copy and box each element to convert — it doesn't do this implicitly. You must do it manually:

```go
strs := []string{"a", "b", "c"}
ifaces := make([]interface{}, len(strs))
for i, s := range strs {
    ifaces[i] = s
}
```

---

**Q5. When two interface values are compared with `==`, what is being compared?**

A: Both the **type** AND the **value** must match. Two interface values are equal only if they have the same concrete type AND the values compare equal.

```go
var a interface{} = 1
var b interface{} = 1
var c interface{} = "1"

fmt.Println(a == b)  // true — same type (int), same value
fmt.Println(a == c)  // false — different types
```

Note: if the concrete type is not comparable (e.g. a slice), comparing will panic at runtime.

---

## Coding Questions

---

**C1. Implement ReadWriter interface**

Define `Reader`, `Writer`, and `ReadWriter` (composing both). Implement a `Buffer` type that satisfies `ReadWriter`.

A:
```go
type Reader interface {
    Read() string
}
type Writer interface {
    Write(s string)
}
type ReadWriter interface {
    Reader
    Writer
}

type Buffer struct {
    data string
}

func (b *Buffer) Read() string    { return b.data }
func (b *Buffer) Write(s string)  { b.data += s }

// Usage:
var rw ReadWriter = &Buffer{}
rw.Write("hello")
fmt.Println(rw.Read())  // hello
```

---

**C2. Interface slice — polymorphism**

Given a `Shape` interface with `Area() float64`, write `TotalArea(shapes []Shape) float64`.

A:
```go
func TotalArea(shapes []Shape) float64 {
    total := 0.0
    for _, s := range shapes {
        total += s.Area()
    }
    return total
}
```
This works for any type that implements `Shape` — Rectangle, Circle, Triangle — without any type checks.

---

**C3. Filter by interface**

Write `FilterStringers(items []interface{}) []fmt.Stringer` that returns only elements that implement `fmt.Stringer`.

A:
```go
func FilterStringers(items []interface{}) []fmt.Stringer {
    var result []fmt.Stringer
    for _, item := range items {
        if s, ok := item.(fmt.Stringer); ok {
            result = append(result, s)
        }
    }
    return result
}
```
Type assertion with the `ok` form safely checks interface satisfaction at runtime.
