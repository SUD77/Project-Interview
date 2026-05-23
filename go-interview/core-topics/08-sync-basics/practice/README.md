# Sync Basics — Practice Problems (P1–P4)

## How to run tests

```bash
cd go-interview/core-topics/08-sync-basics/practice
```

Run all:
```bash
go test ./...
```

Run one:
```bash
go test -run TestSafeCounter
go test -run TestGetDB
go test -run TestConcurrentWordCount
go test -run TestCache
```

Verbose:
```bash
go test -v -run TestSafeCounter
```

## Workflow

1. Open the problem file (e.g. `p1_safe_counter.go`)
2. Fill in the `// TODO: implement`
3. Run the test — red until you implement, green when done
