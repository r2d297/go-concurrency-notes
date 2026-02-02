# Pipeline Pattern

## Overview

Pipeline is a powerful concurrency pattern that breaks down data processing into multiple stages, where each stage is connected through channels, and data flows from one stage to the next.

## Core Concepts

### What is a Pipeline?

A Pipeline is a series of processing stages connected through channels:

```
Input → Stage 1 → Stage 2 → Stage 3 → Output
```

Each stage:
- Receives upstream data (through channel)
- Performs some processing
- Sends results downstream (through channel)

### Pipeline Characteristics

✅ **Modular** - Each stage is independent and reusable
✅ **Composable** - Stages can be combined in any way
✅ **Concurrent** - Stages can execute concurrently
✅ **Clear** - Data flow is obvious
✅ **Testable** - Each stage can be tested independently

## Basic Pattern

### Simplest Pipeline

```go
// Stage 1: Generate numbers
func generate(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for _, n := range nums {
            out <- n
        }
    }()
    return out
}

// Stage 2: Square
func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            out <- n * n
        }
    }()
    return out
}

// Usage
for n := range square(generate(1, 2, 3, 4)) {
    fmt.Println(n) // 1, 4, 9, 16
}
```

## Pipeline Design Principles

### 1. Each Stage is a Function

```go
func stage(in <-chan InputType) <-chan OutputType {
    out := make(chan OutputType)
    go func() {
        defer close(out)
        for input := range in {
            result := process(input)
            out <- result
        }
    }()
    return out
}
```

### 2. Sender Closes Channel

```go
go func() {
    defer close(out)  // Sender is responsible for closing
    // Processing logic
}()
```

### 3. Use Unidirectional Channels

```go
// Input read-only, output write-only
func stage(in <-chan Input) <-chan Output
```

### 4. Range Over Input

```go
for input := range in {
    // Process
}
```

## Common Pipeline Patterns

### Pattern 1: Generator

```go
func generator[T any](values ...T) <-chan T {
    out := make(chan T)
    go func() {
        defer close(out)
        for _, v := range values {
            out <- v
        }
    }()
    return out
}
```

### Pattern 2: Filter

```go
func filter[T any](in <-chan T, predicate func(T) bool) <-chan T {
    out := make(chan T)
    go func() {
        defer close(out)
        for v := range in {
            if predicate(v) {
                out <- v
            }
        }
    }()
    return out
}
```

### Pattern 3: Map

```go
func mapStage[In, Out any](in <-chan In, fn func(In) Out) <-chan Out {
    out := make(chan Out)
    go func() {
        defer close(out)
        for v := range in {
            out <- fn(v)
        }
    }()
    return out
}
```

### Pattern 4: Reduce

```go
func reduce[T any](in <-chan T, fn func(T, T) T) T {
    var result T
    first := true
    for v := range in {
        if first {
            result = v
            first = false
        } else {
            result = fn(result, v)
        }
    }
    return result
}
```

## Practical Examples

### Example 1: Data Processing Pipeline

```go
// Read file → Process lines → Filter → Transform → Output
func processFile(filename string) <-chan Result {
    // Stage 1: Read lines
    lines := readLines(filename)

    // Stage 2: Filter empty lines
    filtered := filter(lines, func(s string) bool {
        return strings.TrimSpace(s) != ""
    })

    // Stage 3: Parse
    parsed := mapStage(filtered, parseLine)

    // Stage 4: Validate
    validated := filter(parsed, validate)

    // Stage 5: Transform
    results := mapStage(validated, transform)

    return results
}
```

### Example 2: HTTP Request Pipeline

```go
func fetchURLs(urls []string) <-chan Response {
    // Stage 1: Generate URLs
    urlStream := generator(urls...)

    // Stage 2: Send requests
    responses := mapStage(urlStream, fetchURL)

    // Stage 3: Filter errors
    valid := filter(responses, func(r Response) bool {
        return r.Error == nil
    })

    return valid
}
```

### Example 3: Data Transformation Pipeline

```go
func processNumbers(nums []int) []int {
    // Stage 1: Generate
    stream := generator(nums...)

    // Stage 2: Filter evens
    evens := filter(stream, func(n int) bool {
        return n%2 == 0
    })

    // Stage 3: Square
    squared := mapStage(evens, func(n int) int {
        return n * n
    })

    // Collect results
    var results []int
    for n := range squared {
        results = append(results, n)
    }
    return results
}
```

## Graceful Shutdown

### Problem: How to Terminate Pipeline Early?

```go
// Using done channel
func stage(done <-chan struct{}, in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            select {
            case out <- n:
            case <-done:
                return  // Exit early
            }
        }
    }()
    return out
}
```

### Using Context

```go
func stage(ctx context.Context, in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for {
            select {
            case n, ok := <-in:
                if !ok {
                    return
                }
                select {
                case out <- n:
                case <-ctx.Done():
                    return
                }
            case <-ctx.Done():
                return
            }
        }
    }()
    return out
}
```

## Performance Optimization

### 1. Use Buffered Channels

```go
// Reduce blocking
out := make(chan int, 100)
```

### 2. Batch Processing

```go
func batchStage(in <-chan Item, batchSize int) <-chan []Item {
    out := make(chan []Item)
    go func() {
        defer close(out)
        batch := make([]Item, 0, batchSize)
        for item := range in {
            batch = append(batch, item)
            if len(batch) >= batchSize {
                out <- batch
                batch = make([]Item, 0, batchSize)
            }
        }
        if len(batch) > 0 {
            out <- batch
        }
    }()
    return out
}
```

### 3. Parallel Stages

```go
// Launch multiple identical stages for parallel processing
func parallelStage(in <-chan int, workers int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup

    for i := 0; i < workers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for n := range in {
                out <- process(n)
            }
        }()
    }

    go func() {
        wg.Wait()
        close(out)
    }()

    return out
}
```

## Common Pitfalls

### Pitfall 1: Forgetting to Close Channel

```go
// ❌ Wrong: Causes deadlock
func bad(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range nums {
            out <- n
        }
        // Forgot close(out)
    }()
    return out
}

// for range will wait forever
for n := range bad(1, 2, 3) {
    fmt.Println(n)
}
```

### Pitfall 2: Not Handling Cancellation

```go
// ❌ Wrong: Cannot terminate early
func bad(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            out <- n  // Blocks forever if no receiver
        }
    }()
    return out
}
```

### Pitfall 3: Goroutine Leak

```go
// ❌ Wrong: If consumer exits early
func leak() {
    ch := generate(1, 2, 3, 4, 5)

    // Read only one
    fmt.Println(<-ch)
    // generate goroutine still running, trying to send remaining data
}
```

## Best Practices

1. **Always close channels** - Sender's responsibility
2. **Use defer close** - Ensure closure
3. **Provide cancellation mechanism** - done channel or context
4. **Unidirectional channels** - Clear input/output
5. **Document** - Explain when closed
6. **Test** - Test both normal and cancellation flows

## Learning Objectives

After completing this chapter, you should be able to:

- [x] Understand the Pipeline pattern concept
- [x] Design and implement multi-stage pipelines
- [x] Compose different stages
- [x] Properly close pipelines
- [x] Implement cancellable pipelines
- [x] Optimize pipeline performance

## Exercises

1. Implement a file processing pipeline
2. Create an HTTP crawler pipeline
3. Implement cancellable pipeline
4. Optimize pipeline performance (buffering, parallelism)
5. Implement generic pipeline utility functions

## Next Steps

Learn [Fan-out/Fan-in](../fan-out-fan-in/) - Parallel processing and result aggregation
