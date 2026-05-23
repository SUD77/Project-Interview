# Slices — Hard Questions (Gotchas)

These are the traps that trip up even experienced Go developers.

---

**Q1. What is the memory leak problem here? How do you fix it?**

```go
func getHeader(response []byte) []byte {
    return response[:50]
}
```

A: `response[:50]` shares the backing array with the full `response` (potentially megabytes).
   As long as the returned slice is alive, the **entire** array cannot be garbage collected.

Fix — force a copy into a new small array:

```go
func getHeader(response []byte) []byte {
    return append([]byte{}, response[:50]...)
    // OR:
    // result := make([]byte, 50)
    // copy(result, response[:50])
    // return result
}
```

---

**Q2. What does this print? (The silent mutation trap)**

```go
a := make([]int, 3, 5)   // [0 0 0], len=3, cap=5
b := a[:2]                // [0 0], len=2, cap=5 — same backing array!

b = append(b, 99)
fmt.Println(a)
fmt.Println(b)
```

A:
```
[0 0 99]
[0 0 99]
```

`b[:2]` still has `cap=5` pointing into `a`'s array. `append(b, 99)` has room at index 2,
so it writes there — which is also `a[2]`. No new array is allocated. `a` is silently mutated.

Fix: use three-index to limit cap: `b := a[:2:2]`

---

**Q3. What does this print?**

```go
func double(s []int) {
    for i := range s {
        s[i] *= 2
    }
}

func addElement(s []int) []int {
    return append(s, 100)
}

func main() {
    original := []int{1, 2, 3}
    double(original)
    fmt.Println(original)   // A

    result := addElement(original)
    fmt.Println(original)   // B
    fmt.Println(result)     // C
}
```

A:
```
[2 4 6]       ← A: double() mutated elements through the shared pointer
[2 4 6]       ← B: addElement() caused a new allocation, original unchanged
[2 4 6 100]   ← C: result has the new array
```

Key rule: a function can **mutate elements** (via the pointer inside the slice header),
but cannot change the caller's len/cap/pointer without returning the new slice.

---

**Q4. Pre-allocate or grow? What's the difference?**

```go
// A: grow dynamically
func buildA(n int) []int {
    var s []int
    for i := 0; i < n; i++ {
        s = append(s, i)
    }
    return s
}

// B: pre-allocate
func buildB(n int) []int {
    s := make([]int, 0, n)
    for i := 0; i < n; i++ {
        s = append(s, i)
    }
    return s
}
```

A: **B is significantly faster** for large `n`.

- A: starts at cap=0, doubles repeatedly → O(log n) allocations, O(n) copies total
- B: one allocation of size n, zero copies

Interview answer: *"When the final size is known, always `make([]T, 0, n)` before a loop.
It avoids repeated allocations and GC pressure."*

---

## Coding Questions

---

**C1. Merge two sorted slices**

Write `MergeSorted(a, b []int) []int` that merges two sorted slices into a single sorted slice.

```
Input:  [1, 3, 5], [2, 4, 6]
Output: [1, 2, 3, 4, 5, 6]
```

A:
```go
func MergeSorted(a, b []int) []int {
    result := make([]int, 0, len(a)+len(b))
    i, j := 0, 0
    for i < len(a) && j < len(b) {
        if a[i] <= b[j] {
            result = append(result, a[i])
            i++
        } else {
            result = append(result, b[j])
            j++
        }
    }
    result = append(result, a[i:]...)
    result = append(result, b[j:]...)
    return result
}
```
Pre-allocate `len(a)+len(b)` to avoid repeated allocations. O(n+m) time, O(n+m) space.

---

**C2. Find all pairs that sum to a target**

Write `FindPairs(s []int, target int) [][2]int` that returns all unique index pairs whose values sum to target.

```
Input:  [2, 7, 11, 15], target=9
Output: [[0, 1]]
```

A:
```go
func FindPairs(s []int, target int) [][2]int {
    seen := make(map[int]int) // value → index
    var result [][2]int
    for i, v := range s {
        complement := target - v
        if j, ok := seen[complement]; ok {
            result = append(result, [2]int{j, i})
        }
        seen[v] = i
    }
    return result
}
```
Hash map for O(1) complement lookup. O(n) time, O(n) space. Classic two-sum pattern.

---

**C3. Flatten a 2D slice**

Write `Flatten(matrix [][]int) []int`.

```
Input:  [[1, 2], [3, 4], [5]]
Output: [1, 2, 3, 4, 5]
```

A:
```go
func Flatten(matrix [][]int) []int {
    total := 0
    for _, row := range matrix {
        total += len(row)
    }
    result := make([]int, 0, total)
    for _, row := range matrix {
        result = append(result, row...)
    }
    return result
}
```
Two-pass: first compute total size to pre-allocate, then fill. Avoids repeated reallocation in the append loop.
Naive single-pass `append` without pre-allocation causes O(log n) reallocations.

---

**C4. Sliding window maximum (hardest)**

Write `MaxInWindows(s []int, k int) []int` that returns the max of every window of size k.

```
Input:  [1, 3, -1, -3, 5, 3, 6, 7], k=3
Output: [3, 3, 5, 5, 6, 7]
```

A:
```go
func MaxInWindows(s []int, k int) []int {
    result := make([]int, 0, len(s)-k+1)
    deque := make([]int, 0, k) // stores indices, front = max

    for i, v := range s {
        // remove indices outside window
        for len(deque) > 0 && deque[0] < i-k+1 {
            deque = deque[1:]
        }
        // remove indices whose values are smaller than current
        for len(deque) > 0 && s[deque[len(deque)-1]] < v {
            deque = deque[:len(deque)-1]
        }
        deque = append(deque, i)
        if i >= k-1 {
            result = append(result, s[deque[0]])
        }
    }
    return result
}
```
Monotonic deque (a slice used as a double-ended queue). O(n) time. Each element is added and removed at most once.
This is a common hard-level question at senior/staff interviews — tests slice-as-deque pattern.
