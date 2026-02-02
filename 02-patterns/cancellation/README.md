# Cancellation Pattern

## Overview

The cancellation pattern is used to gracefully stop running goroutines and operations.

## Core Methods

### 1. Done Channel

```go
done := make(chan struct{})

go func() {
    for {
        select {
        case <-done:
            return
        default:
            work()
        }
    }
}()

close(done) // Cancel
```

### 2. Context

```go
ctx, cancel := context.WithCancel(context.Background())

go func() {
    for {
        select {
        case <-ctx.Done():
            return
        default:
            work()
        }
    }
}()

cancel() // Cancel
```

### 3. Timeout

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

select {
case result := <-ch:
    return result
case <-ctx.Done():
    return ctx.Err()
}
```

## Best Practices

✅ Always provide a cancellation mechanism
✅ Use context to propagate cancellation
✅ Check ctx.Done()
✅ Use defer cancel()

## Exercises

1. Implement cancellable file download
2. Implement database query with timeout
3. Implement cascading cancellation
