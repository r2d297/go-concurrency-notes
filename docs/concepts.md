# Go Concurrent Programming Core Concepts

## Table of Contents
- [Concurrency vs Parallelism](#concurrency-vs-parallelism)
- [Goroutine](#goroutine)
- [Channel](#channel)
- [CSP Model](#csp-model)
- [Go Memory Model](#go-memory-model)
- [Scheduler](#scheduler)

---

## Concurrency vs Parallelism

### Concurrency
**Definition:** The ability to deal with multiple tasks at once

**Key Points:**
- About program structure
- Can run on a single core
- Tasks can execute in alternating fashion

**Analogy:**
You handle multiple projects at once, switching between them

### Parallelism
**Definition:** Doing multiple tasks at once

**Key Points:**
- About program execution
- Requires multiple cores
- Tasks truly run simultaneously

**Analogy:**
Hiring multiple people, each responsible for one project

### Rob Pike's Famous Quote
> "Concurrency is about dealing with lots of things at once.
> Parallelism is about doing lots of things at once."

### Example
```go
// Concurrent but not parallel (single core)
// goroutine 1 and 2 execute alternately
GOMAXPROCS=1 go run main.go

// Concurrent and parallel (multi-core)
// goroutine 1 and 2 truly execute simultaneously
GOMAXPROCS=4 go run main.go
```

---

## Goroutine

### What is a Goroutine?

A Goroutine is a lightweight thread managed by the Go runtime

### Characteristics

| Feature | Goroutine | OS Thread |
|------|-----------|---------|
| Stack Size | 2KB (growable) | 1-2MB (fixed) |
| Creation Overhead | ~2μs | ~1ms |
| Scheduling | Go Scheduler | OS Scheduler |
| Quantity | Millions | Thousands |
| Context Switch | ~0.2μs | ~1-2μs |

### Creating Goroutines

```go
// Basic usage
go func() {
    fmt.Println("Hello from goroutine")
}()

// With parameters
go func(msg string) {
    fmt.Println(msg)
}("Hello")

// Calling a function
go processData(data)
```

### Goroutine Lifecycle

```
Create → Run → Block → Run → Complete
          ↓
      Preempted
```

### Stack Growth

```go
// Goroutine's stack grows automatically
func recursive(n int) {
    if n > 0 {
        recursive(n - 1)
    }
}

go recursive(100000) // Stack grows on demand
```

### Goroutine Leaks

**Leak Example:**
```go
// Wrong: goroutine blocks forever
func leak() {
    ch := make(chan int)
    go func() {
        val := <-ch // Blocks forever because there's no sender
        fmt.Println(val)
    }()
    // Function returns, but goroutine is still waiting
}
```

**Fix:**
```go
func fixed() {
    ch := make(chan int)
    done := make(chan struct{})

    go func() {
        defer close(done)
        select {
        case val := <-ch:
            fmt.Println(val)
        case <-time.After(time.Second):
            fmt.Println("timeout")
        }
    }()

    <-done
}
```

---

## Channel

### What is a Channel?

A Channel is a pipe for communication between goroutines

### Design Philosophy

> "Don't communicate by sharing memory; share memory by communicating."

### Channel Types

#### 1. Unbuffered Channel
```go
ch := make(chan int)

// Send blocks until receive
go func() {
    ch <- 42 // Blocks until there's a receiver
}()

value := <-ch // Blocks until there's a sender
```

**Characteristics:**
- Synchronous communication
- Send and receive must be paired
- Provides strong synchronization guarantees

#### 2. Buffered Channel
```go
ch := make(chan int, 3)

ch <- 1 // Does not block
ch <- 2 // Does not block
ch <- 3 // Does not block
ch <- 4 // Blocks! Buffer is full
```

**Characteristics:**
- Asynchronous communication (when buffer is not full)
- Decouples sender and receiver
- Can be used as a semaphore

#### 3. Unidirectional Channel
```go
// Send-only
func send(ch chan<- int) {
    ch <- 42
}

// Receive-only
func receive(ch <-chan int) {
    value := <-ch
}

// Bidirectional channel can be converted to unidirectional
ch := make(chan int)
go send(ch)
receive(ch)
```

### Channel Operations

#### Send
```go
ch <- value
```

#### Receive
```go
value := <-ch           // Receive and use value
value, ok := <-ch       // Check if channel is closed
<-ch                    // Receive but discard value (for synchronization)
```

#### Close
```go
close(ch)

// Check if closed
value, ok := <-ch
if !ok {
    // channel is closed
}

// Using range
for value := range ch {
    // Exits when channel is closed
}
```

### Channel Closing Rules

**Golden Rules:**
- Sender closes the channel
- Receiver should never close the channel
- Don't send to a closed channel (will panic)

```go
// Correct
func producer(ch chan<- int) {
    defer close(ch)
    for i := 0; i < 10; i++ {
        ch <- i
    }
}

func consumer(ch <-chan int) {
    for value := range ch {
        fmt.Println(value)
    }
}
```

### Channel Internal Implementation

Simplified structure:
```go
type hchan struct {
    qcount   uint           // Number of elements in channel
    dataqsiz uint           // Buffer size
    buf      unsafe.Pointer // Buffer pointer
    elemsize uint16         // Element size
    closed   uint32         // Whether closed
    sendx    uint           // Send index
    recvx    uint           // Receive index
    recvq    waitq          // Receive wait queue
    sendq    waitq          // Send wait queue
    lock     mutex          // Mutex lock
}
```

---

## CSP Model

### Communicating Sequential Processes

Go's concurrency model is based on Tony Hoare's CSP paper

### Core Ideas

**Process:** Independent execution unit (goroutine)
**Communication:** Message passing through channels
**Sequential:** Each process executes sequentially internally

### CSP vs Traditional Concurrency

#### Traditional Approach (Shared Memory)
```go
var counter int
var mu sync.Mutex

// goroutine 1
mu.Lock()
counter++
mu.Unlock()

// goroutine 2
mu.Lock()
counter++
mu.Unlock()
```

#### CSP Approach (Communication)
```go
ch := make(chan int)

// goroutine 1
go func() {
    count := 0
    for {
        count++
        ch <- count
    }
}()

// goroutine 2
value := <-ch
```

### Advantages of CSP

1. **Easier to reason about:** Clear data flow
2. **Avoids race conditions:** Data is owned by one goroutine
3. **Strong composability:** Easy to build complex systems
4. **Deadlock detection:** Easier to discover problems

---

## Go Memory Model

### Happens-Before Relationship

**Definition:** If event A happens-before event B, then the effects of A are visible to B

### Important Rules

#### 1. Program Order
Within a single goroutine, program order is the happens-before order

#### 2. Goroutine Creation
```go
var a int

func f() {
    print(a) // Guaranteed to see a = 1
}

func main() {
    a = 1
    go f()
}
```
`a = 1` happens-before `go f()`

#### 3. Goroutine Termination
**Note:** A goroutine's exit does not guarantee happens-before any event!

```go
var a string

func hello() {
    a = "hello"
}

func main() {
    go hello()
    print(a) // May not see "hello"!
}
```

#### 4. Channel Communication

**Send happens-before the corresponding receive completes**
```go
var c = make(chan int)
var a string

func f() {
    a = "hello, world"
    c <- 0 // Send
}

func main() {
    go f()
    <-c // Receive
    print(a) // Guaranteed to print "hello, world"
}
```

**Channel close happens-before receiving the zero value**
```go
var c = make(chan int, 10)
var a string

func f() {
    a = "hello, world"
    close(c)
}

func main() {
    go f()
    <-c
    print(a) // Guaranteed to print "hello, world"
}
```

#### 5. Lock
```go
var l sync.Mutex
var a string

func f() {
    a = "hello, world"
    l.Unlock()
}

func main() {
    l.Lock()
    go f()
    l.Lock()
    print(a) // Guaranteed to print "hello, world"
}
```
The nth `Unlock()` happens-before the (n+1)th `Lock()`

#### 6. sync.Once
```go
var a string
var once sync.Once

func setup() {
    a = "hello, world"
}

func doprint() {
    once.Do(setup)
    print(a)
}
```
The return of `once.Do(setup)` happens-before the return of any subsequent `once.Do()`

---

## Scheduler

### GPM Model

The Go scheduler uses three main concepts:

#### G (Goroutine)
- Represents a goroutine
- Contains stack, instruction pointer, state, etc.
- Lightweight (~2KB stack)

#### P (Processor)
- Represents execution context
- Number = GOMAXPROCS
- Maintains goroutine run queue
- Contains resources needed by the scheduler

#### M (Machine)
- Represents OS thread
- Executes goroutines
- Number varies dynamically

### Scheduling Flow

```
[G1, G2, G3] → P1 → M1
[G4, G5, G6] → P2 → M2
```

### Scheduling Points

1. **Voluntary yield:** `runtime.Gosched()`
2. **System calls:** Blocking system calls
3. **Channel operations:** Blocking send/receive
4. **Time slice:** Long-running (10ms)
5. **GC:** Garbage collection

### Work Stealing

```
P1: [G1, G2, G3]  ← Busy
P2: []            ← Idle

P2 steals G3 from P1
P1: [G1, G2]
P2: [G3]
```

### System Call Handling

**Blocking system calls:**
```
G → P → M1 (blocked in system call)
    ↓
    P detaches, finds new M2
    G continues waiting on M1
```

**Non-blocking operations:**
Handled asynchronously using the network poller (netpoller)

### GOMAXPROCS

```go
// Get
n := runtime.GOMAXPROCS(0)

// Set
runtime.GOMAXPROCS(4)

// Environment variable
GOMAXPROCS=4 go run main.go
```

**Recommended values:**
- CPU-intensive: number of cores
- I/O-intensive: number of cores * 2
- Mixed: adjust based on actual testing

### Scheduler Optimizations

1. **Local run queues:** Reduce lock contention
2. **Work stealing:** Load balancing
3. **Spinning threads:** Reduce latency
4. **Network poller:** Efficient I/O

---

## Summary

### Key Takeaways

1. **Goroutines are lightweight:** You can create thousands or millions
2. **Channels are type-safe:** Compile-time checking
3. **CSP model simplifies concurrency:** Share memory by communicating
4. **Memory model guarantees visibility:** happens-before relationships
5. **Scheduler is efficient and intelligent:** GPM model

### Best Practices

1. Prefer channels over shared memory
2. Understand happens-before relationships
3. Avoid goroutine leaks
4. Close channels correctly
5. Set GOMAXPROCS appropriately

### Further Learning Resources

- [The Go Memory Model](https://go.dev/ref/mem)
- [Effective Go - Concurrency](https://go.dev/doc/effective_go#concurrency)
- [Go Scheduler Design](https://docs.google.com/document/d/1TTj4T2JO42uD5ID9e89oa0sLKhJYD0Y_kqxDv3I3XMw)
- "Concurrency in Go" by Katherine Cox-Buday
