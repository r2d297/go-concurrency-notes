# Spinlock

## Overview

A spinlock is a low-level synchronization primitive where threads continuously "spin" (loop and check) waiting for the lock to be released when it's held, rather than suspending the thread like a Mutex does.

## Core Concepts

### What is a Spinlock?

Spinlocks use a busy-waiting strategy:
- When a thread cannot acquire the lock, it continuously checks in a loop whether the lock is available
- Does not yield its CPU time slice, continuously consuming CPU resources
- Suitable for scenarios where lock holding time is very short

### Spinlock vs Mutex

| Feature | Spinlock | Mutex |
|---------|----------|-------|
| Waiting Strategy | Busy-waiting (spinning) | Blocking (sleeping) |
| CPU Usage | Continuously occupies CPU | Releases CPU |
| Context Switching | None | Yes |
| Use Case | Very short critical sections | Longer critical sections |
| Under Contention | Severe CPU waste | Context switch overhead |

## Implementation Types

### 1. TAS (Test-and-Set) Spinlock
The simplest spinlock implementation using atomic CAS operations:
```go
for !atomic.CompareAndSwapUint32(&lock, 0, 1) {
    // Keep trying
}
```

**Characteristics:**
- Simple and straightforward
- Generates massive cache coherence traffic under high contention
- Poor performance

### 2. TTAS (Test-and-Test-and-Set) Spinlock
Optimized version that tests before attempting to set:
```go
for {
    if atomic.LoadUint32(&lock) == 0 {
        if atomic.CompareAndSwapUint32(&lock, 0, 1) {
            break
        }
    }
}
```

**Characteristics:**
- Reduces cache coherence traffic
- Only attempts CAS when the lock appears available
- Better performance than TAS

### 3. Backoff Spinlock
Spinlock with backoff strategy:
```go
backoff := minBackoff
for {
    if atomic.CompareAndSwapUint32(&lock, 0, 1) {
        break
    }
    time.Sleep(backoff)
    backoff = min(backoff*2, maxBackoff)
}
```

**Characteristics:**
- Exponential backoff reduces contention
- Better performance in high-contention scenarios
- Balances responsiveness and CPU usage

### 4. Ticket Lock
Fair spinlock implementation:
```go
ticket := atomic.AddUint32(&nextTicket, 1) - 1
for atomic.LoadUint32(&serving) != ticket {
    // Wait for your turn
}
```

**Characteristics:**
- FIFO order, prevents starvation
- Fairer lock allocation
- Suitable for scenarios requiring fairness guarantees

### 5. MCS Lock
Scalable queue lock:
```go
// Each waiter has its own local spin variable
type qnode struct {
    next   *qnode
    locked bool
}
```

**Characteristics:**
- Each thread spins on a local variable
- Minimizes cache coherence traffic
- Highly scalable
- FIFO order guarantee

## Performance Considerations

### When to Use Spinlocks?

**Suitable for:**
- Critical sections with extremely short execution time (microseconds)
- Multi-core systems
- Low-contention scenarios
- Real-time systems to avoid context switching

**Not suitable for:**
- Critical sections with longer execution time
- Single-core or few-core systems
- High-contention scenarios
- General application development

### Considerations in Go

1. **Go Scheduler Impact**
   - Goroutines may be preempted by the scheduler
   - Spinning goroutines may prevent other goroutines from running
   - Need to consider using `runtime.Gosched()`

2. **GOMAXPROCS Setting**
   - Spinlocks on a single core may cause deadlock
   - Need to ensure enough Ps to run other goroutines

3. **Memory Model**
   - Must use `sync/atomic` package to ensure correctness
   - Understand happens-before relationships

4. **Performance Tradeoffs**
   - Go's `sync.Mutex` is already highly optimized
   - In most cases, Mutex is the better choice
   - Spinlocks are mainly for educational purposes and special scenarios

## Common Pitfalls

1. **Single-Core Deadlock**
   ```go
   // If GOMAXPROCS=1, this may deadlock
   spin.Lock()
   // The goroutine holding the lock gets preempted and cannot release it
   ```

2. **Reentrancy Issues**
   ```go
   spin.Lock()
   spin.Lock() // Deadlock! Spinlocks are not reentrant
   ```

3. **Priority Inversion**
   - Low-priority goroutine holds the lock
   - High-priority goroutine spins waiting
   - Low-priority goroutine cannot get CPU time

4. **Excessive Spinning**
   ```go
   // Wastes massive CPU in high-contention scenarios
   for !atomic.CompareAndSwapUint32(&lock, 0, 1) {
       // 100% CPU usage!
   }
   ```

## Learning Objectives

Through this chapter, you should be able to:

1. Understand how spinlocks work and when to use them
2. Implement multiple spinlock variants
3. Use the `sync/atomic` package to build lock-free data structures
4. Perform performance benchmarking and analysis
5. Understand the impact of CPU cache coherence on performance
6. Master when to use spinlocks versus Mutex
7. Understand the Go runtime's impact on spinlocks

## File Descriptions

- `spinlock.go` - Various spinlock implementations
- `example.go` - Usage examples
- `benchmark_test.go` - Performance benchmarks
- `comparison_test.go` - Comparison tests with sync.Mutex
- `notes.md` - Detailed learning notes and performance analysis

## References

- [The Go Memory Model](https://go.dev/ref/mem)
- [sync/atomic Package](https://pkg.go.dev/sync/atomic)
- "The Art of Multiprocessor Programming" - Maurice Herlihy
- [CPU Cache Effects](https://mechanical-sympathy.blogspot.com/)
