package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// Example11_ContextCancellation 使用 context 控制 goroutine
func Example11_ContextCancellation() {
	fmt.Println("\n=== Example 11: Context Cancellation ===")

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("Goroutine received cancellation signal")
				return
			default:
				fmt.Println("Working...")
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()

	time.Sleep(time.Second)
	fmt.Println("Sending cancellation signal")
	cancel()
	time.Sleep(300 * time.Millisecond)
}

// Example12_ContextTimeout 使用 context 设置超时
func Example12_ContextTimeout() {
	fmt.Println("\n=== Example 12: Context Timeout ===")

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	go func() {
		select {
		case <-time.After(1 * time.Second):
			fmt.Println("Task completed")
		case <-ctx.Done():
			fmt.Printf("Task cancelled: %v\n", ctx.Err())
		}
	}()

	time.Sleep(time.Second)
}

// Example13_ConcurrentCounter 演示并发安全的计数器
func Example13_ConcurrentCounter() {
	fmt.Println("\n=== Example 13: Concurrent Counter ===")

	// 不安全的计数器
	var unsafeCounter int
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			unsafeCounter++ // 竞态条件
		}()
	}
	wg.Wait()
	fmt.Printf("Unsafe counter: %d (expected 1000)\n", unsafeCounter)

	// 使用 atomic 的安全计数器
	var safeCounter atomic.Int64
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			safeCounter.Add(1)
		}()
	}
	wg.Wait()
	fmt.Printf("Safe counter: %d (expected 1000)\n", safeCounter.Load())
}

// Task 表示一个任务
type Task struct {
	ID   int
	Work func() error
}

// Example14_BoundedWorkerPool 有界的 worker pool
func Example14_BoundedWorkerPool() {
	fmt.Println("\n=== Example 14: Bounded Worker Pool ===")

	const (
		numWorkers = 3
		numTasks   = 10
	)

	tasks := make(chan Task, numTasks)
	results := make(chan int, numTasks)
	var wg sync.WaitGroup

	// 启动 worker
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for task := range tasks {
				fmt.Printf("Worker %d processing task %d\n", workerID, task.ID)
				task.Work()
				results <- task.ID
			}
		}(i)
	}

	// 发送任务
	for i := 0; i < numTasks; i++ {
		taskID := i
		tasks <- Task{
			ID: taskID,
			Work: func() error {
				time.Sleep(200 * time.Millisecond)
				return nil
			},
		}
	}
	close(tasks)

	// 等待所有 worker 完成
	go func() {
		wg.Wait()
		close(results)
	}()

	// 收集结果
	completed := 0
	for range results {
		completed++
	}
	fmt.Printf("Completed %d tasks\n", completed)
}

// Example15_ErrorHandling 演示 goroutine 中的错误处理
func Example15_ErrorHandling() {
	fmt.Println("\n=== Example 15: Error Handling ===")

	type result struct {
		value int
		err   error
	}

	results := make(chan result, 3)
	var wg sync.WaitGroup

	// 启动多个可能失败的任务
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// 模拟可能失败的操作
			if id == 1 {
				results <- result{err: fmt.Errorf("task %d failed", id)}
				return
			}
			results <- result{value: id * 10, err: nil}
		}(i)
	}

	// 等待并关闭 results channel
	go func() {
		wg.Wait()
		close(results)
	}()

	// 收集结果
	for res := range results {
		if res.err != nil {
			fmt.Printf("Error: %v\n", res.err)
		} else {
			fmt.Printf("Success: %d\n", res.value)
		}
	}
}

// Example16_RateLimiting 演示速率限制
func Example16_RateLimiting() {
	fmt.Println("\n=== Example 16: Rate Limiting ===")

	// 创建一个限速器：每 200ms 一个令牌
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for i := 0; i < 5; i++ {
		<-ticker.C // 等待令牌
		go func(id int) {
			fmt.Printf("Task %d started at %v\n", id, time.Now().Format("15:04:05.000"))
		}(i)
	}

	time.Sleep(time.Second)
}

// Example17_PanicRecovery 演示 goroutine 中的 panic 恢复
func Example17_PanicRecovery() {
	fmt.Println("\n=== Example 17: Panic Recovery ===")

	var wg sync.WaitGroup

	// 没有 recover 的 goroutine（会导致程序崩溃）
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("Recovered from panic: %v\n", r)
			}
		}()
		panic("something went wrong!")
	}()

	wg.Wait()
	fmt.Println("Main continues after panic recovery")
}

