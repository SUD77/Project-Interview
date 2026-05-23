# Slices — Practice Problems (P1–P8)

## How to run tests

```bash
cd go-interview/core-topics/01-slices/practice
```

Run all problems:
```bash
go test ./...
```

Run one problem:
```bash
go test -run TestReverse
go test -run TestRemoveDuplicatesSorted
go test -run TestRemoveDuplicates
go test -run TestStack
go test -run TestRotateLeft
go test -run TestMergeSorted
go test -run TestFindPairs
go test -run TestFlatten
```

Verbose output (shows pass/fail per test case):
```bash
go test -v -run TestReverse
```

## Workflow

1. Open the problem file (e.g. `p1_reverse.go`)
2. Fill in the `// TODO: implement`
3. Run the test — red until you implement, green when done
