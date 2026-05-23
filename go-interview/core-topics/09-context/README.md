# Context

## Folder Structure

```
09-context/
├── README.md              ← you are here
├── resources.md           ← ordered reading list (start here if new)
└── question-bank/
    ├── real-interview-q-a.md   ← questions from real Go interviews (no answers)
    ├── easy.md                 ← theory Q&A + coding Q&A with answers
    ├── medium.md               ← theory Q&A + coding Q&A with answers
    └── hard.md                 ← theory Q&A + coding Q&A with answers
```

---

## How to Approach

**If you're new:**
1. Read `resources.md` — 45 min
2. Drill `question-bank/easy.md`

**If you know the basics:**
1. Open `question-bank/real-interview-q-a.md` — attempt cold
2. Cross-check in easy/medium/hard

**Day-before review:**
1. WithCancel vs WithTimeout vs WithDeadline differences
2. Why you must never store context in a struct
3. Re-implement an HTTP handler with context cancellation from scratch

---

## What's in Each File

| File | Purpose |
|---|---|
| `resources.md` | Ordered reading list with time estimates |
| `real-interview-q-a.md` | Theory Qs + gotcha code + implementation problems — no answers |
| `easy.md` | What context is, WithCancel, passing to functions — Q&A + coding with answers |
| `medium.md` | WithTimeout vs WithDeadline, context.Value anti-patterns — Q&A + coding with answers |
| `hard.md` | Context propagation across goroutines, leak detection, HTTP middleware — Q&A + coding with answers |
