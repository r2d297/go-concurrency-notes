# Go Concurrency Best Practices

This document summarizes best practices and design principles for Go concurrency programming.

## Table of Contents
- [Design Principles](#design-principles)
- [Goroutine Management](#goroutine-management)
- [Channel Usage](#channel-usage)
- [Synchronization Primitive Selection](#synchronization-primitive-selection)
- [Error Handling](#error-handling)
- [Context Usage](#context-usage)
- [Performance Optimization](#performance-optimization)
- [Testing Concurrent Code](#testing-concurrent-code)

---

## Design Principles

### 1. Share Memory By Communicating

**Bad Practice:**
```go
var counter int
var mu sync.Mutex

func increment() {
    mu.Lock()
    counter++
    mu.Unlock()
}
```

**Better Practice:**
```go
func counter(increment <-chan struct{}, result chan<- int) {
    count := 0
    for range increment {
        count++
        result <- count
    }
}
```

**When to Use Which?**
- Simple protection: Mutex
- Transfer ownership: Channel
- Coordinate goroutines: Channel

### 2. Clarify Ownership in Concurrency

**Principles:**
- Whoever creates, is responsible for cleanup
- Whoever writes, closes
- Clarify the owner of data

**Example:**
```go
func processor() <-chan Result {
    results := make(chan Result)
    go func() {
        defer close(results) // Creator is responsible for closing
        for {
            result := process()
            results <- result
        }
    }()
    return results
}
```

### 3. Keep Concurrency Boundaries Clear

**Good Design:**
```go
// Concurrency logic is handled internally
type Worker struct {
    jobs   chan Job
    done   chan struct{}
    wg     sync.WaitGroup
}

func (w *Worker) Start() { /* Start goroutine */ }
func (w *Worker) Stop()  { /* Graceful shutdown */ }
func (w *Worker) Submit(job Job) error { /* Submit task */ }

// Users don't need to worry about concurrency details
worker := NewWorker()
worker.Start()
defer worker.Stop()
worker.Submit(job)
```

---

## Goroutine Management

### 1. Never Start a Goroutine You Can't Stop

**Bad Example:**
```go
func StartWorker() {
    go func() {
        for {
            // Unstoppable loop
            work()
        }
    }()
}
```

**Good Example:**
```go
func StartWorker(ctx context.Context) {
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
}
```

### 2. Use WaitGroup to Wait for Completion

**Pattern:**
```go
func processBatch(items []Item) {
    var wg sync.WaitGroup

    for _, item := range items {
        wg.Add(1)
        go func(item Item) {
            defer wg.Done()
            process(item)
        }(item)
    }

    wg.Wait()
}
```

### 3. Limit the Number of Goroutines

**Using Worker Pool:**
```go
func processWithPool(items []Item, workers int) {
    jobs := make(chan Item, len(items))
    var wg sync.WaitGroup

    // Start fixed number of workers
    for i := 0; i < workers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for item := range jobs {
                process(item)
            }
        }()
    }

    // Send tasks
    for _, item := range items {
        jobs <- item
    }
    close(jobs)

    wg.Wait()
}
```

**Using Semaphore:**
```go
import "golang.org/x/sync/semaphore"

func processWithSemaphore(ctx context.Context, items []Item, maxConcurrent int) {
    sem := semaphore.NewWeighted(int64(maxConcurrent))
    var wg sync.WaitGroup

    for _, item := range items {
        if err := sem.Acquire(ctx, 1); err != nil {
            break
        }

        wg.Add(1)
        go func(item Item) {
            defer wg.Done()
            defer sem.Release(1)
            process(item)
        }(item)
    }

    wg.Wait()
}
```

### 4. Graceful Shutdown

**Complete Example:**
```go
type Service struct {
    jobs    chan Job
    done    chan struct{}
    wg      sync.WaitGroup
    stopped atomic.Bool
}

func (s *Service) Start() {
    s.jobs = make(chan Job, 100)
    s.done = make(chan struct{})

    for i := 0; i < 5; i++ {
        s.wg.Add(1)
        go s.worker()
    }
}

func (s *Service) worker() {
    defer s.wg.Done()
    for {
        select {
        case job := <-s.jobs:
            s.processJob(job)
        case <-s.done:
            return
        }
    }
}

func (s *Service) Stop() {
    if !s.stopped.CompareAndSwap(false, true) {
        return // Already stopped
    }

    close(s.done)  // Notify all workers
    s.wg.Wait()    // Wait for all workers to complete
    close(s.jobs)  // Close task queue
}

func (s *Service) Submit(job Job) error {
    if s.stopped.Load() {
        return errors.New("service stopped")
    }

    select {
    case s.jobs <- job:
        return nil
    case <-time.After(time.Second):
        return errors.New("timeout")
    }
}
```

---

## Channel Usage

### 1. Channel Directionality

**Best Practice: Use Unidirectional Channels**
```go
// Producer can only send
func producer(out chan<- int) {
    defer close(out)
    for i := 0; i < 10; i++ {
        out <- i
    }
}

// Consumer can only receive
func consumer(in <-chan int) {
    for val := range in {
        fmt.Println(val)
    }
}

func main() {
    ch := make(chan int)
    go producer(ch)
    consumer(ch)
}
```

### 2. Channel Capacity Selection

**Unbuffered Channel - For Synchronization**
```go
done := make(chan struct{})
go func() {
    work()
    done <- struct{}{} // Signal: work completed
}()
<-done // Wait for work to complete
```

**Buffered Channel - For Decoupling**
```go
// Buffer size = expected concurrency level
jobs := make(chan Job, numWorkers)

// Or: buffer all tasks
jobs := make(chan Job, len(allJobs))
for _, job := range allJobs {
    jobs <- job // Won't block
}
close(jobs)
```

### 3. Use select to Handle Multiple Channels

**Timeout Pattern:**
```go
select {
case result := <-ch:
    return result, nil
case <-time.After(5 * time.Second):
    return nil, errors.New("timeout")
}
```

**Cancellation Pattern:**
```go
select {
case result := <-ch:
    return result, nil
case <-ctx.Done():
    return nil, ctx.Err()
}
```

**Non-blocking Operation:**
```go
select {
case ch <- value:
    // Send successful
default:
    // Channel is full, do something else
}
```

### 4. Channel Closing Patterns

**Single Sender:**
```go
func producer(out chan<- int) {
    defer close(out) // Sender closes
    for i := 0; i < 10; i++ {
        out <- i
    }
}
```

**Multiple Senders:**
```go
func multiProducer(out chan<- int, done <-chan struct{}) {
    var wg sync.WaitGroup

    for i := 0; i < 5; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            for j := 0; j < 10; j++ {
                select {
                case out <- j:
                case <-done:
                    return
                }
            }
        }(i)
    }

    wg.Wait()
    close(out) // Close after all senders complete
}
```

---

## Synchronization Primitive Selection

### When to Use Channels?

**Applicable Scenarios:**
1. Transfer ownership of data
2. Distribute units of work
3. Pass asynchronous results

**Example:**
```go
// Pipeline pattern
func pipeline() <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for i := 0; i < 10; i++ {
            out <- i
        }
    }()
    return out
}
```

### When to Use Mutex?

**Applicable Scenarios:**
1. Protect internal state
2. Critical sections are short
3. Cache data

**Example:**
```go
type Cache struct {
    mu    sync.RWMutex
    items map[string]Item
}

func (c *Cache) Get(key string) (Item, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    item, ok := c.items[key]
    return item, ok
}

func (c *Cache) Set(key string, item Item) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.items[key] = item
}
```

### When to Use RWMutex?

**Applicable Scenarios:**
- Read operations far outnumber write operations
- Read operations take longer time

**Example:**
```go
type Config struct {
    mu   sync.RWMutex
    data map[string]string
}

// High-frequency reads
func (c *Config) Get(key string) string {
    c.mu.RLock()
    defer c.mu.RUnlock()
    return c.data[key]
}

// Low-frequency writes
func (c *Config) Update(data map[string]string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.data = data
}
```

### When to Use sync.Once?

**Applicable Scenarios:**
- Singleton initialization
- Lazy initialization

**Example:**
```go
type Database struct {
    conn *sql.DB
    once sync.Once
}

func (db *Database) getConn() *sql.DB {
    db.once.Do(func() {
        db.conn = initDB()
    })
    return db.conn
}
```

### When to Use atomic?

**Applicable Scenarios:**
- Simple counters
- Flags
- Pointer swapping

**Example:**
```go
type Metrics struct {
    requests atomic.Uint64
    errors   atomic.Uint64
}

func (m *Metrics) RecordRequest() {
    m.requests.Add(1)
}

func (m *Metrics) RecordError() {
    m.errors.Add(1)
}
```

---

## Error Handling

### 1. Using errgroup

**Basic Usage:**
```go
import "golang.org/x/sync/errgroup"

func processAll(items []Item) error {
    g := new(errgroup.Group)

    for _, item := range items {
        item := item // Copy loop variable
        g.Go(func() error {
            return process(item)
        })
    }

    return g.Wait() // Return first error
}
```

**With context:**
```go
func processAll(ctx context.Context, items []Item) error {
    g, ctx := errgroup.WithContext(ctx)

    for _, item := range items {
        item := item
        g.Go(func() error {
            return process(ctx, item)
        })
    }

    return g.Wait()
}
```

### 2. Passing Errors Through Channels

**Pattern:**
```go
type Result struct {
    Value interface{}
    Error error
}

func worker(jobs <-chan Job) <-chan Result {
    results := make(chan Result)
    go func() {
        defer close(results)
        for job := range jobs {
            value, err := process(job)
            results <- Result{Value: value, Error: err}
        }
    }()
    return results
}
```

### 3. Collecting All Errors

**Using multierror:**
```go
import "github.com/hashicorp/go-multierror"

func processAll(items []Item) error {
    var (
        mu   sync.Mutex
        errs error
    )

    var wg sync.WaitGroup
    for _, item := range items {
        wg.Add(1)
        go func(item Item) {
            defer wg.Done()
            if err := process(item); err != nil {
                mu.Lock()
                errs = multierror.Append(errs, err)
                mu.Unlock()
            }
        }(item)
    }

    wg.Wait()
    return errs
}
```

---

## Context Usage

### 1. Context as First Parameter

**Function Signature:**
```go
func DoSomething(ctx context.Context, arg1 Type1, arg2 Type2) error {
    // ...
}
```

### 2. Propagating Cancellation Signals

**Example:**
```go
func handleRequest(ctx context.Context) error {
    // Create child context
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    // Pass to downstream
    return fetchData(ctx)
}

func fetchData(ctx context.Context) error {
    select {
    case <-time.After(10 * time.Second):
        return nil
    case <-ctx.Done():
        return ctx.Err() // Timeout or cancellation
    }
}
```

### 3. Using Context Values

**Good Usage: Request-scoped Data**
```go
type contextKey string

const requestIDKey contextKey = "requestID"

func WithRequestID(ctx context.Context, id string) context.Context {
    return context.WithValue(ctx, requestIDKey, id)
}

func GetRequestID(ctx context.Context) string {
    id, _ := ctx.Value(requestIDKey).(string)
    return id
}
```

**Bad Usage: Passing Optional Parameters**
```go
// Don't do this
func Process(ctx context.Context) {
    // Function parameters should be explicit
    timeout := ctx.Value("timeout").(time.Duration)
}

// Do this instead
func Process(ctx context.Context, timeout time.Duration) {
    // ...
}
```

---

## Performance Optimization

### 1. Using sync.Pool to Reuse Objects

**Example:**
```go
var bufferPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

func processData(data []byte) {
    buf := bufferPool.Get().(*bytes.Buffer)
    defer bufferPool.Put(buf)

    buf.Reset()
    buf.Write(data)
    // Use buf...
}
```

### 2. Reducing Lock Contention

**Sharded Locks:**
```go
type ShardedMap struct {
    shards []*Shard
}

type Shard struct {
    mu    sync.RWMutex
    items map[string]Item
}

func (m *ShardedMap) getShard(key string) *Shard {
    hash := fnv.New32()
    hash.Write([]byte(key))
    return m.shards[hash.Sum32()%uint32(len(m.shards))]
}

func (m *ShardedMap) Get(key string) (Item, bool) {
    shard := m.getShard(key)
    shard.mu.RLock()
    defer shard.mu.RUnlock()
    item, ok := shard.items[key]
    return item, ok
}
```

### 3. Batch Operations

**Batch Processing:**
```go
func batchProcess(items []Item, batchSize int) {
    for i := 0; i < len(items); i += batchSize {
        end := i + batchSize
        if end > len(items) {
            end = len(items)
        }
        batch := items[i:end]
        processBatch(batch)
    }
}
```

### 4. Using Buffering to Reduce System Calls

**Buffered Writes:**
```go
func writeData(w io.Writer, data [][]byte) error {
    bw := bufio.NewWriter(w)
    defer bw.Flush()

    for _, d := range data {
        if _, err := bw.Write(d); err != nil {
            return err
        }
    }
    return nil
}
```

---

## Testing Concurrent Code

### 1. Using the Race Detector

**Running Tests:**
```bash
go test -race ./...
go test -race -run TestConcurrent
```

### 2. Stress Testing

**Example:**
```go
func TestConcurrentAccess(t *testing.T) {
    cache := NewCache()
    var wg sync.WaitGroup

    // Concurrent writes
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            cache.Set(fmt.Sprintf("key%d", i), i)
        }(i)
    }

    // Concurrent reads
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            cache.Get(fmt.Sprintf("key%d", i))
        }(i)
    }

    wg.Wait()
}
```

### 3. Benchmarking

**Concurrent Benchmarks:**
```go
func BenchmarkConcurrent(b *testing.B) {
    cache := NewCache()

    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            cache.Get("key")
        }
    })
}
```

### 4. Testing Cancellation and Timeout

**Example:**
```go
func TestCancellation(t *testing.T) {
    ctx, cancel := context.WithCancel(context.Background())

    done := make(chan struct{})
    go func() {
        defer close(done)
        worker(ctx)
    }()

    // Cancel
    cancel()

    // Ensure worker exits
    select {
    case <-done:
        // OK
    case <-time.After(time.Second):
        t.Fatal("worker did not stop")
    }
}
```

---

## Summary Checklist

### Design Phase
- [ ] Clarify which data needs concurrent access
- [ ] Determine concurrency boundaries and ownership
- [ ] Choose appropriate synchronization primitives
- [ ] Design graceful shutdown mechanism

### Implementation Phase
- [ ] Limit the number of goroutines
- [ ] Use defer to ensure resource cleanup
- [ ] Use channel directionality correctly
- [ ] Propagate context for cancellation
- [ ] Handle all error cases

### Testing Phase
- [ ] Use -race to detect race conditions
- [ ] Write concurrent test cases
- [ ] Test cancellation and timeout
- [ ] Perform stress testing
- [ ] Benchmark performance

### Code Review Phase
- [ ] Check for goroutine leaks
- [ ] Verify channels are closed correctly
- [ ] Confirm correct lock usage
- [ ] Check error handling
- [ ] Verify graceful shutdown

---

## Recommended Resources

### Official Documentation
- [Effective Go - Concurrency](https://go.dev/doc/effective_go#concurrency)
- [Go Memory Model](https://go.dev/ref/mem)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

### Books
- "Concurrency in Go" - Katherine Cox-Buday
- "The Go Programming Language" - Alan Donovan & Brian Kernighan

### Videos
- [Go Concurrency Patterns](https://www.youtube.com/watch?v=f6kdp27TYZs)
- [Advanced Go Concurrency Patterns](https://www.youtube.com/watch?v=QDDwwePbDtw)

### Tools
- `go test -race` - Race detection
- `go vet` - Static analysis
- `golangci-lint` - Code linting
