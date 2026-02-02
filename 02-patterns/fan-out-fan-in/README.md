# Fan-out/Fan-in Pattern

## Overview

Fan-out/Fan-in is a pattern where tasks are distributed to multiple workers (fan-out), and then results are merged (fan-in).

## Concept

```
        → Worker 1 →
Input   → Worker 2 →  Merge → Output
        → Worker 3 →
```

## Basic Implementation

```go
// Fan-out: distribute to multiple workers
func fanOut(in <-chan Task, workers int) []<-chan Result {
    channels := make([]<-chan Result, workers)
    for i := 0; i < workers; i++ {
        channels[i] = worker(in)
    }
    return channels
}

// Fan-in: merge multiple channels
func fanIn(channels ...<-chan Result) <-chan Result {
    out := make(chan Result)
    var wg sync.WaitGroup

    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan Result) {
			defer wg.Done()
            for result := range c {
                out <- result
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

## Use Cases

✅ Parallel processing of large amounts of data
✅ Aggregating multiple data sources
✅ Load balancing

## Exercises

1. Implement concurrent web crawler
2. Implement multi-file processor
3. Implement fan-in with sorted results
