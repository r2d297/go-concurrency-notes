package main

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestBasicWaitGroup 测试基本的 WaitGroup 使用
func TestBasicWaitGroup(t *testing.T) {
	var wg sync.WaitGroup
	counter := atomic.Int32{}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Add(1)
		}()
	}

	wg.Wait()

	if counter.Load() != 10 {
		t.Errorf("Expected 10, got %d", counter.Load())
	}
}

// TestMultipleAdds 测试多次 Add
func TestMultipleAdds(t *testing.T) {
	var wg sync.WaitGroup

	wg.Add(5)
	for i := 0; i < 5; i++ {
		go func() {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond)
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success
	case <-time.After(time.Second):
		t.Fatal("WaitGroup did not complete")
	}
}

// TestPassingByPointer 测试指针传递
func TestPassingByPointer(t *testing.T) {
	worker := func(wg *sync.WaitGroup, counter *atomic.Int32) {
		defer wg.Done()
		counter.Add(1)
	}

	var wg sync.WaitGroup
	var counter atomic.Int32

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go worker(&wg, &counter)
	}

	wg.Wait()

	if counter.Load() != 10 {
		t.Errorf("Expected 10, got %d", counter.Load())
	}
}

// TestCollectingResults 测试收集结果
func TestCollectingResults(t *testing.T) {
	inputs := []int{1, 2, 3, 4, 5}
	results := make([]int, len(inputs))
	var wg sync.WaitGroup

	for i, val := range inputs {
		wg.Add(1)
		go func(idx, v int) {
			defer wg.Done()
			results[idx] = v * v
		}(i, val)
	}

	wg.Wait()

	expected := []int{1, 4, 9, 16, 25}
	for i, exp := range expected {
		if results[i] != exp {
			t.Errorf("Index %d: expected %d, got %d", i, exp, results[i])
		}
	}
}

// TestErrorHandling 测试错误处理
func TestErrorHandling(t *testing.T) {
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		errors []error
	)

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if id%2 == 0 {
				mu.Lock()
				errors = append(errors, nil)
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()

	if len(errors) == 0 {
		t.Error("Expected some errors")
	}
}

// TestWorkerPool 测试 worker pool
func TestWorkerPool(t *testing.T) {
	const numWorkers = 3
	const numJobs = 10

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)
	var wg sync.WaitGroup

	// 启动 workers
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				results <- job * 2
			}
		}()
	}

	// 发送任务
	for j := 0; j < numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// 等待完成
	go func() {
		wg.Wait()
		close(results)
	}()

	// 收集结果
	count := 0
	for range results {
		count++
	}

	if count != numJobs {
		t.Errorf("Expected %d results, got %d", numJobs, count)
	}
}

// TestWithTimeout 测试超时
func TestWithTimeout(t *testing.T) {
	waitWithTimeout := func(wg *sync.WaitGroup, timeout time.Duration) bool {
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

	// 测试正常完成
	t.Run("completes in time", func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(50 * time.Millisecond)
		}()

		if !waitWithTimeout(&wg, time.Second) {
			t.Error("Should complete in time")
		}
	})

	// 测试超时
	t.Run("times out", func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(time.Second)
		}()

		if waitWithTimeout(&wg, 50*time.Millisecond) {
			t.Error("Should timeout")
		}
	})
}

// TestWithContext 测试 context 集成
func TestWithContext(t *testing.T) {
	waitWithContext := func(ctx context.Context, wg *sync.WaitGroup) error {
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

	t.Run("completes", func(t *testing.T) {
		ctx := context.Background()
		var wg sync.WaitGroup

		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond)
		}()

		if err := waitWithContext(ctx, &wg); err != nil {
			t.Errorf("Should not error: %v", err)
		}
	})

	t.Run("cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		var wg sync.WaitGroup

		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(time.Second)
		}()

		go func() {
			time.Sleep(50 * time.Millisecond)
			cancel()
		}()

		err := waitWithContext(ctx, &wg)
		if err != context.Canceled {
			t.Errorf("Expected context.Canceled, got %v", err)
		}
	})
}

// TestNoGoroutineLeak 测试没有 goroutine 泄漏
func TestNoGoroutineLeak(t *testing.T) {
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
	time.Sleep(50 * time.Millisecond)

	after := runtime.NumGoroutine()
	if after > before+1 { // +1 for test goroutine
		t.Errorf("Goroutine leak: before=%d, after=%d", before, after)
	}
}

// TestRateLimiting 测试速率限制
func TestRateLimiting(t *testing.T) {
	const maxConcurrent = 3
	var (
		wg          sync.WaitGroup
		sem         = make(chan struct{}, maxConcurrent)
		running     atomic.Int32
		maxRunning  atomic.Int32
	)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		sem <- struct{}{}

		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			current := running.Add(1)
			for {
				max := maxRunning.Load()
				if current <= max || maxRunning.CompareAndSwap(max, current) {
					break
				}
			}

			time.Sleep(10 * time.Millisecond)
			running.Add(-1)
		}()
	}

	wg.Wait()

	if maxRunning.Load() > maxConcurrent {
		t.Errorf("Max concurrent exceeded: %d > %d", maxRunning.Load(), maxConcurrent)
	}
}

// BenchmarkWaitGroup 基准测试 WaitGroup
func BenchmarkWaitGroup(b *testing.B) {
	b.Run("Add and Done", func(b *testing.B) {
		var wg sync.WaitGroup
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			wg.Add(1)
			wg.Done()
		}
	})

	b.Run("Wait", func(b *testing.B) {
		var wg sync.WaitGroup
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			wg.Add(1)
			go func() {
				wg.Done()
			}()
			wg.Wait()
		}
	})
}

// BenchmarkWaitGroupParallel 并行基准测试
func BenchmarkWaitGroupParallel(b *testing.B) {
	var wg sync.WaitGroup

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			wg.Add(1)
			go func() {
				wg.Done()
			}()
		}
	})

	wg.Wait()
}
