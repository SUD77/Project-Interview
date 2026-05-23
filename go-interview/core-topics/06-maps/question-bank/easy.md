# Maps — Easy Questions

---

**Q1. What is the zero value of a map? What is safe to do with it?**

A: `nil`. Reading from a nil map returns the zero value (safe). Writing to a nil map panics.

```go
var m map[string]int
fmt.Println(m["key"])  // 0 — safe
m["key"] = 1           // panic: assignment to entry in nil map

// Always initialize before writing:
m = make(map[string]int)
m["key"] = 1  // ok
```

---

**Q2. How do you check if a key exists?**

A: Use the two-value form:

```go
m := map[string]int{"a": 1}

v, ok := m["a"]
fmt.Println(v, ok)  // 1 true

v, ok = m["z"]
fmt.Println(v, ok)  // 0 false
```

Without `ok`, reading a missing key gives the zero value — indistinguishable from a key that was set to zero.

---

**Q3. How do you delete a key?**

A: `delete(m, key)`. Safe to call even if the key doesn't exist — it's a no-op.

```go
delete(m, "a")  // removes "a"
delete(m, "z")  // no-op, no panic
```

---

**Q4. Is it safe to delete from a map while iterating?**

A: Yes. Go explicitly allows deleting keys during a `range` loop over a map. The deleted key will not appear in subsequent iterations.

```go
m := map[string]int{"a": 1, "b": 2, "c": 3}
for k := range m {
    if k == "b" {
        delete(m, k)
    }
}
```

---

## Coding Questions

---

**C1. Word frequency counter**

Write `WordCount(s string) map[string]int`.

A:
```go
func WordCount(s string) map[string]int {
    counts := make(map[string]int)
    for _, word := range strings.Fields(s) {
        counts[word]++
    }
    return counts
}
```
`m[key]++` works even when the key doesn't exist — it reads the zero value (0) and increments to 1.

---

**C2. Map as a set — Unique**

Write `Unique(s []string) []string` using a map as a set.

A:
```go
func Unique(s []string) []string {
    seen := make(map[string]bool)
    result := make([]string, 0, len(s))
    for _, v := range s {
        if !seen[v] {
            seen[v] = true
            result = append(result, v)
        }
    }
    return result
}
```
`map[string]struct{}` is marginally more memory-efficient than `map[string]bool` for large sets (struct{} takes 0 bytes).

---

**C3. Invert a map**

Write `Invert(m map[string]int) map[int]string`. Last write wins on duplicate values.

A:
```go
func Invert(m map[string]int) map[int]string {
    result := make(map[int]string, len(m))
    for k, v := range m {
        result[v] = k
    }
    return result
}
```
