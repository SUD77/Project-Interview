# Goroutines & Channels — Practice Problems (P1–P5)

## How to run tests

```bash
cd go-interview/core-topics/04-goroutines-channels/practice
```

Run all:
```bash
go test ./...
```

Run one:
```bash
go test -run TestWorkerPool
go test -run TestMerge
go test -run TestPipeline
go test -run TestReceiveWithTimeout
go test -run TestNoGoroutineLeak
```

Verbose:
```bash
go test -v -run TestWorkerPool
```

## Workflow

1. Open the problem file (e.g. `p1_worker_pool.go`)
2. Fill in the `// TODO: implement`
3. Run the test — red until you implement, green when done
