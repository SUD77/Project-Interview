# Pointers & Receivers

## Folder Structure

```
05-pointers-receivers/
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
1. The three rules for when to use pointer receiver — know them cold
2. Method set rule: `T` vs `*T` and interface satisfaction
3. Why copying a mutex is dangerous

---

## What's in Each File

| File | Purpose |
|---|---|
| `resources.md` | Ordered reading list with time estimates |
| `real-interview-q-a.md` | Theory Qs + gotcha code + implementation problems — no answers |
| `easy.md` | Pointer basics, value vs pointer receiver rules — Q&A + coding with answers |
| `medium.md` | Method sets, interface satisfaction, consistency rule — Q&A + coding with answers |
| `hard.md` | Mutex receiver, escape analysis, copying pitfalls — Q&A + coding with answers |
