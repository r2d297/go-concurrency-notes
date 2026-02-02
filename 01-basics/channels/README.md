# Channels - Communication Pipes Between Goroutines

## Overview

Channels are type-safe pipes provided by Go for communication between goroutines. They are one of the core features of Go's concurrent programming.

## Design Philosophy

> **"Don't communicate by sharing memory; share memory by communicating."**
>
> Don't communicate by sharing memory; share memory by communicating.

## Channel Basics

### Creating Channels

```go
// Unbuffered channel
ch := make(chan int)

// Buffered channel
ch := make(chan int, 10)

// Read-only channel
var readOnly <-chan int = ch

// Write-only channel
var writeOnly chan<- int = ch
```

### Basic Operations

```go
// Send
ch <- 42

// Receive
value := <-ch

// Receive and check if closed
value, ok := <-ch
if !ok {
    // Channel is closed
}

// Close channel
close(ch)
```

## Channel Types

### 1. Unbuffered Channel

```go
ch := make(chan int)
```

**Characteristics:**
- Send operation blocks until there is a receiver
- Receive operation blocks until there is a sender
- Provides strong synchronization guarantee
- Send and receive must happen simultaneously

**Example:**
```go
ch := make(chan int)

go func() {
    ch <- 42 // Blocks until someone receives
}()

value := <-ch // Blocks until someone sends
fmt.Println(value) // Output: 42
```

**Use Cases:**
- When synchronization is needed
- Signal notification
- Ensuring sender knows receiver is ready

### 2. Buffered Channel

```go
ch := make(chan int, 3)
```

**Characteristics:**
- Send does not block when buffer is not full
- Receive does not block when buffer is not empty
- Send blocks when buffer is full
- Receive blocks when buffer is empty

**Example:**
```go
ch := make(chan int, 3)

ch <- 1 // Does not block
ch <- 2 // Does not block
ch <- 3 // Does not block
// ch <- 4 // Will block! Buffer is full

fmt.Println(<-ch) // 1
fmt.Println(<-ch) // 2
fmt.Println(<-ch) // 3
```

**Use Cases:**
- Decoupling senders and receivers
- Using as a semaphore
- Limiting concurrency
- Batch processing

### 3. Unidirectional Channel

```go
// Send-only
func send(ch chan<- int) {
    ch <- 42
}

// Receive-only
func receive(ch <-chan int) {
    value := <-ch
}

// Bidirectional channel can be implicitly converted
ch := make(chan int)
send(ch)
receive(ch)
```

**Advantages:**
- Type safety
- Clear intent
- Compile-time checking

## Channel Operations in Detail

### Send Operation

```go
ch <- value
```

**Behavior:**
- Unbuffered: blocks until there is a receiver
- Buffered and not full: returns immediately
- Buffered and full: blocks until space is available
- Closed channel: panic

### Receive Operation

```go
// Method 1: Receive value only
value := <-ch

// Method 2: Receive value and check status
value, ok := <-ch
if !ok {
    // Channel is closed and empty
}

// Method 3: Discard value (for synchronization only)
<-ch
```

**Behavior:**
- Unbuffered: blocks until there is a sender
- Buffered and not empty: returns immediately
- Buffered and empty: blocks until data is available
- Closed and empty: returns zero value, ok is false

### Close Operation

```go
close(ch)
```

**Rules:**
- ✅ Sender closes the channel
- ❌ Receiver should not close the channel
- ❌ Do not close multiple times
- ❌ Do not send to a closed channel

**Checking if closed:**
```go
value, ok := <-ch
if !ok {
    fmt.Println("Channel is closed")
}
```

### Range Loop

```go
ch := make(chan int)

go func() {
    for i := 0; i < 10; i++ {
        ch <- i
    }
    close(ch) // Must close, otherwise range will deadlock
}()

for value := range ch {
    fmt.Println(value) // Output 0-9
}
// After channel closes, range exits
```

## Common Patterns

### Pattern 1: Done Channel (Signal Notification)

```go
func worker(done <-chan struct{}) {
    for {
        select {
        case <-done:
            return
        default:
            // Do some work
        }
    }
}

done := make(chan struct{})
go worker(done)
// When done
close(done) // Notify all waiters
```

### Pattern 2: Pipeline

```go
// Generate numbers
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

// Square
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

### Pattern 3: Fan-out (Task Distribution)

```go
func fanOut(in <-chan int, workers int) []<-chan int {
    channels := make([]<-chan int, workers)
    for i := 0; i < workers; i++ {
        channels[i] = process(in)
    }
    return channels
}
```

### Pattern 4: Fan-in (Merge Results)

```go
func fanIn(channels ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup

    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for n := range c {
                out <- n
            }
        }(ch)
    }

    go func() {
        wg.Wait()
        close(out)
    }()

    return out
}
```

### Pattern 5: Timeout

```go
select {
case result := <-ch:
    // Successfully received
case <-time.After(time.Second):
    // Timeout
}
```

### Pattern 6: Semaphore

```go
// Limit concurrency to 3
sem := make(chan struct{}, 3)

