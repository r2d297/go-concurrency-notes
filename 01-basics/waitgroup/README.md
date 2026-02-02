# WaitGroup - Waiting for Multiple Goroutines to Complete

## Overview

`sync.WaitGroup` is a synchronization primitive provided by the Go standard library for waiting for a group of goroutines to complete.

## Basic Usage

```go
var wg sync.WaitGroup

for i := 0; i < 5; i++ {
    wg.Add(1)          // Increment counter
    go func(id int) {
        defer wg.Done()  // Decrement counter
        // Do some work
        fmt.Println(id)
    }(i)
}

wg.Wait()  // Block until counter is 0
```

## Core Methods

### Add(delta int)

Increment (or decrement) the counter.

```go
wg.Add(1)   // +1
wg.Add(5)   // +5
wg.Add(-1)  // -1 (equivalent to Done())
```

### Done()

Decrement the counter (equivalent to `Add(-1)`).

```go
wg.Done()
```

### Wait()

Block until the counter becomes 0.

```go
wg.Wait()
```

## Usage Rules

### ✅ Correct Usage

```go
var wg sync.WaitGroup

// 1. Add before starting goroutine
for i := 0; i < 10; i++ {
    wg.Add(1)  // Add in main goroutine
    go func(id int) {
        defer wg.Done()
        work(id)
    }(i)
}

wg.Wait()
```

### ❌ Incorrect Usage

```go
var wg sync.WaitGroup

// Wrong: Add inside goroutine
for i := 0; i < 10; i++ {
    go func(id int) {
        wg.Add(1)  // Race condition!
        defer wg.Done()
        work(id)
    }(i)
}

wg.Wait()  // May return before Add
```

## Common Patterns

### Pattern 1: Parallel Task Processing

```go
func processTasks(tasks []Task) {
    var wg sync.WaitGroup

    for _, task := range tasks {
        wg.Add(1)
        go func(t Task) {
            defer wg.Done()
            process(t)
        }(task)
    }

    wg.Wait()
}
```

### Pattern 2: Worker Pool

```go
func workerPool(jobs []Job, numWorkers int) {
    jobCh := make(chan Job, len(jobs))
    var wg sync.WaitGroup

    // Start workers
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobCh {
                process(job)
            }
        }()
    }

    // Send tasks
    for _, job := range jobs {
        jobCh <- job
    }
    close(jobCh)

    wg.Wait()
}
```

### Pattern 3: Collecting Results

```go
func collectResults(inputs []Input) []Result {
    results := make([]Result, len(inputs))
    var wg sync.WaitGroup

    for i, input := range inputs {
        wg.Add(1)
        go func(idx int, in Input) {
            defer wg.Done()
            results[idx] = process(in)
        }(i, input)
    }

    wg.Wait()
    return results
}
```

### Pattern 4: Error Handling

```go
func processWithErrors(tasks []Task) []error {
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
    return errors
}
```

## Common Pitfalls

### Pitfall 1: Passing WaitGroup by Value

```go
// ❌ Wrong: Passing by value copies WaitGroup
func worker(wg sync.WaitGroup) {
    defer wg.Done()  // Won't affect original wg
    // ...
}

// ✅ Correct: Pass by pointer
func worker(wg *sync.WaitGroup) {
    defer wg.Done()  // Correct
    // ...
}
```

### Pitfall 2: Mismatched Add and Done

```go
// ❌ Wrong: More Done than Add
wg.Add(1)
wg.Done()
wg.Done()  // panic: negative WaitGroup counter

// ❌ Wrong: Forgot Done
wg.Add(1)
go func() {
    // Forgot wg.Done()
}()
wg.Wait()  // Wait forever
```

### Pitfall 3: Add Inside Goroutine

```go
// ❌ Wrong: Race condition
for i := 0; i < 10; i++ {
    go func() {
        wg.Add(1)  // May execute after Wait
        defer wg.Done()
    }()
}
wg.Wait()

// ✅ Correct
for i := 0; i < 10; i++ {
    wg.Add(1)  // In main goroutine
    go func() {
        defer wg.Done()
    }()
}
wg.Wait()
```

### Pitfall 4: Reusing WaitGroup

