# Sync Basics

## Folder Structure

```
08-sync-basics/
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
1. Mutex vs RWMutex — when to use which
2. WaitGroup pitfalls (Add before go, not inside)
3. Re-implement a thread-safe cache from scratch

---

## What's in Each File

| File | Purpose |
|---|---|
| `resources.md` | Ordered reading list with time estimates |
| `real-interview-q-a.md` | Theory Qs + gotcha code + implementation problems — no answers |
| `easy.md` | Mutex, WaitGroup basics, race conditions — Q&A + coding with answers |
| `medium.md` | RWMutex, Once, deadlock patterns — Q&A + coding with answers |
| `hard.md` | sync.Pool, atomic ops, thread-safe cache, detect race — Q&A + coding with answers |
