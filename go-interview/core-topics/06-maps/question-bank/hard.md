# Maps — Hard Questions

---

**Q1. What is `sync.Map`? When should you use it over map + mutex?**

A: `sync.Map` is a concurrent map in the standard library, optimized for two specific patterns:
1. **Write-once, read-many** (stable key set after init)
2. **Multiple goroutines operate on disjoint key sets** (each goroutine writes different keys)

In other cases, a regular map + `sync.RWMutex` is faster because `sync.Map` uses internal boxing and has overhead per operation.

```go
var m sync.Map

m.Store("key", 42)

v, ok := m.Load("key")
fmt.Println(v, ok)  // 42 true

m.Range(func(k, v interface{}) bool {
    fmt.Println(k, v)
    return true  // return false to stop
})
```

---

**Q2. How does Go's map grow internally?**

A: Go maps use a hash table with **buckets** (each bucket holds 8 key-value pairs). When the load factor exceeds ~6.5 items per bucket, Go allocates a new, larger hash table (doubles the number of buckets) and incrementally migrates existing entries — called **incremental rehashing**.

During rehashing, both old and new buckets exist simultaneously. Reads check both. Writes go to the new table. This avoids a long blocking pause.

---

**Q3. What happens with this code?**

```go
type Point struct{ X, Y int }

m := map[Point]string{}
m[Point{1, 2}] = "origin"
fmt.Println(m[Point{1, 2}])
```

A: Works fine — prints `"origin"`. Structs are comparable if all their fields are comparable. `Point{1, 2}` used as a key is compared field-by-field.

Contrast with:
```go
type Bad struct{ Data []int }
m := map[Bad]string{}  // COMPILE ERROR — slice field makes struct non-comparable
```

---

## Coding Questions

---

**C1. LRU Cache with a map**

Implement a simple LRU cache with `Get(key int) (int, bool)` and `Put(key, value int)` with a max capacity.

A:
```go
type LRUCache struct {
    cap   int
    cache map[int]*list.Element
    list  *list.List
}

type entry struct{ key, val int }

func NewLRU(cap int) *LRUCache {
    return &LRUCache{cap: cap, cache: make(map[int]*list.Element), list: list.New()}
}

func (c *LRUCache) Get(key int) (int, bool) {
    if el, ok := c.cache[key]; ok {
        c.list.MoveToFront(el)
        return el.Value.(*entry).val, true
    }
    return 0, false
}

func (c *LRUCache) Put(key, val int) {
    if el, ok := c.cache[key]; ok {
        el.Value.(*entry).val = val
        c.list.MoveToFront(el)
        return
    }
    if c.list.Len() == c.cap {
        back := c.list.Back()
        c.list.Remove(back)
        delete(c.cache, back.Value.(*entry).key)
    }
    el := c.list.PushFront(&entry{key, val})
    c.cache[key] = el
}
```
Map provides O(1) access; doubly-linked list maintains insertion/access order for eviction.

---

**C2. Two-sum with a map**

Write `TwoSum(nums []int, target int) (int, int)` that returns indices of two numbers summing to target.

A:
```go
func TwoSum(nums []int, target int) (int, int) {
    seen := make(map[int]int) // value → index
    for i, n := range nums {
        if j, ok := seen[target-n]; ok {
            return j, i
        }
        seen[n] = i
    }
    return -1, -1
}
```
O(n) time, O(n) space. Classic map complement lookup.

---

**C3. Detect duplicate in O(n)**

Write `HasDuplicate(s []int) bool` using a map.

A:
```go
func HasDuplicate(s []int) bool {
    seen := make(map[int]struct{}, len(s))
    for _, v := range s {
        if _, ok := seen[v]; ok {
            return true
        }
        seen[v] = struct{}{}
    }
    return false
}
```
`struct{}` as the value type uses zero bytes — more efficient than `bool` for large sets.
