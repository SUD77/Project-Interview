# Slices — Real Interview Questions

Questions collected from real interviews and Go interview resources.
No answers here — attempt each one, then check against easy/medium/hard files.

---

## Theory Questions

1. What is a slice in Go? How is it different from an array?

2. Describe the internal structure of a slice. What three fields does the slice header contain?

3. What is the difference between the length and capacity of a slice?

4. What is a backing array? How do slices relate to it?

5. What is the zero value of a slice?

6. What is the difference between a nil slice (`var s []int`) and an empty slice (`[]int{}`)? When does the distinction matter?

7. How does `make([]int, len, cap)` differ from a slice literal `[]int{}`?

8. Is a slice a value type or a reference type? Why can this be misleading?

9. When you pass a slice to a function, what exactly gets copied?

10. If you modify slice elements inside a function, are those changes visible to the caller?

11. If you call `append` inside a function (without returning), are those changes visible to the caller?

12. What does `append` do when the slice has enough capacity vs. when it does not?

13. When `append` allocates a new backing array, how does Go decide the new capacity?

14. What is reslicing? If `a := s[1:3]`, what are `len(a)` and `cap(a)`?

15. When two slices share a backing array and you modify an element through one, what happens to the other?

16. What is a memory leak caused by slices? Give a concrete example.

17. How do you take a small slice from a large slice without keeping the large backing array alive?

18. What is three-index slicing `s[low:high:max]`? What problem does it solve?

19. What does `copy(dst, src)` return? Does it allocate new memory?

20. How does Go's JSON encoding treat a nil slice vs. an empty slice?

21. How do you delete an element from the middle of a slice?

22. When should you pre-allocate capacity with `make`? What is the performance benefit?

23. What does `len(nil)` and `cap(nil)` return for a nil slice?

---

## Coding Questions — "What does this print?"

**C1.**
```go
s := []int{1, 2, 3, 4, 5}
a := s[1:3]
b := s[2:5]
a[0] = 99
fmt.Println(s)
fmt.Println(b)
```

---

**C2.**
```go
func doSomething(a []int) {
    a = append(a, 1)
}
func main() {
    s := make([]int, 0, 2)
    doSomething(s)
    fmt.Println(s)
}
```

---

**C3.**
```go
func modify(s []int) {
    s[0] = 100
}
func main() {
    s := []int{1, 2, 3}
    modify(s)
    fmt.Println(s)
}
```

---

**C4.**
```go
func addElement(s []int) {
    s = append(s, 4)
    s[0] = 999
}
func main() {
    s := []int{1, 2, 3}
    addElement(s)
    fmt.Println(s)
}
```

---

**C5.**
```go
x := make([]int, 3, 4)
x[0], x[1], x[2] = 1, 2, 3
y := x[:3]
x = append(x, 4)
y = append(y, 5)
fmt.Println(x)
fmt.Println(y)
```

---

**C6.**
```go
s := make([]int, 5, 10)
t := s[2:4]
fmt.Println(len(t), cap(t))
```

---

**C7.**
```go
var s []int
fmt.Println(s == nil)
fmt.Println(len(s))
s = append(s, 1)
fmt.Println(s)
```

---

**C8.**
```go
s := []int{1, 2, 3}
for _, v := range s {
    v = v * 2
}
fmt.Println(s)
```

---

**C9.**
```go
func grow(s []int) {
    s = append(s, 10, 20)
    fmt.Println("inside:", s)
}
func main() {
    s := []int{1, 2, 3}
    grow(s)
    fmt.Println("outside:", s)
}
```

---

**C10.**
```go
var x []int
x = append(x, 1)
x = append(x, 2)
x = append(x, 3)
y := x
x = append(x, 4)
y = append(y, 5)
x[0] = 0
fmt.Println(x)
fmt.Println(y)
```

---

**C11.**
```go
src := []int{1, 2, 3, 4, 5}
dst := make([]int, 3)
n := copy(dst, src)
fmt.Println(dst, n)
```

---

**C12.**
```go
s := []int{1, 2, 3, 4, 5}
i := 2
s[i] = s[len(s)-1]
s = s[:len(s)-1]
fmt.Println(s)
```

---

**C13.**
```go
a := []int{1, 2, 3}
b := []int{4, 5, 6}
c := append(a, b...)
fmt.Println(c)
```
Does modifying `c[0]` affect `a`?

---

**C14.**
```go
s := []int{1, 2, 3, 4, 5}
t := s[1:3:4]
fmt.Println(len(t), cap(t))
t = append(t, 99)
fmt.Println(s)
```

---

**C15.**
```go
a := make([]int, 3, 5)
b := a[:2]
b = append(b, 99)
fmt.Println(a)
fmt.Println(b)
```

---

## Coding Problems — Implementation

These are "write a function" problems asked in real Go interviews.
No answers here — implement first, then check against easy/medium/hard files.

---

**P1. Reverse a slice in place**
Write a function `Reverse(s []int)` that reverses the slice in place without allocating a new slice.

```
Input:  [1, 2, 3, 4, 5]
Output: [5, 4, 3, 2, 1]
```

---

**P2. Remove duplicates from a sorted slice**
Write a function `RemoveDuplicatesSorted(s []int) []int` that removes duplicates from a sorted slice in place and returns the result. Do not allocate a new slice.

```
Input:  [1, 1, 2, 3, 3, 3, 4]
Output: [1, 2, 3, 4]
```

---

**P3. Remove duplicates from an unsorted slice (preserve order)**
Write a function `RemoveDuplicates(s []int) []int` that removes duplicates from an unsorted slice, preserving the original order of first occurrences.

```
Input:  [3, 1, 2, 1, 3, 5]
Output: [3, 1, 2, 5]
```

---

**P4. Implement a Stack using a slice**
Implement a `Stack` type backed by a `[]int` with the following methods:
- `Push(val int)`
- `Pop() (int, bool)` — returns value and ok=false if empty
- `Peek() (int, bool)` — returns top without removing
- `IsEmpty() bool`

---

**P5. Rotate a slice left by k positions**
Write a function `RotateLeft(s []int, k int) []int` that rotates the slice left by k positions.

```
Input:  [1, 2, 3, 4, 5], k=2
Output: [3, 4, 5, 1, 2]
```

---

**P6. Merge two sorted slices**
Write a function `MergeSorted(a, b []int) []int` that merges two sorted slices into a single sorted slice.

```
Input:  [1, 3, 5], [2, 4, 6]
Output: [1, 2, 3, 4, 5, 6]
```

---

**P7. Find all pairs that sum to a target**
Write a function `FindPairs(s []int, target int) [][2]int` that returns all unique pairs of indices whose values sum to target.

```
Input:  [2, 7, 11, 15], target=9
Output: [[0, 1]]   (s[0]+s[1] == 9)
```

---

**P8. Flatten a 2D slice**
Write a function `Flatten(matrix [][]int) []int` that flattens a 2D slice into a single 1D slice.

```
Input:  [[1, 2], [3, 4], [5]]
Output: [1, 2, 3, 4, 5]
```
