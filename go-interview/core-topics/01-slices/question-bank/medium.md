# Slices — Medium Questions

These test whether you understand the behavior, especially the shared backing array.

---

**Q1. What happens when you append beyond a slice's capacity?**

A: Go allocates a **new, larger backing array**, copies all elements into it, appends the new element,
   and returns a new slice header. The old backing array is left for GC.

Capacity roughly doubles for small slices. Always use the return value of `append`:

```go
s := make([]int, 3, 3)
s = append(s, 99)       // new array allocated, cap ~6
fmt.Println(cap(s))     // 6
```

---

**Q2. What does this print? Why?**

```go
a := []int{1, 2, 3, 4, 5}
b := a[1:3]
b[0] = 999
fmt.Println(a)
fmt.Println(b)
```

A:
```
[1 999 3 4 5]
[999 3]
```

`b` is a slice of `a`'s backing array starting at index 1. They **share the same memory**.
Changing `b[0]` (which is `a[1]`) modifies `a` as well.

---

**Q3. What does this print?**

```go
a := []int{1, 2, 3}
b := a
b = append(b, 4, 5, 6, 7)
a[0] = 999
fmt.Println(a)
fmt.Println(b)
```

A:
```
[999 2 3]
[1 2 3 4 5 6 7]
```

`b := a` shares the backing array initially. But `append` exceeds capacity (was 3),
so a **new array** is allocated for `b`. After that, `a` and `b` are completely independent.

---

**Q4. How do you safely copy a slice without sharing the backing array?**

A: Two common ways:

```go
src := []int{1, 2, 3}

// Option 1: built-in copy()
dst := make([]int, len(src))
copy(dst, src)

// Option 2: append to nil
dst2 := append([]int{}, src...)
```

Both give a fully independent copy. Changing `dst` won't affect `src`.

---

**Q5. What is the three-index slice `s[low:high:max]`? When would you use it?**

A: The third index limits the **capacity** of the new slice: `cap = max - low`.

```go
a := []int{1, 2, 3, 4, 5}
b := a[1:3:4]   // len=2, cap=3
```

Without it, `b := a[1:3]` has `cap=4` — which means `append(b, x)` can overwrite `a[3]`
since there's room in the shared array. The three-index form prevents that by forcing
`append` to allocate a new array sooner.

---

## Coding Questions

---

**C1. Remove duplicates from a sorted slice**

Write `RemoveDuplicatesSorted(s []int) []int` that removes duplicates in place from a sorted slice. Do not allocate a new slice.

```
Input:  [1, 1, 2, 3, 3, 3, 4]
Output: [1, 2, 3, 4]
```

A:
```go
func RemoveDuplicatesSorted(s []int) []int {
    if len(s) == 0 {
        return s
    }
    write := 1
    for i := 1; i < len(s); i++ {
        if s[i] != s[i-1] {
            s[write] = s[i]
            write++
        }
    }
    return s[:write]
}
```
Two-pointer in place. O(n) time, O(1) space. Works because the slice is sorted — duplicates are always adjacent.

---

**C2. Remove duplicates from an unsorted slice (preserve order)**

Write `RemoveDuplicates(s []int) []int` that removes duplicates preserving the first occurrence order.

```
Input:  [3, 1, 2, 1, 3, 5]
Output: [3, 1, 2, 5]
```

A:
```go
func RemoveDuplicates(s []int) []int {
    seen := make(map[int]bool)
    write := 0
    for _, v := range s {
        if !seen[v] {
            seen[v] = true
            s[write] = v
            write++
        }
    }
    return s[:write]
}
```
Map for O(1) lookup. O(n) time, O(n) space for the map.

---

**C3. Implement a Stack using a slice**

Implement a `Stack` backed by `[]int` with `Push`, `Pop`, `Peek`, `IsEmpty`.

A:
```go
type Stack struct {
    data []int
}

func (s *Stack) Push(val int) {
    s.data = append(s.data, val)
}

func (s *Stack) Pop() (int, bool) {
    if len(s.data) == 0 {
        return 0, false
    }
    top := s.data[len(s.data)-1]
    s.data = s.data[:len(s.data)-1]
    return top, true
}

func (s *Stack) Peek() (int, bool) {
    if len(s.data) == 0 {
        return 0, false
    }
    return s.data[len(s.data)-1], true
}

func (s *Stack) IsEmpty() bool {
    return len(s.data) == 0
}
```
Append to push (end = top of stack). Shrink slice to pop. No extra allocations on pop.

---

**C4. Rotate a slice left by k positions**

Write `RotateLeft(s []int, k int) []int`.

```
Input:  [1, 2, 3, 4, 5], k=2
Output: [3, 4, 5, 1, 2]
```

A:
```go
func RotateLeft(s []int, k int) []int {
    n := len(s)
    if n == 0 {
        return s
    }
    k = k % n
    return append(s[k:], s[:k]...)
}
```
Reslice and re-append. Note: this returns a new slice sharing parts of the original backing array.
For a true in-place O(1) space solution, use the three-reversal trick.
