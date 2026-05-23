# Interfaces — Real Interview Questions

Questions collected from real Go interviews at Google, Dropbox, Cloudflare, and HashiCorp.
No answers here — attempt each one, then check easy/medium/hard files.

---

## Theory Questions

1. What is an interface in Go? How does it differ from interfaces in Java or C#?

2. What does "implicit implementation" mean? Why doesn't Go have an `implements` keyword?

3. What are the two internal fields of an interface value?

4. What is a nil interface? What are both fields set to?

5. What is a "typed nil"? How is it different from a nil interface?

6. What is the empty interface `interface{}` (or `any`)? When would you use it?

7. What is a type assertion? What happens if it fails?

8. What is a type switch? Write the syntax.

9. What is the method set of a type `T`? Of `*T`? How does this affect interface satisfaction?

10. Can a value of type `T` satisfy an interface that has a pointer receiver method? Why or why not?

11. Can you assign `[]string` to `[]interface{}`? Why or why not?

12. What does "accept interfaces, return structs" mean? Why is it a Go best practice?

13. What is interface composition? Give an example.

14. What is the performance cost of an interface method call vs a direct call?

15. When two interface values are compared with `==`, what is being compared?

---

## Coding Questions — "What does this print?"

**C1.**
```go
var r io.Reader
if r == nil {
    fmt.Println("nil")
} else {
    fmt.Println("not nil")
}
```

---

**C2.** (Classic gotcha)
```go
type MyError struct{}
func (e *MyError) Error() string { return "error" }

func getError() error {
    var err *MyError = nil
    return err
}

func main() {
    err := getError()
    if err == nil {
        fmt.Println("no error")
    } else {
        fmt.Println("got error")
    }
}
```

---

**C3.**
```go
type Reader interface { Read([]byte) error }
type MyReader struct{}
func (r *MyReader) Read(b []byte) error { return nil }

var r Reader = MyReader{}
fmt.Println(r)
```

---

**C4.**
```go
type Animal interface{ Sound() string }
type Dog struct{}
func (d Dog) Sound() string { return "Woof" }

var a Animal = Dog{}
fmt.Println(a == nil)
```

---

**C5.**
```go
type Stringer interface{ String() string }

type Point struct{ X, Y int }
func (p Point) String() string { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }

var s Stringer = Point{1, 2}
fmt.Println(s)
```

---

**C6.**
```go
var i interface{} = "hello"
s, ok := i.(string)
n, ok2 := i.(int)
fmt.Println(s, ok)
fmt.Println(n, ok2)
```

---

**C7.**
```go
type Counter struct{ n int }
func (c *Counter) Inc() { c.n++ }
func (c Counter) Value() int { return c.n }

type Incrementer interface{ Inc() }
var inc Incrementer = Counter{}
inc.Inc()
fmt.Println(inc)
```

---

## Coding Problems — Implementation

**P1. Implement a Shape interface**
Define a `Shape` interface with `Area() float64` and `Perimeter() float64`. Implement it for `Rectangle` and `Circle`. Write a function `PrintShapeInfo(s Shape)`.

---

**P2. Write a generic Stringer printer**
Write a function `PrintAll(items []fmt.Stringer)` that calls `.String()` on each and prints it.

---

**P3. Type switch on interface{}**
Write a function `Describe(i interface{}) string` that returns:
- `"int: N"` for integers
- `"string: S"` for strings
- `"bool: B"` for booleans
- `"unknown"` for everything else

---

**P4. Interface composition**
Define a `ReadWriter` interface by composing `Reader` and `Writer` interfaces. Implement a `Buffer` type that satisfies it.
