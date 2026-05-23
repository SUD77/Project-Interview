# Defer & Panic — Practice Problems (P1–P3)

## How to run tests

```bash
cd go-interview/core-topics/07-defer-panic/practice
```

Run all:
```bash
go test ./...
```

Run one:
```bash
go test -run TestTimed
go test -run TestSafeDiv
go test -run TestProcessFiles
```

Verbose:
```bash
go test -v -run TestSafeDiv
```

## Workflow

1. Open the problem file (e.g. `p1_timed.go`)
2. Fill in the `// TODO: implement`
3. Run the test — red until you implement, green when done
