package main

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestBasicGoroutine 测试基本的 goroutine 创建
func TestBasicGoroutine(t *testing.T) {
	done := make(chan bool)
	go func() {
		done <- true
	}()

	select {
	case <-done:
		// Success
	case <-time.After(time.Second):
		t.Fatal("Goroutine did not complete")
	}
}

// TestMultipleGoroutines 测试多个 goroutine
func TestMultipleGoroutines(t *testing.T) {
	const numGoroutines = 10
	var counter atomic.Int32
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Add(1)
		}()
	}

	wg.Wait()

	if counter.Load() != numGoroutines {
		t.Errorf("Expected %d, got %d", numGoroutines, counter.Load())
	}
}

// TestClosureProblem 测试闭包问题
func TestClosureProblem(t *testing.T) {
	results := make(chan int, 5)
	var wg sync.WaitGroup

	// 正确的方式：传递参数
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			results <- n
		}(i)
	}

	wg.Wait()
	close(results)

	seen := make(map[int]bool)
	for val := range results {
		seen[val] = true
	}

	// 应该看到所有 0-4 的值
	for i := 0; i < 5; i++ {
		if !seen[i] {
			t.Errorf("Missing value %d", i)
		}
	}
}

// TestGoroutineWithWaitGroup 测试 WaitGroup
func TestGoroutineWithWaitGroup(t *testing.T) {
	var wg sync.WaitGroup
	completed := make(chan int, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond)
			completed <- id
		}(i)
	}

	// 等待所有 goroutine 完成
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success
	case <-time.After(time.Second):
		t.Fatal("WaitGroup timeout")
	}
}

// TestContextCancellation 测试 context 取消
func TestContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		<-ctx.Done()
		close(done)
	}()

	cancel()

	select {
	case <-done:
		// Success
	case <-time.After(time.Second):
		t.Fatal("Context cancellation not received")
	}
}

// TestContextTimeout 测试 context 超时
func TestContextTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	select {
	case <-ctx.Done():
		if ctx.Err() != context.DeadlineExceeded {
			t.Errorf("Expected DeadlineExceeded, got %v", ctx.Err())
		}
	case <-time.After(time.Second):
		t.Fatal("Timeout not triggered")
	}
}

// TestNoGoroutineLeak 测试没有 goroutine 泄漏
func TestNoGoroutineLeak(t *testing.T) {
	before := runtime.NumGoroutine()

	done := make(chan struct{})
	for i := 0; i < 10; i++ {
		go func() {
			<-done
		}()
	}

	// 确保 goroutine 已启动
	time.Sleep(50 * time.Millisecond)

	// 清理
	close(done)

	// 等待 goroutine 退出
	time.Sleep(100 * time.Millisecond)

	after := runtime.NumGoroutine()
	if after > before+1 { // +1 for test goroutine
		t.Errorf("Goroutine leak detected: before=%d, after=%d", before, after)
	}
}

// TestConcurrentCounter 测试并发安全的计数器
func TestConcurrentCounter(t *testing.T) {
	var counter atomic.Int64
	var wg sync.WaitGroup

	const iterations = 1000

	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Add(1)
		}()
	}

	wg.Wait()

	if counter.Load() != iterations {
		t.Errorf("Expected %d, got %d", iterations, counter.Load())
	}
}

// TestPanicRecovery 测试 panic 恢复
func TestPanicRecovery(t *testing.T) {
	var wg sync.WaitGroup
	recovered := make(chan bool, 1)

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			if r := recover(); r != nil {
				recovered <- true
			}
		}()
		panic("test panic")
	}()

	wg.Wait()

	select {
	case <-recovered:
		// Success
	default:
		t.Fatal("Panic was not recovered")
	}
}

// TestWorkerPool 测试 worker pool
func TestWorkerPool(t *testing.T) {
	const (
		numWorkers = 3
		numTasks   = 10
	)

	tasks := make(chan int, numTasks)
	results := make(chan int, numTasks)
	var wg sync.WaitGroup

	// 启动 workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range tasks {
				results <- task * 2
			}
		}()
	}

	// 发送任务
	for i := 0; i < numTasks; i++ {
		tasks <- i
	}
	close(tasks)

	// 等待完成
	go func() {
		wg.Wait()
		close(results)
	}()

	// 验证结果
	count := 0
	for range results {
		count++
	}

	if count != numTasks {
		t.Errorf("Expected %d results, got %d", numTasks, count)
	}
}

// TestRateLimiting 测试速率限制
func TestRateLimiting(t *testing.T) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	start := time.Now()
	count := 0

	for i := 0; i < 3; i++ {
		<-ticker.C
		count++
	}

	elapsed := time.Since(start)

	// 应该至少花费 200ms (3 个 tick，间隔 100ms)
	if elapsed < 200*time.Millisecond {
		t.Errorf("Rate limiting too fast: %v", elapsed)
	}

	if count != 3 {
		t.Errorf("Expected 3 ticks, got %d", count)
	}
}

// BenchmarkGoroutineCreation 基准测试 goroutine 创建
func BenchmarkGoroutineCreation(b *testing.B) {
	var wg sync.WaitGroup
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		wg.Add(1)
		go func() {
			wg.Done()
		}()
	}

	wg.Wait()
}

// BenchmarkChannelCommunication 基准测试 channel 通信
func BenchmarkChannelCommunication(b *testing.B) {
	ch := make(chan int)
	b.ResetTimer()

	go func() {
		for i := 0; i < b.N; i++ {
			ch <- i
		}
	}()

	for i := 0; i < b.N; i++ {
		<-ch
	}
}

// BenchmarkAtomicIncrement 基准测试 atomic 增加
func BenchmarkAtomicIncrement(b *testing.B) {
	var counter atomic.Int64
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			counter.Add(1)
		}
	})
}

// BenchmarkMutexIncrement 基准测试 mutex 保护的增加
func BenchmarkMutexIncrement(b *testing.B) {
	var (
		counter int
		mu      sync.Mutex
	)

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			mu.Lock()
			counter++
			mu.Unlock()
		}
	})
}

// BenchmarkWorkerPool 基准测试 worker pool
func BenchmarkWorkerPool(b *testing.B) {
	const numWorkers = 10

	tasks := make(chan int, b.N)
	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range tasks {
				// 模拟工作
			}
		}()
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tasks <- i
	}
	close(tasks)

	wg.Wait()
}
