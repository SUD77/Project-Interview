# Interfaces

## Folder Structure

```
02-interfaces/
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

**If you're new to interfaces:**
1. Read `resources.md` first — takes ~45 min
2. Drill `question-bank/easy.md`

**If you know the basics:**
1. Open `question-bank/real-interview-q-a.md` — attempt cold
2. Cross-check in easy/medium/hard

**Day-before review:**
1. The nil interface vs typed nil gotcha — know it cold
2. Method sets rule: `T` vs `*T` and interface satisfaction
3. Re-implement the coding problems from scratch

---

## What's in Each File

| File | Purpose |
|---|---|
| `resources.md` | Ordered reading list with time estimates |
| `real-interview-q-a.md` | Theory Qs + "what does this print?" + implementation problems — no answers |
| `easy.md` | Implicit implementation, type assertions, empty interface — Q&A + coding with answers |
| `medium.md` | Interface internals, method sets, interface composition — Q&A + coding with answers |
| `hard.md` | Nil interface vs typed nil, interface performance, duck typing — Q&A + coding with answers |
