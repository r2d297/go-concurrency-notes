# Select - Multiplexing Channel Operations

## Overview

The `select` statement allows you to wait on multiple channel operations, similar to `switch` but for channels. It is one of the most powerful features in Go concurrent programming.

## Basic Syntax

```go
select {
case <-ch1:
    // ch1 is ready to receive
case ch2 <- value:
    // ch2 is ready to send
case v := <-ch3:
    // receive from ch3 and use the value
default:
    // all cases are not ready
}
```

## Core Features

### 1. Random Selection

When multiple cases are ready simultaneously, `select` will randomly choose one to execute.

```go
ch1 := make(chan int, 1)
ch2 := make(chan int, 1)

ch1 <- 1
ch2 <- 2

select {
case <-ch1:
    fmt.Println("ch1")
case <-ch2:
    fmt.Println("ch2")
}
// randomly outputs "ch1" or "ch2"
```

### 2. Default Case (Non-blocking)

The `default` case makes select non-blocking.

```go
select {
case v := <-ch:
    fmt.Println(v)
default:
    fmt.Println("No value ready")
}
```

### 3. Timeout Pattern

Implement timeout with `time.After`.

```go
select {
case v := <-ch:
    fmt.Println(v)
case <-time.After(time.Second):
    fmt.Println("Timeout!")
}
```

## Common Patterns

### Pattern 1: Timeout Control

```go
timeout := time.After(5 * time.Second)

for {
    select {
    case work := <-workCh:
        process(work)
    case <-timeout:
        return
    }
}
```

### Pattern 2: Non-blocking Send/Receive

```go
// non-blocking receive
select {
case v := <-ch:
    fmt.Println(v)
default:
    fmt.Println("Nothing to receive")
}

// non-blocking send
select {
case ch <- value:
    fmt.Println("Sent")
default:
    fmt.Println("Channel full")
}
```

### Pattern 3: Multiple Inputs

```go
for {
    select {
    case msg1 := <-ch1:
        handle(msg1)
    case msg2 := <-ch2:
        handle(msg2)
    case msg3 := <-ch3:
        handle(msg3)
    }
}
```

### Pattern 4: Done Signal

```go
for {
    select {
    case <-done:
        return
    case work := <-workCh:
        process(work)
    }
}
```

### Pattern 5: Ticker (Periodic Operations)

```go
ticker := time.NewTicker(time.Second)
defer ticker.Stop()

for {
    select {
    case <-ticker.C:
        doPeriodicWork()
    case <-done:
        return
    }
}
```

## Select Behavior

### Conditions for Case Readiness

| Case Type | Readiness Condition |
|----------|------------|
| Receive | Channel has data or is closed |
| Send | Channel has space (or unbuffered with receiver) |
| Default | Immediately ready |
| Nil Channel | Never ready (disabled) |

### Execution Flow

1. Evaluate all cases
2. If multiple are ready, randomly select one
3. If none are ready and default exists, execute default
4. If none are ready and no default, block and wait

## Empty Select

```go
select {} // blocks forever
```

**Use Cases:**
- Prevent main function from exiting
- Wait for signals (but usually `<-make(chan struct{})` is clearer)

## Common Pitfalls

### Pitfall 1: Nil Channel

```go
var ch chan int // nil

select {
case <-ch:  // never executes
    fmt.Println("Never")
default:
    fmt.Println("Always") // always executes
}
```

### Pitfall 2: Forgetting Default Causes Deadlock

```go
ch := make(chan int)

select {
case <-ch:  // deadlock! no sender
}
```

### Pitfall 3: time.After Leak

```go
// ❌ Wrong: creating new timer each loop iteration
for {
    select {
    case <-time.After(time.Second): // leak!
        // ...
    }
}

// ✅ Correct: reuse timer
timer := time.NewTimer(time.Second)
defer timer.Stop()

for {
    select {
    case <-timer.C:
        // ...
        timer.Reset(time.Second)
    }
}
```

### Pitfall 4: Order Assumptions in Select

```go
// Wrong: don't assume order
select {
case <-ch1:
    // not necessarily executed first
case <-ch2:
    // might execute first
}
```

## Advanced Usage

### 1. Dynamically Enable/Disable Cases

```go
var ch1, ch2 chan int = make(chan int), make(chan int)

for {
    select {
    case v := <-ch1:
        fmt.Println(v)
        ch1 = nil // disable ch1
    case v := <-ch2:
        fmt.Println(v)
    }
}
```

### 2. Priority Select

```go
// prioritize handling highPriority
select {
case work := <-highPriority:
    process(work)
default:
    select {
    case work := <-lowPriority:
        process(work)
    default:
    }
}
```

### 3. Heartbeat Monitoring

```go
heartbeat := time.NewTicker(30 * time.Second)
defer heartbeat.Stop()

timeout := time.After(2 * time.Minute)

for {
    select {
    case <-heartbeat.C:
        checkHealth()
    case <-timeout:
        return errors.New("timeout")
    case work := <-workCh:
        process(work)
    }
}
```

## Performance Considerations

### Select vs If-Else

```go
// Select: ~50-100 ns
select {
case <-ch:
}

// If: ~1 ns
if ready {
}
```

**Recommendations:**
- Use select when waiting on channels
- Use if for simple conditional checks

### Optimization Tips

1. **Avoid creating timers in loops**
2. **Use default to avoid unnecessary blocking**
3. **Nil channel is clearer than default**

## Practical Examples

### Example 1: Request Timeout

```go
func fetchWithTimeout(url string, timeout time.Duration) (string, error) {
    resultCh := make(chan string, 1)
    errCh := make(chan error, 1)

    go func() {
        result, err := fetch(url)
        if err != nil {
            errCh <- err
            return
        }
        resultCh <- result
    }()

    select {
    case result := <-resultCh:
        return result, nil
    case err := <-errCh:
        return "", err
    case <-time.After(timeout):
        return "", errors.New("timeout")
    }
}
```

### Example 2: Rate Limiting

```go
func rateLimited() {
    ticker := time.NewTicker(200 * time.Millisecond)
    defer ticker.Stop()

    for req := range requests {
        select {
        case <-ticker.C:
            process(req)
        case <-done:
            return
        }
    }
}
```

### Example 3: Task Cancellation

```go
func worker(ctx context.Context, jobs <-chan Job) {
    for {
        select {
        case <-ctx.Done():
            return
        case job := <-jobs:
            process(job)
        }
    }
}
```

## Learning Objectives

After completing this chapter, you should be able to:

- [x] Use select to handle multiple channels
- [x] Implement timeout and cancellation
- [x] Use default case for non-blocking operations
- [x] Dynamically enable/disable cases
- [x] Avoid common select pitfalls
- [x] Choose appropriate concurrency patterns

## Exercises

1. Implement an HTTP request function with timeout
2. Implement a priority queue using select
3. Implement a heartbeat monitoring system
4. Merge multiple channels using select
5. Implement a cancellable long-running operation

## Next Steps

Learn [WaitGroup](../waitgroup/) - Waiting for Multiple Goroutines to Complete
