# Interfaces — Practice Problems (P1–P4)

## How to run tests

```bash
cd go-interview/core-topics/02-interfaces/practice
```

Run all:
```bash
go test ./...
```

Run one:
```bash
go test -run TestShape
go test -run TestPrintAll
go test -run TestDescribe
go test -run TestBuffer
```

Verbose:
```bash
go test -v -run TestShape
```

## Workflow

1. Open the problem file (e.g. `p1_shape.go`)
2. Fill in the `// TODO: implement`
3. Run the test — red until you implement, green when done
