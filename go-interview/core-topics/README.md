# Core Topics

The 9 topics in this folder cover approximately **80% of what gets asked in real Go interviews**. Chosen using the 80/20 rule — skip the long tail, master the high-frequency fundamentals.

---

## Why These 9?

Go interviews at companies like Google, Uber, Dropbox, Cloudflare, and HashiCorp consistently test the same core areas. These 9 topics are derived from real interview data, not the full language spec.

---

## Topics

| # | Topic | Priority | Why It's Here |
|---|---|---|---|
| 01 | [Slices](./01-slices/) | P1 | Asked in almost every Go interview — internals, gotchas, memory leaks |
| 02 | [Interfaces](./02-interfaces/) | P1 | The #1 Go design concept — implicit impl, nil interface trap, type assertions |
| 03 | [Error Handling](./03-error-handling/) | P1 | Go's most opinionated area — errors.Is/As, custom errors, typed nil trap |
| 04 | [Goroutines & Channels](./04-goroutines-channels/) | P1 | Go's core strength — every senior interview goes deep here |
| 05 | [Pointers & Receivers](./05-pointers-receivers/) | P2 | The #1 method question — value vs pointer receiver, interface satisfaction |
| 06 | [Maps](./06-maps/) | P2 | Frequent gotchas — nil map, concurrency safety, iteration order |
| 07 | [Defer & Panic](./07-defer-panic/) | P2 | LIFO order, named returns + defer trap, recover pattern |
| 08 | [Sync Basics](./08-sync-basics/) | P2 | Mutex, WaitGroup, Once, sync.Map — asked whenever concurrency comes up |
| 09 | [Context](./09-context/) | P2 | Mandatory for any production Go role — cancellation, timeouts, values |

---

## Priority Guide

| Priority | When to study |
|---|---|
| **P1** — Topics 01–04 | Week 1. These alone cover ~60% of interview questions. |
| **P2** — Topics 05–09 | Week 2. Add another ~20% coverage. |

---

## How Each Topic Folder Is Structured

```
NN-topic/
├── README.md              ← what's in each file and how to approach
├── resources.md           ← ordered reading list (start here if new)
└── question-bank/
    ├── real-interview-q-a.md  ← questions from real interviews, no answers
    ├── easy.md                ← theory Q&A + coding Q&A with answers
    ├── medium.md              ← theory Q&A + coding Q&A with answers
    └── hard.md                ← theory Q&A + coding Q&A with answers
```

---

## Suggested Study Order

1. Read `resources.md` for the topic
2. Attempt `question-bank/real-interview-q-a.md` cold (no peeking)
3. Check answers in `easy.md` → `medium.md` → `hard.md`
4. Re-implement the coding problems from scratch