// Example18_GoroutineLeakDetection 检测 goroutine 泄漏
func Example18_GoroutineLeakDetection() {
	fmt.Println("\n=== Example 18: Goroutine Leak Detection ===")

	before := runtime.NumGoroutine()
	fmt.Printf("Goroutines before: %d\n", before)

	// 创建会正确清理的 goroutine
	done := make(chan struct{})
	for i := 0; i < 10; i++ {
		go func() {
			<-done
		}()
	}

	fmt.Printf("Goroutines during: %d\n", runtime.NumGoroutine())

	// 清理
	close(done)
	time.Sleep(100 * time.Millisecond)

	after := runtime.NumGoroutine()
	fmt.Printf("Goroutines after: %d\n", after)

	if after > before {
		fmt.Printf("Warning: %d goroutines leaked!\n", after-before)
	} else {
		fmt.Println("No goroutine leak detected")
	}
}

// Example19_DynamicWorkerPool 动态调整的 worker pool
func Example19_DynamicWorkerPool() {
	fmt.Println("\n=== Example 19: Dynamic Worker Pool ===")

	type WorkerPool struct {
		tasks   chan func()
		workers atomic.Int32
		maxSize int
		wg      sync.WaitGroup
	}

	pool := &WorkerPool{
		tasks:   make(chan func(), 100),
		maxSize: 5,
	}

	// 启动初始 worker
	startWorker := func() {
		pool.workers.Add(1)
		pool.wg.Add(1)
		go func() {
			defer pool.wg.Done()
			defer pool.workers.Add(-1)

			for task := range pool.tasks {
				task()
			}
			fmt.Printf("Worker exiting. Remaining: %d\n", pool.workers.Load())
		}()
	}

	// 提交任务
	submit := func(task func()) {
		// 如果需要，启动新 worker
		if pool.workers.Load() < int32(pool.maxSize) {
			startWorker()
		}
		pool.tasks <- task
	}

	// 提交一些任务
	for i := 0; i < 15; i++ {
		taskID := i
		submit(func() {
			fmt.Printf("Processing task %d by worker\n", taskID)
			time.Sleep(100 * time.Millisecond)
		})
	}

	// 等待所有任务完成
	time.Sleep(time.Second)
	close(pool.tasks)
	pool.wg.Wait()

	fmt.Printf("All tasks completed. Final workers: %d\n", pool.workers.Load())
}

// Example20_FanOutFanIn 演示 fan-out/fan-in 模式
func Example20_FanOutFanIn() {
	fmt.Println("\n=== Example 20: Fan-out/Fan-in ===")

	// 生成数字
	generate := func(nums ...int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for _, n := range nums {
				out <- n
			}
		}()
		return out
	}

	// 平方数字
	square := func(in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for n := range in {
				out <- n * n
			}
		}()
		return out
	}

	// 合并多个 channel
	merge := func(cs ...<-chan int) <-chan int {
		out := make(chan int)
		var wg sync.WaitGroup

		output := func(c <-chan int) {
			defer wg.Done()
			for n := range c {
				out <- n
			}
		}

		wg.Add(len(cs))
		for _, c := range cs {
			go output(c)
		}

		go func() {
			wg.Wait()
			close(out)
		}()

		return out
	}

	// 构建 pipeline
	in := generate(1, 2, 3, 4, 5)

	// Fan-out：启动多个 square goroutine
	c1 := square(in)
	c2 := square(in)

	// Fan-in：合并结果
	for n := range merge(c1, c2) {
		fmt.Printf("%d ", n)
	}
	fmt.Println()
}

// RunAdvancedExamples 运行所有高级示例
func RunAdvancedExamples() {
	Example11_ContextCancellation()
	Example12_ContextTimeout()
	Example13_ConcurrentCounter()
	Example14_BoundedWorkerPool()
	Example15_ErrorHandling()
	Example16_RateLimiting()
	Example17_PanicRecovery()
	Example18_GoroutineLeakDetection()
	Example19_DynamicWorkerPool()
	Example20_FanOutFanIn()
}
