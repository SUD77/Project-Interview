# Defer & Panic

## Folder Structure

```
07-defer-panic/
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
1. Read `resources.md` — 30 min
2. Drill `question-bank/easy.md`

**If you know the basics:**
1. Open `question-bank/real-interview-q-a.md` — attempt cold
2. Cross-check in easy/medium/hard

**Day-before review:**
1. LIFO order — know it without thinking
2. Named return + defer interaction — very common gotcha question
3. Defer in a loop anti-pattern

---

## What's in Each File

| File | Purpose |
|---|---|
| `resources.md` | Ordered reading list with time estimates |
| `real-interview-q-a.md` | Theory Qs + gotcha code + implementation problems — no answers |
| `easy.md` | defer basics, LIFO order, when to panic — Q&A + coding with answers |
| `medium.md` | defer with loops, deferred function args evaluated early — Q&A + coding with answers |
| `hard.md` | Named return + defer, recover in middleware, defer performance — Q&A + coding with answers |