```go
// ❌ Wrong: Unsafe reuse
wg.Add(1)
go func() {
    defer wg.Done()
}()
wg.Wait()

wg.Add(1)  // Might have issues if Wait above is still running
go func() {
    defer wg.Done()
}()
wg.Wait()

// ✅ Correct: Ensure Wait completes before reuse
wg.Wait()
// Ensure no other goroutine is using wg
wg.Add(1)
```

## Comparison with Other Primitives

### WaitGroup vs Channel

```go
// Using WaitGroup
var wg sync.WaitGroup
wg.Add(1)
go func() {
    defer wg.Done()
    work()
}()
wg.Wait()

// Using Channel
done := make(chan struct{})
go func() {
    work()
    close(done)
}()
<-done
```

**When to use?**
- **WaitGroup**: Waiting for multiple goroutines
- **Channel**: Waiting for a single goroutine, or when data needs to be passed

### WaitGroup vs errgroup

```go
import "golang.org/x/sync/errgroup"

// WaitGroup: No error handling
var wg sync.WaitGroup
for _, task := range tasks {
    wg.Add(1)
    go func(t Task) {
        defer wg.Done()
        _ = process(t)  // Ignore errors
    }(task)
}
wg.Wait()

// errgroup: Automatic error handling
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

## Advanced Usage

### Limiting Concurrency

```go
func processWithLimit(tasks []Task, maxConcurrent int) {
    var wg sync.WaitGroup
    sem := make(chan struct{}, maxConcurrent)

    for _, task := range tasks {
        wg.Add(1)
        sem <- struct{}{}  // Acquire token

        go func(t Task) {
            defer wg.Done()
            defer func() { <-sem }()  // Release token
            process(t)
        }(task)
    }

    wg.Wait()
}
```

### Waiting with Timeout

```go
func waitWithTimeout(wg *sync.WaitGroup, timeout time.Duration) bool {
    done := make(chan struct{})

    go func() {
        wg.Wait()
        close(done)
    }()

    select {
    case <-done:
        return true
    case <-time.After(timeout):
        return false
    }
}
```

### Wrapping with Cancellation

```go
func waitWithContext(ctx context.Context, wg *sync.WaitGroup) error {
    done := make(chan struct{})

    go func() {
        wg.Wait()
        close(done)
    }()

    select {
    case <-done:
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}
```

## Performance Considerations

### WaitGroup Overhead

```
Operation    Time
------------------
Add          ~20-30 ns
Done         ~20-30 ns
Wait         ~50-100 ns
```

### Best Practices

1. **Use defer**
   ```go
   go func() {
       defer wg.Done()  // Ensure always called
       // ...
   }()
   ```

2. **Add before starting**
   ```go
   wg.Add(1)  // Add first
   go func() {
       defer wg.Done()
   }()
   ```

3. **Pass by pointer**
   ```go
   func worker(wg *sync.WaitGroup) {
       defer wg.Done()
   }
   ```

## Debugging Tips

### Detecting Leaks

```go
func TestNoLeak(t *testing.T) {
    before := runtime.NumGoroutine()

    var wg sync.WaitGroup
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            time.Sleep(10 * time.Millisecond)
        }()
    }

    wg.Wait()
    time.Sleep(100 * time.Millisecond)

    after := runtime.NumGoroutine()
    if after > before {
        t.Errorf("Leaked %d goroutines", after-before)
    }
}
```

### Detecting Add/Done Mismatches

Use the `-race` flag to detect certain issues:

```bash
go test -race
```

## Learning Objectives

After completing this chapter, you should be able to:

- [x] Correctly use WaitGroup to wait for goroutines
- [x] Avoid common WaitGroup errors
- [x] Choose between WaitGroup vs Channel
- [x] Implement rate limiting and timeouts
- [x] Understand WaitGroup performance characteristics

## Exercises

1. Implement concurrent file downloads using WaitGroup
2. Implement a WaitGroup with timeout
3. Use WaitGroup and semaphore to limit concurrency
4. Implement a cancellable task group
5. Compare performance of WaitGroup and errgroup

## Summary

WaitGroup is a fundamental tool for Go concurrent programming:
- ✅ Simple to use
- ✅ High performance
- ✅ Ideal for waiting for multiple goroutines
- ⚠️ Need to carefully match Add/Done
- ⚠️ Must pass by pointer

## Next Steps

Congratulations on completing 01-basics! Continue learning with [02-patterns](../../02-patterns/) - Concurrent Design Patterns
