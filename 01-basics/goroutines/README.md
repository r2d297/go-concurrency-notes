# Goroutines - Go's Lightweight Threads

## Overview

Goroutines are the core of Go's concurrent programming. They are lightweight execution threads managed by the Go runtime.

## What is a Goroutine?

A Goroutine is an independent execution unit that can run concurrently with other goroutines. It is not an OS thread, but rather a user-space thread scheduled by the Go runtime.

### Goroutine vs Thread

| Feature | Goroutine | OS Thread |
|---------|-----------|-----------|
| Initial Stack Size | 2KB (growable) | 1-2MB (fixed) |
| Creation Overhead | ~2μs | ~1ms |
| Memory Overhead | Very small | Larger |
| Scheduler | Go runtime | Operating system |
| Context Switch | ~0.2μs | ~1-2μs |
| Maximum Count | Millions | Thousands |
| Switching Cost | Low | High |

## Creating Goroutines

### Basic Syntax

```go
go function(args)
```

Use the `go` keyword to start a new goroutine.

### Examples

```go
// 1. Start an anonymous function
go func() {
    fmt.Println("Hello from goroutine")
}()

// 2. Start a named function
go processData(data)

// 3. Goroutine with parameters
go func(msg string) {
    fmt.Println(msg)
}("Hello")
```

## Core Concepts

### 1. Concurrent Execution

Goroutines execute concurrently with the main function and do not block its continued execution.

```go
func main() {
    go sayHello()
    // Main function continues, doesn't wait for sayHello to complete
    fmt.Println("main function")
}
```

### 2. Main Function Exit Problem

When the main function returns, all goroutines are terminated, regardless of whether they have completed.

```go
func main() {
    go func() {
        time.Sleep(time.Second)
        fmt.Println("This might not print")
    }()
    // main returns immediately, goroutine may not get a chance to execute
}
```

### 3. Goroutine Leaks

Goroutines that are permanently blocked or cannot exit will cause leaks.

```go
// Leak example
func leak() {
    ch := make(chan int)
    go func() {
        val := <-ch // Blocks forever, goroutine leaks
        fmt.Println(val)
    }()
} // Function returns, but goroutine is still running
```

## Common Patterns

### 1. Wait for Completion

Use a channel to wait for goroutine completion:

```go
func main() {
    done := make(chan bool)
    go func() {
        fmt.Println("Working...")
        done <- true
    }()
    <-done // Wait for completion
}
```

### 2. Passing Parameters

Be careful when starting goroutines in loops:

```go
// Wrong: All goroutines may see the same i
for i := 0; i < 5; i++ {
    go func() {
        fmt.Println(i) // May all print 5
    }()
}

// Correct: Pass parameter
for i := 0; i < 5; i++ {
    go func(i int) {
        fmt.Println(i) // Prints 0, 1, 2, 3, 4
    }(i)
}

// Or create local variable (Go 1.22+)
for i := 0; i < 5; i++ {
    i := i // Create new variable
    go func() {
        fmt.Println(i)
    }()
}
```

### 3. Graceful Exit

Use context or done channel to control exit:

```go
func worker(done <-chan bool) {
    for {
        select {
        case <-done:
            return
        default:
            // Do some work
            time.Sleep(time.Millisecond * 100)
        }
    }
}

func main() {
    done := make(chan bool)
    go worker(done)

    time.Sleep(time.Second)
    close(done) // Notify worker to exit
}
```

## GOMAXPROCS

`GOMAXPROCS` controls the number of OS threads that can execute Go code simultaneously.

```go
import "runtime"

// Get current value
n := runtime.GOMAXPROCS(0)

// Set to CPU core count
runtime.GOMAXPROCS(runtime.NumCPU())

// Set to specific value
runtime.GOMAXPROCS(4)
```

### When to Adjust GOMAXPROCS?

- **CPU-intensive tasks**: Set to CPU core count
- **I/O-intensive tasks**: Can set to 2x core count or more
- **Default value**: Go 1.5+ defaults to CPU core count

## Scheduler

### GPM Model

- **G (Goroutine)**: User-created goroutines
- **P (Processor)**: Logical processors, count equals GOMAXPROCS
- **M (Machine)**: OS threads

### Scheduling Events

1. Goroutine performs blocking operation (e.g., channel, sleep)
2. Goroutine yields voluntarily (runtime.Gosched())
3. System calls
4. Garbage collection
5. Running too long (~10ms)

## Performance Considerations

### 1. Goroutines are Cheap, but Not Free

```go
// Can create many goroutines
for i := 0; i < 100000; i++ {
    go doWork(i)
}
```

### 2. Limit Concurrency

For resource-intensive tasks, use the worker pool pattern:

```go
func processWithPool(jobs []Job) {
    const numWorkers = 10
    jobsChan := make(chan Job, len(jobs))

    // Start fixed number of workers
    var wg sync.WaitGroup
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go worker(jobsChan, &wg)
    }

    // Distribute tasks
    for _, job := range jobs {
        jobsChan <- job
    }
    close(jobsChan)

    wg.Wait()
}
```

### 3. Stack Growth Cost

Although stacks can grow, frequent growth impacts performance.

## Common Pitfalls

### 1. Forgetting to Wait for Goroutines

```go
// Wrong
func main() {
    for i := 0; i < 10; i++ {
        go fmt.Println(i)
    }
    // main exits immediately, goroutines may not execute
}

// Correct
func main() {
    var wg sync.WaitGroup
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            fmt.Println(i)
        }(i)
    }
    wg.Wait()
}
```

### 2. Goroutine Leaks

```go
// Permanently blocked goroutine
func leak() {
    ch := make(chan int)
    go func() {
        <-ch // Waits forever
    }()
}
```

### 3. Shared Variable Issues

```go
// Race condition
var counter int
for i := 0; i < 1000; i++ {
    go func() {
        counter++ // Unsafe!
    }()
}
```

## Debugging Techniques

### 1. Detect Goroutine Leaks

```go
import "runtime"

func countGoroutines() int {
    return runtime.NumGoroutine()
}

// In tests
func TestNoLeak(t *testing.T) {
    before := runtime.NumGoroutine()

    // Execute test code

    time.Sleep(time.Second)
    after := runtime.NumGoroutine()

    if after > before {
        t.Errorf("goroutine leak: before=%d, after=%d", before, after)
    }
}
```

### 2. Goroutine Profile

```go
import _ "net/http/pprof"

// Start pprof server
go func() {
    http.ListenAndServe("localhost:6060", nil)
}()

// Visit http://localhost:6060/debug/pprof/goroutine
```

## Learning Objectives

After completing this chapter, you should be able to:

- [x] Create and start goroutines
- [x] Understand the difference between goroutines and threads
- [x] Correctly pass parameters to goroutines
- [x] Wait for goroutines to complete
- [x] Identify and avoid goroutine leaks
- [x] Understand the role of GOMAXPROCS
- [x] Understand basic principles of the Go scheduler

## Exercises

1. Create a program that starts 100 goroutines, each printing its own number
2. Implement a function that concurrently computes the first 10 Fibonacci numbers
3. Write a program that leaks goroutines, then fix it
4. Implement concurrent file reading using goroutines

## Next Steps

Learn [Channels](../channels/) - Communication mechanism between goroutines
