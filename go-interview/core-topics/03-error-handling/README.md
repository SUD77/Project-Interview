# Error Handling

## Folder Structure

```
03-error-handling/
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
1. Know `errors.Is` vs `errors.As` — interviewers love this
2. Know the typed nil gotcha (also covered in interfaces)
3. Re-implement custom error wrapping from scratch

---

## What's in Each File

| File | Purpose |
|---|---|
| `resources.md` | Ordered reading list with time estimates |
| `real-interview-q-a.md` | Theory Qs + gotcha code + implementation problems — no answers |
| `easy.md` | error interface, err != nil, panic/recover basics — Q&A + coding with answers |
| `medium.md` | Custom errors, sentinel errors, errors.Is/As, %w — Q&A + coding with answers |
| `hard.md` | Error propagation from goroutines, errgroup, typed nil trap — Q&A + coding with answers |
