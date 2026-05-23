# Interfaces — Easy Questions

Try to answer each question before reading the answer.

---

**Q1. What is an interface in Go?**

A: A set of method signatures. Any type that implements all those methods automatically satisfies the interface — no `implements` keyword needed.

```go
type Stringer interface {
    String() string
}

type Person struct{ Name string }
func (p Person) String() string { return p.Name }

var s Stringer = Person{"Alice"}  // works — Person has String()
```

---

**Q2. What is implicit implementation?**

A: In Go, you never declare that a type implements an interface. If a type has all the required methods, it satisfies the interface. The compiler checks this automatically.

This is called *duck typing* — "if it walks like a duck and quacks like a duck, it's a duck."

---

**Q3. What is the empty interface `interface{}` / `any`?**

A: An interface with no methods. Every type in Go satisfies it, so it can hold any value.

```go
var x interface{} = 42
x = "hello"
x = []int{1, 2, 3}
```

`any` is just an alias for `interface{}` added in Go 1.18. They are identical.
Common use: `fmt.Println`, JSON unmarshalling into `map[string]interface{}`.

---

**Q4. What is a type assertion?**

A: Extracts the concrete value from an interface.

```go
var i interface{} = "hello"

s := i.(string)        // panics if i is not a string
s, ok := i.(string)    // safe form — ok=false instead of panic
```

Always use the two-value form unless you are certain of the type.

---

**Q5. What is a type switch?**

A: Like a regular switch but matches on type rather than value.

```go
func describe(i interface{}) {
    switch v := i.(type) {
    case int:
        fmt.Println("int:", v)
    case string:
        fmt.Println("string:", v)
    default:
        fmt.Printf("unknown: %T\n", v)
    }
}
```

---

## Coding Questions

---

**C1. Implement a Shape interface**

Define `Shape` with `Area() float64` and `Perimeter() float64`. Implement for `Rectangle`.

A:
```go
type Shape interface {
    Area() float64
    Perimeter() float64
}

type Rectangle struct {
    Width, Height float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

func PrintShapeInfo(s Shape) {
    fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}
```

---

**C2. Type switch — Describe function**

Write `Describe(i interface{}) string` that returns `"int: N"`, `"string: S"`, `"bool: B"`, or `"unknown"`.

A:
```go
func Describe(i interface{}) string {
    switch v := i.(type) {
    case int:
        return fmt.Sprintf("int: %d", v)
    case string:
        return fmt.Sprintf("string: %s", v)
    case bool:
        return fmt.Sprintf("bool: %t", v)
    default:
        return "unknown"
    }
}
```

---

**C3. Print a slice of Stringers**

Write `PrintAll(items []fmt.Stringer)`.

A:
```go
func PrintAll(items []fmt.Stringer) {
    for _, item := range items {
        fmt.Println(item.String())
    }
}
```
Any type with a `String() string` method satisfies `fmt.Stringer` and can be passed here.
