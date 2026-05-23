# Context — Practice Problems (P1–P4)

## How to run tests

```bash
cd go-interview/core-topics/09-context/practice
```

Run all:
```bash
go test ./...
```

Run one:
```bash
go test -run TestHandlerTimeout
go test -run TestDoWork
go test -run TestGetRequestID
go test -run TestCancelPropagation
```

Verbose:
```bash
go test -v -run TestDoWork
```

## Workflow

1. Open the problem file (e.g. `p1_handler_timeout.go`)
2. Fill in the `// TODO: implement`
3. Run the test — red until you implement, green when done
