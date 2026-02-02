# Error Handling Pattern

## Overview

Correctly handle and propagate errors in concurrent environments.

## Core Patterns

### 1. Pass Errors Through Channel

```go
type Result struct {
    Value interface{}
    Err   error
}

results := make(chan Result)
go func() {
    value, err := doWork()
    results <- Result{Value: value, Err: err}
}()
```

### 2. Using errgroup

```go
import "golang.org/x/sync/errgroup"

g := new(errgroup.Group)
for _, task := range tasks {
    task := task
    g.Go(func() error {
        return process(task)
    })
}

if err := g.Wait(); err != nil {
    // Handle first error
}
```

### 3. Collect All Errors

```go
var (
    wg     sync.WaitGroup
    mu     sync.Mutex
    errors []error
)

for _, task := range tasks {
    wg.Add(1)
    go func(t Task) {
        defer wg.Done()
        if err := process(t); err != nil {
            mu.Lock()
            errors = append(errors, err)
            mu.Unlock()
        }
    }(task)
}

wg.Wait()
```

## Best Practices

✅ Don't ignore errors
✅ Use Result type
✅ Consider using errgroup
✅ Decide on error handling strategy (first, all, majority)

## Exercises

1. Implement error retry mechanism
2. Implement partial failure handling
3. Use errgroup to process task groups
