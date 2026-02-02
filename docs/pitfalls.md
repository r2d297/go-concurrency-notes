# Common Pitfalls in Go Concurrency

This document lists the most common mistakes and pitfalls in Go concurrent programming, and how to avoid them.

## Table of Contents
- [Goroutine Leaks](#goroutine-leaks)
- [Channel-Related Issues](#channel-related-issues)
- [Race Conditions](#race-conditions)
- [Deadlocks](#deadlocks)
- [Loop Variable Capture](#loop-variable-capture)
- [Mutex Usage Errors](#mutex-usage-errors)
- [WaitGroup Misuse](#waitgroup-misuse)
- [Context Usage Errors](#context-usage-errors)

---

## Goroutine Leaks

### Pitfall 1: Channel Blocks Forever

**Bad code:**
```go
func leak() {
    ch := make(chan int)
    go func() {
        val := <-ch // waits forever, goroutine leak
        fmt.Println(val)
    }()
    // function returns, but goroutine never ends
}
```

**Fix 1: Use timeout**
```go
func fixed1() {
    ch := make(chan int)
    go func() {
        select {
        case val := <-ch:
            fmt.Println(val)
        case <-time.After(5 * time.Second):
            fmt.Println("timeout")
            return
        }
    }()
}
```

**Fix 2: Use context**
```go
func fixed2(ctx context.Context) {
    ch := make(chan int)
    go func() {
        select {
        case val := <-ch:
            fmt.Println(val)
        case <-ctx.Done():
            fmt.Println("cancelled")
            return
        }
    }()
}
```

### Pitfall 2: Sending to a Channel with No Receiver

**Bad code:**
```go
func leak() {
    ch := make(chan int)
    go func() {
        ch <- 42 // blocks forever, no receiver
    }()
}
```

**Fix: Use buffered channel or ensure receiver**
```go
func fixed() {
    ch := make(chan int, 1) // buffered channel
    go func() {
        ch <- 42 // won't block
    }()
}
```

### Pitfall 3: Leaks in HTTP Handlers

**Bad code:**
```go
func handler(w http.ResponseWriter, r *http.Request) {
    go func() {
        // long-running operation
        time.Sleep(10 * time.Minute)
        // if client disconnects, this goroutine is still running
    }()
    w.Write([]byte("OK"))
}
```

**Fix: Use request context**
```go
func handler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    go func() {
        select {
        case <-time.After(10 * time.Minute):
            // work completed
        case <-ctx.Done():
            // request cancelled, cleanup resources
            return
        }
    }()
    w.Write([]byte("OK"))
}
```

---

## Channel-Related Issues

### Pitfall 4: Sending to a Closed Channel

**Bad code:**
```go
ch := make(chan int)
close(ch)
ch <- 42 // panic: send on closed channel
```

**Fix: Use sync.Once to ensure closing only once**
```go
type SafeChannel struct {
    ch    chan int
    once  sync.Once
}

func (sc *SafeChannel) Close() {
    sc.once.Do(func() {
        close(sc.ch)
    })
}
```

### Pitfall 5: Closing an Already Closed Channel

**Bad code:**
```go
ch := make(chan int)
close(ch)
close(ch) // panic: close of closed channel
```

**Fix: Use sync.Once as well**

### Pitfall 6: Receiver Closes Channel

**Bad code:**
```go
func bad() {
    ch := make(chan int)

    // sender
    go func() {
        for i := 0; i < 10; i++ {
            ch <- i
        }
    }()

    // receiver
    go func() {
        for i := 0; i < 5; i++ {
            <-ch
        }
        close(ch) // Wrong! sender is still sending
    }()
}
```

**Golden Rule:** Only the sender should close a channel

**Fix:**
```go
func good() {
    ch := make(chan int)

    // sender
    go func() {
        defer close(ch) // sender closes
        for i := 0; i < 10; i++ {
            ch <- i
        }
    }()

    // receiver
    for val := range ch {
        fmt.Println(val)
    }
}
```

### Pitfall 7: Nil Channel Operations

**Bad code:**
```go
var ch chan int // nil channel
<-ch            // blocks forever
ch <- 42        // blocks forever
close(ch)       // panic
```

**Useful trick:** Use nil channel to disable select case
```go
func example() {
    ch1 := make(chan int)
    ch2 := make(chan int)

    for {
        select {
        case v := <-ch1:
            fmt.Println(v)
            ch1 = nil // disable this case
        case v := <-ch2:
            fmt.Println(v)
        }
    }
}
```

---

## Race Conditions

### Pitfall 8: Unprotected Shared Variables

**Bad code:**
```go
var counter int

func increment() {
    for i := 0; i < 1000; i++ {
        counter++ // race condition!
    }
}

func main() {
    go increment()
    go increment()
    time.Sleep(time.Second)
    fmt.Println(counter) // result is non-deterministic
}
```

**Detection method:**
```bash
go run -race main.go
```

**Fix 1: Use Mutex**
```go
var (
    counter int
    mu      sync.Mutex
)

func increment() {
    for i := 0; i < 1000; i++ {
        mu.Lock()
        counter++
        mu.Unlock()
    }
}
```

**Fix 2: Use atomic**
```go
var counter atomic.Int64

func increment() {
    for i := 0; i < 1000; i++ {
        counter.Add(1)
    }
}
```

**Fix 3: Use channel**
```go
func counter(ch chan int) {
    count := 0
    for range ch {
        count++
    }
    fmt.Println(count)
}

func main() {
    ch := make(chan int)
    go counter(ch)

    for i := 0; i < 1000; i++ {
        ch <- 1
    }
    close(ch)
    time.Sleep(time.Second)
}
```

### Pitfall 9: Concurrent Map Read/Write

**Bad code:**
```go
m := make(map[string]int)

go func() {
    for i := 0; i < 100; i++ {
        m["key"] = i // write
    }
}()

go func() {
    for i := 0; i < 100; i++ {
        _ = m["key"] // read, concurrent map read and map write
    }
}()
```

**Fix 1: Use sync.Map**
```go
var m sync.Map

go func() {
    for i := 0; i < 100; i++ {
        m.Store("key", i)
    }
}()

go func() {
    for i := 0; i < 100; i++ {
        m.Load("key")
    }
}()
```

**Fix 2: Use Mutex**
```go
var (
    m  = make(map[string]int)
    mu sync.RWMutex
)

go func() {
    for i := 0; i < 100; i++ {
        mu.Lock()
        m["key"] = i
        mu.Unlock()
    }
}()

go func() {
    for i := 0; i < 100; i++ {
        mu.RLock()
        _ = m["key"]
        mu.RUnlock()
    }
}()
```

---

## Deadlocks

### Pitfall 10: Channel Deadlock

**Bad code:**
```go
func main() {
    ch := make(chan int)
    ch <- 42 // deadlock! no receiver
    fmt.Println(<-ch)
}
```

**Error message:**
```
fatal error: all goroutines are asleep - deadlock!
```

**Fix: Use goroutine**
```go
func main() {
    ch := make(chan int)
    go func() {
        ch <- 42
    }()
    fmt.Println(<-ch)
}
```

### Pitfall 11: Mutex Deadlock

**Bad code:**
```go
var mu sync.Mutex

func f1() {
    mu.Lock()
    f2() // tries to acquire lock again
    mu.Unlock()
}

func f2() {
    mu.Lock() // deadlock!
    defer mu.Unlock()
}
```

**Fix: Avoid nested locks or use recursive locks (not recommended in Go)**

### Pitfall 12: Circular Wait Deadlock

**Bad code:**
```go
var mu1, mu2 sync.Mutex

// Goroutine 1
go func() {
    mu1.Lock()
    time.Sleep(time.Millisecond)
    mu2.Lock()
    // ...
    mu2.Unlock()
    mu1.Unlock()
}()

// Goroutine 2
go func() {
    mu2.Lock()
    time.Sleep(time.Millisecond)
    mu1.Lock() // deadlock!
    // ...
    mu1.Unlock()
    mu2.Unlock()
}()
```

**Fix: Uniform lock acquisition order**
```go
// always acquire mu1 first, then mu2
```

---

## Loop Variable Capture

### Pitfall 13: Starting Goroutines in Loops

**Bad code:**
```go
for i := 0; i < 5; i++ {
    go func() {
        fmt.Println(i) // may all print 5
    }()
}
time.Sleep(time.Second)
```

**Reason:** All goroutines share the same variable `i`

**Fix 1: Pass as parameter**
```go
for i := 0; i < 5; i++ {
    go func(i int) {
        fmt.Println(i)
    }(i)
}
```

**Fix 2: Create local variable**
```go
for i := 0; i < 5; i++ {
    i := i // create new variable
    go func() {
        fmt.Println(i)
    }()
}
```

**Go 1.22+ fix:** Loop variable scoping changed
```go
// Go 1.22+ this is safe
for i := 0; i < 5; i++ {
    go func() {
        fmt.Println(i) // i is a new variable each iteration
    }()
}
```

### Pitfall 14: Closures in Loops

**Bad code:**
```go
funcs := []func(){}
for i := 0; i < 3; i++ {
    funcs = append(funcs, func() {
        fmt.Println(i)
    })
}
for _, f := range funcs {
    f() // all print 3
}
```

**Fix: Same as above**

---

## Mutex Usage Errors

### Pitfall 15: Copying Mutex

**Bad code:**
```go
type Counter struct {
    mu    sync.Mutex
    count int
}

func (c Counter) Inc() { // value receiver, copied Mutex!
    c.mu.Lock()
    c.count++
    c.mu.Unlock()
}
```

**Fix: Use pointer receiver**
```go
func (c *Counter) Inc() {
    c.mu.Lock()
    c.count++
    c.mu.Unlock()
}
```

**Detection tool:**
```bash
go vet ./...
```

### Pitfall 16: Forgetting to Unlock

**Bad code:**
```go
func process() {
    mu.Lock()
    if err := doSomething(); err != nil {
        return // forgot to unlock!
    }
    mu.Unlock()
}
```

**Fix: Use defer**
```go
func process() {
    mu.Lock()
    defer mu.Unlock()

    if err := doSomething(); err != nil {
        return // OK, defer will unlock
    }
}
```

### Pitfall 17: Long Operations Inside Lock

**Bad code:**
```go
mu.Lock()
// execute HTTP request (potentially slow)
resp, _ := http.Get("https://example.com")
data := processResponse(resp)
mu.Unlock()
```

**Fix: Minimize critical section**
```go
// execute expensive operation outside lock
resp, _ := http.Get("https://example.com")
data := processResponse(resp)

// lock only when updating shared state
mu.Lock()
sharedData = data
mu.Unlock()
```

---

## WaitGroup Misuse

### Pitfall 18: Copying WaitGroup

**Bad code:**
```go
func worker(wg sync.WaitGroup) { // value passing, copied WaitGroup
    defer wg.Done()
    // ...
}

func main() {
    var wg sync.WaitGroup
    wg.Add(1)
    go worker(wg) // wrong!
    wg.Wait()
}
```

**Fix: Use pointer**
```go
func worker(wg *sync.WaitGroup) {
    defer wg.Done()
    // ...
}

func main() {
    var wg sync.WaitGroup
    wg.Add(1)
    go worker(&wg)
    wg.Wait()
}
```

### Pitfall 19: Add and Done Mismatch

**Bad code:**
```go
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    wg.Add(1)
    go func() {
        // forgot Done()
    }()
}
wg.Wait() // waits forever
```

**Fix: Ensure each Add has a corresponding Done**
```go
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done() // use defer to ensure it's called
        // ...
    }()
}
wg.Wait()
```

### Pitfall 20: Add Inside Goroutine

**Bad code:**
```go
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    go func() {
        wg.Add(1) // race condition!
        defer wg.Done()
        // ...
    }()
}
wg.Wait() // may return before Add is called
```

**Fix: Add before starting goroutine**
```go
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    wg.Add(1) // outside goroutine
    go func() {
        defer wg.Done()
        // ...
    }()
}
wg.Wait()
```

---

## Context Usage Errors

### Pitfall 21: Storing Context in Struct

**Bad code:**
```go
type Server struct {
    ctx context.Context // not recommended
}
```

**Recommended practice: Pass as function parameter**
```go
func (s *Server) Handle(ctx context.Context, req Request) {
    // ...
}
```

### Pitfall 22: Passing nil Context

**Bad code:**
```go
doSomething(nil) // may cause panic
```

**Fix: Use context.Background() or context.TODO()**
```go
doSomething(context.Background())
```

### Pitfall 23: Not Checking Context Cancellation

**Bad code:**
```go
func longRunning(ctx context.Context) {
    for {
        // heavy work
        processData()
        // never checks ctx.Done()
    }
}
```

**Fix: Check periodically**
```go
func longRunning(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        default:
            processData()
        }
    }
}
```

---

## Detection Tools

### 1. Race Detector
```bash
go test -race
go run -race main.go
go build -race
```

### 2. Vet (Static Analysis)
```bash
go vet ./...
```

Detects:
- Copying locks
- Incorrect WaitGroup usage
- Other common errors

### 3. Staticcheck
```bash
go install honnef.co/go/tools/cmd/staticcheck@latest
staticcheck ./...
```

### 4. Golangci-lint (Comprehensive Tool)
```bash
golangci-lint run
```

---

## Summary

### Golden Rules to Avoid Pitfalls

1. **Use race detector** - Always enable in tests
2. **Use defer** - Ensure locks are released
3. **Pass pointers** - Mutex, WaitGroup, Context
4. **Sender closes** - Only sender closes channel
5. **Check cancellation** - Check context.Done() in long operations
6. **Copy loop variables** - When using loop variables in goroutines
7. **Use static analysis tools** - go vet, staticcheck
8. **Add before launch** - WaitGroup.Add() outside goroutine
9. **Minimize critical section** - Hold locks only when necessary
10. **Avoid nested locks** - Uniform lock acquisition order

### Learning Recommendations

1. Read example code for each pitfall
2. Run locally and observe errors
3. Use tools to detect issues
4. Practice fix methods
5. Apply these rules in your own code

### Further Reading

- [Common Mistakes in Go](https://github.com/golang/go/wiki/CommonMistakes)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Effective Go](https://go.dev/doc/effective_go)
