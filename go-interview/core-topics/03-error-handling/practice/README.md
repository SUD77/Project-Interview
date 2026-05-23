# Error Handling — Practice Problems (P1–P4)

## How to run tests

```bash
cd go-interview/core-topics/03-error-handling/practice
```

Run all:
```bash
go test ./...
```

Run one:
```bash
go test -run TestValidationError
go test -run TestFetchUser
go test -run TestRetry
go test -run TestRunAll
```

Verbose:
```bash
go test -v -run TestRetry
```

## Workflow

1. Open the problem file (e.g. `p1_validation_error.go`)
2. Fill in the `// TODO: implement`
3. Run the test — red until you implement, green when done
