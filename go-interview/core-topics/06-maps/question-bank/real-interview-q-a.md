# Maps — Real Interview Questions

No answers — attempt first, then check easy/medium/hard.

---

## Theory Questions

1. What is the zero value of a map? What operations are safe on it?

2. How do you check if a key exists in a map?

3. What happens if you read a key that doesn't exist?

4. Is it safe to delete from a map while iterating over it?

5. Why is map iteration order non-deterministic in Go?

6. Are maps thread-safe? What are the three options for concurrent map access?

7. What is `sync.Map`? When would you choose it over a regular map + mutex?

8. Can you use a slice as a map key? Why or why not?

9. What is the difference between `m[key]` and `m[key], ok`?

10. How does Go's map grow internally? What triggers a resize?

---

## Coding Questions — "What does this print?"

**C1.**
```go
var m map[string]int
fmt.Println(m["key"])
m["key"] = 1
```

---

**C2.**
```go
m := map[string]int{"a": 1, "b": 2}
delete(m, "a")
delete(m, "z")  // key doesn't exist
fmt.Println(len(m))
```

---

**C3.**
```go
m := map[string]int{}
for i := 0; i < 3; i++ {
    m["count"]++
}
fmt.Println(m["count"])
```

---

**C4.**
```go
m := map[string][]int{}
m["nums"] = append(m["nums"], 1)
m["nums"] = append(m["nums"], 2)
fmt.Println(m["nums"])
```

---

**C5.**
```go
m := map[int]string{1: "one", 2: "two", 3: "three"}
for k, v := range m {
    fmt.Println(k, v)
}
```

---

## Coding Problems — Implementation

**P1. Frequency counter**
Write `WordCount(s string) map[string]int` that counts how many times each word appears.

**P2. Map as a set**
Write `Unique(s []string) []string` that returns only the unique strings using a map as a set.

**P3. Invert a map**
Write `Invert(m map[string]int) map[int]string`. What happens with duplicate values?

**P4. Group by**
Write `GroupBy(items []string, key func(string) string) map[string][]string`.

**P5. Thread-safe counter map**
Implement a `SafeMap` with `Set`, `Get`, and `Delete` methods that are safe for concurrent use.