for _, task := range tasks {
    sem <- struct{}{} // Acquire token
    go func(t Task) {
        defer func() { <-sem }() // Release token
        process(t)
    }(task)
}

// Wait for all to complete
for i := 0; i < cap(sem); i++ {
    sem <- struct{}{}
}
```

## Channel Capacity and Length

```go
ch := make(chan int, 10)

ch <- 1
ch <- 2
ch <- 3

fmt.Println(len(ch)) // 3 (current number of elements)
fmt.Println(cap(ch)) // 10 (capacity)
```

## Nil Channel

```go
var ch chan int // nil channel

<-ch    // Blocks forever
ch <- 1 // Blocks forever
close(ch) // panic
```

**Use Case:** Disable a case in select

```go
var ch1, ch2 chan int = make(chan int), make(chan int)

for {
    select {
    case v := <-ch1:
        fmt.Println(v)
        ch1 = nil // Disable this case
    case v := <-ch2:
        fmt.Println(v)
    }
}
```

## Common Pitfalls

### Pitfall 1: Sending to a Closed Channel

```go
ch := make(chan int)
close(ch)
ch <- 1 // panic: send on closed channel
```

### Pitfall 2: Closing a Channel Multiple Times

```go
ch := make(chan int)
close(ch)
close(ch) // panic: close of closed channel
```

### Pitfall 3: Closing a Nil Channel

```go
var ch chan int
close(ch) // panic: close of nil channel
```

### Pitfall 4: Forgetting to Close Causes Deadlock

```go
ch := make(chan int)

go func() {
    for i := 0; i < 10; i++ {
        ch <- i
    }
    // Forgot close(ch)
}()

for v := range ch {
    fmt.Println(v)
} // Deadlock! range waits forever
```

### Pitfall 5: Receiver Closing Channel

```go
// Wrong: Receiver should not close channel
ch := make(chan int)

go func() {
    for i := 0; i < 10; i++ {
        ch <- i // May send after close
    }
}()

for i := 0; i < 5; i++ {
    <-ch
}
close(ch) // Wrong! Sender is still sending
```

## Performance Considerations

### Channel vs Mutex

| Operation | Overhead |
|------|------|
| Unbuffered channel | ~50-100 ns |
| Buffered channel | ~30-50 ns |
| Mutex | ~20-30 ns |

**When to Use?**
- **Channel**: Passing data, task distribution, result aggregation
- **Mutex**: Protecting shared state, short critical sections

### Buffer Size Selection

```go
// Choose based on use case:
make(chan T)      // Synchronous communication
make(chan T, 1)   // Decouple single send/receive
make(chan T, N)   // N = expected concurrency level
make(chan T, len(items)) // Buffer all elements
```

## Debugging Tips

### 1. Detecting Channel Leaks

```go
// Unclosed channel causes goroutine leak
func leak() {
    ch := make(chan int)
    go func() {
        <-ch // Waits forever
    }()
} // Goroutine never ends
```

### 2. Using Select to Avoid Deadlock

```go
select {
case ch <- value:
    // Send successful
case <-time.After(time.Second):
    // Timeout, avoid blocking forever
}
```

### 3. Using Buffered Channel as Buffer

```go
// Avoid brief blocking
ch := make(chan int, 10)
```

## Best Practices

1. **Creator Closes**: The creator of the channel is responsible for closing it
2. **Sender Closes**: Only the sender should close the channel
3. **Check Closed Status**: Use `value, ok := <-ch` to check
4. **Use defer close**: Ensure the channel gets closed
5. **Explicit Direction**: Use unidirectional channels to clarify intent
6. **Avoid Premature Optimization**: Start with unbuffered, add buffer when needed

## Learning Objectives

After completing this chapter, you should be able to:

- [x] Create and use different types of channels
- [x] Understand the difference between unbuffered and buffered channels
- [x] Properly close channels
- [x] Use range to iterate over channels
- [x] Implement common channel patterns
- [x] Avoid common channel pitfalls
- [x] Choose appropriate buffer sizes

## Exercises

1. Implement a pipeline: read file → process lines → write results
2. Implement a simple message queue using channels
3. Implement fan-out/fan-in pattern to process many tasks
4. Write a program that deadlocks, then fix it
5. Implement a semaphore using channels

## Next Steps

Learn [Select](../select/) - Multiplexing channel operations
