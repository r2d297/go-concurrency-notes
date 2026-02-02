package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Example1_BasicGoroutine 演示最基本的 goroutine 使用
func Example1_BasicGoroutine() {
	fmt.Println("=== Example 1: Basic Goroutine ===")

	// 启动一个 goroutine
	go func() {
		fmt.Println("Hello from goroutine!")
	}()

	// 等待一下，让 goroutine 有机会执行
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Main function continues")
}

// Example2_MultipleGoroutines 演示启动多个 goroutine
func Example2_MultipleGoroutines() {
	fmt.Println("\n=== Example 2: Multiple Goroutines ===")

	for i := 0; i < 5; i++ {
		// 注意：必须传递参数，否则会有闭包问题
		go func(id int) {
			fmt.Printf("Goroutine %d is running\n", id)
		}(i)
	}

	time.Sleep(time.Second)
}

// Example3_ClosureProblem 演示循环变量捕获问题
func Example3_ClosureProblem() {
	fmt.Println("\n=== Example 3: Closure Problem ===")

	fmt.Println("Wrong way (closure problem):")
	for i := 0; i < 5; i++ {
		go func() {
			// 错误：所有 goroutine 共享同一个变量 i
			fmt.Printf("%d ", i)
		}()
	}
	time.Sleep(100 * time.Millisecond)
	fmt.Println()

	fmt.Println("Correct way (pass as parameter):")
	for i := 0; i < 5; i++ {
		go func(n int) {
			fmt.Printf("%d ", n)
		}(i)
	}
	time.Sleep(100 * time.Millisecond)
	fmt.Println()

	fmt.Println("Correct way (shadow variable):")
	for i := 0; i < 5; i++ {
		i := i // 创建新变量
		go func() {
			fmt.Printf("%d ", i)
		}()
	}
	time.Sleep(100 * time.Millisecond)
	fmt.Println()
}

// Example4_WaitForCompletion 演示等待 goroutine 完成
func Example4_WaitForCompletion() {
	fmt.Println("\n=== Example 4: Wait for Completion ===")

	// 方法1: 使用 channel
	done := make(chan bool)
	go func() {
		fmt.Println("Working...")
		time.Sleep(500 * time.Millisecond)
		fmt.Println("Done!")
		done <- true
	}()
	<-done // 等待完成

	// 方法2: 使用 WaitGroup（推荐）
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("Another task...")
		time.Sleep(300 * time.Millisecond)
		fmt.Println("Task completed!")
	}()
	wg.Wait()
}

// Example5_GoroutineLeak 演示 goroutine 泄漏
func Example5_GoroutineLeak() {
	fmt.Println("\n=== Example 5: Goroutine Leak ===")

	before := runtime.NumGoroutine()
	fmt.Printf("Goroutines before: %d\n", before)

	// 创建一个会泄漏的 goroutine
	ch := make(chan int)
	go func() {
		val := <-ch // 永远阻塞
		fmt.Println(val)
	}()

	time.Sleep(100 * time.Millisecond)
	after := runtime.NumGoroutine()
	fmt.Printf("Goroutines after: %d (leaked: %d)\n", after, after-before)

	// 注意：这个 goroutine 永远不会结束！
}

// Example6_ProperShutdown 演示正确的关闭方式
func Example6_ProperShutdown() {
	fmt.Println("\n=== Example 6: Proper Shutdown ===")

	done := make(chan struct{})

	// 启动 worker
	go func() {
		for {
			select {
			case <-done:
				fmt.Println("Worker shutting down")
				return
			default:
				fmt.Println("Working...")
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()

	// 运行一段时间
	time.Sleep(time.Second)

	// 通知 worker 关闭
	close(done)
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Main function exiting")
}

// worker 模拟一个工作函数
func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Duration(id*100) * time.Millisecond)
	fmt.Printf("Worker %d done\n", id)
}

// Example7_WorkerPool 演示 worker pool 模式
func Example7_WorkerPool() {
	fmt.Println("\n=== Example 7: Worker Pool ===")

	var wg sync.WaitGroup

	// 启动 3 个 worker
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}

	// 等待所有 worker 完成
	wg.Wait()
	fmt.Println("All workers completed")
}

// Example8_GOMAXPROCS 演示 GOMAXPROCS 的影响
func Example8_GOMAXPROCS() {
	fmt.Println("\n=== Example 8: GOMAXPROCS ===")

	fmt.Printf("NumCPU: %d\n", runtime.NumCPU())
	fmt.Printf("GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))

	// CPU 密集型任务
	start := time.Now()
	var wg sync.WaitGroup

	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			count := 0
			for j := 0; j < 100000000; j++ {
				count++
			}
			fmt.Printf("Goroutine %d counted to %d\n", id, count)
		}(i)
	}

	wg.Wait()
	fmt.Printf("Time taken: %v\n", time.Since(start))
}

// Example9_Gosched 演示主动让出 CPU
func Example9_Gosched() {
	fmt.Println("\n=== Example 9: runtime.Gosched() ===")

	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			fmt.Printf("A")
			runtime.Gosched() // 主动让出 CPU
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			fmt.Printf("B")
			runtime.Gosched()
		}
	}()

	wg.Wait()
	fmt.Println()
}

// Example10_GoroutineInfo 演示如何获取 goroutine 信息
func Example10_GoroutineInfo() {
	fmt.Println("\n=== Example 10: Goroutine Info ===")

	fmt.Printf("Number of goroutines: %d\n", runtime.NumGoroutine())

	// 启动一些 goroutine
	done := make(chan struct{})
	for i := 0; i < 10; i++ {
		go func() {
			<-done
		}()
	}

	fmt.Printf("After starting 10 goroutines: %d\n", runtime.NumGoroutine())

	// 清理
	close(done)
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("After cleanup: %d\n", runtime.NumGoroutine())
}

func main() {
	Example1_BasicGoroutine()
	Example2_MultipleGoroutines()
	Example3_ClosureProblem()
	Example4_WaitForCompletion()
	Example5_GoroutineLeak()
	Example6_ProperShutdown()
	Example7_WorkerPool()
	Example8_GOMAXPROCS()
	Example9_Gosched()
	Example10_GoroutineInfo()

	fmt.Println("\n=== All examples completed ===")
}
