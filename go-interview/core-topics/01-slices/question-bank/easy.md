# Slices — Easy Questions

Try to answer each question before reading the answer.

---

**Q1. What is the zero value of a slice?**

A: `nil`. A nil slice has `len=0`, `cap=0`, and a nil pointer.
   It is safe to `append` to and `range` over, but panics if you index into it (`s[0]`).

```go
var s []int
fmt.Println(s == nil)  // true
fmt.Println(len(s))    // 0
fmt.Println(cap(s))    // 0
```

---

**Q2. What are the three internal fields of a slice?**

A: **pointer + len + cap**

- **pointer** — points to the first element in the backing array
- **len** — number of elements you can access (`s[i]` where `i < len`)
- **cap** — total space in the backing array from the pointer onwards

```go
s := make([]int, 5, 10)
fmt.Println(len(s))  // 5
fmt.Println(cap(s))  // 10
```

---

**Q3. What is the difference between an array and a slice?**

A:

| | Array | Slice |
|---|---|---|
| Size | Fixed at compile time | Dynamic |
| Type | `[5]int` (size is part of type) | `[]int` |
| Assignment | Copies the entire array (value type) | Copies the header, shares backing array (reference type) |
| Zero value | Array of zero values | `nil` |

---

**Q4. Can you append to a nil slice?**

A: Yes. `append` handles nil slices — it allocates a new backing array automatically.

```go
var s []int
s = append(s, 1, 2, 3)
fmt.Println(s)  // [1 2 3]
```

---

**Q5. What does `make([]int, 5, 10)` create?**

A: A slice with `len=5`, `cap=10`. All 5 elements are zero. You can access indices 0–4.
   Trying `s[5]` panics (even though cap is 10 — cap is not the same as len).

```go
s := make([]int, 5, 10)
fmt.Println(len(s))  // 5
fmt.Println(cap(s))  // 10
s[4] = 99            // ok
s[5] = 99            // panic: index out of range
```

---

## Coding Questions

---

**C1. Reverse a slice in place**

Write a function that reverses `[]int` in place without allocating a new slice.

```
Input:  [1, 2, 3, 4, 5]
Output: [5, 4, 3, 2, 1]
```

A:
```go
func Reverse(s []int) {
    for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
        s[i], s[j] = s[j], s[i]
    }
}
```
Two-pointer swap. No allocations. O(n) time, O(1) space.

---

**C2. Sum all elements in a slice**

Write a function `Sum(s []int) int`.

A:
```go
func Sum(s []int) int {
    total := 0
    for _, v := range s {
        total += v
    }
    return total
}
```

---

**C3. Delete an element at index i (order not preserved)**

Write `DeleteAt(s []int, i int) []int` that removes the element at index `i`.

```
Input:  [1, 2, 3, 4, 5], i=2
Output: [1, 2, 5, 4]
```

A:
```go
func DeleteAt(s []int, i int) []int {
    s[i] = s[len(s)-1]
    return s[:len(s)-1]
}
```
Swap with last element, shrink. O(1). If order must be preserved: `append(s[:i], s[i+1:]...)` — O(n).

---

**C4. Check if a slice contains a value**

Write `Contains(s []int, val int) bool`.

A:
```go
func Contains(s []int, val int) bool {
    for _, v := range s {
        if v == val {
            return true
        }
    }
    return false
}
```
Linear scan O(n). If slice is sorted, binary search is O(log n).
