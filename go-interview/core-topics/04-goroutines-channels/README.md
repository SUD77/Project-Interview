# Goroutines & Channels

## Folder Structure

```
04-goroutines-channels/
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
1. Read `resources.md` — takes ~1.5 hours (this topic needs more reading)
2. Drill `question-bank/easy.md`

**If you know the basics:**
1. Open `question-bank/real-interview-q-a.md` — attempt cold
2. Cross-check in easy/medium/hard

**Day-before review:**
1. The loop variable capture gotcha — know it cold
2. Goroutine leak patterns and how to prevent them
3. Re-implement worker pool and fan-out/fan-in from scratch

---

## What's in Each File

| File | Purpose |
|---|---|
| `resources.md` | Ordered reading list with time estimates |
| `real-interview-q-a.md` | Theory Qs + gotcha code + implementation problems — no answers |
| `easy.md` | go keyword, goroutine basics, unbuffered vs buffered channels — Q&A + coding with answers |
| `medium.md` | select, goroutine leaks, nil channels, closing channels — Q&A + coding with answers |
| `hard.md` | GMP model, worker pool, fan-out/fan-in, pipeline pattern — Q&A + coding with answers |
