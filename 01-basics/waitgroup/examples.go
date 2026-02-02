package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Example1_BasicWaitGroup 基本的 WaitGroup 使用
func Example1_BasicWaitGroup() {
	fmt.Println("=== Example 1: Basic WaitGroup ===")

	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("Worker %d starting\n", id)
			time.Sleep(time.Duration(id*100) * time.Millisecond)
			fmt.Printf("Worker %d done\n", id)
		}(i)
	}

	fmt.Println("Waiting for workers...")
	wg.Wait()
	fmt.Println("All workers completed")
}

// Example2_MultipleAdds 多次调用 Add
func Example2_MultipleAdds() {
	fmt.Println("\n=== Example 2: Multiple Adds ===")

	var wg sync.WaitGroup

	// 一次性添加多个
	wg.Add(3)

	go func() {
		defer wg.Done()
		fmt.Println("Task 1")
	}()

	go func() {
		defer wg.Done()
		fmt.Println("Task 2")
	}()

	go func() {
		defer wg.Done()
		fmt.Println("Task 3")
	}()

	wg.Wait()
	fmt.Println("All tasks completed")
}

// Example3_PassingByPointer 通过指针传递 WaitGroup
func Example3_PassingByPointer() {
	fmt.Println("\n=== Example 3: Passing by Pointer ===")

	worker := func(id int, wg *sync.WaitGroup) {
		defer wg.Done()
		fmt.Printf("Worker %d working\n", id)
		time.Sleep(100 * time.Millisecond)
	}

	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}

	wg.Wait()
	fmt.Println("All workers done")
}

// Example4_CollectingResults 收集结果
func Example4_CollectingResults() {
	fmt.Println("\n=== Example 4: Collecting Results ===")

	inputs := []int{1, 2, 3, 4, 5}
	results := make([]int, len(inputs))
	var wg sync.WaitGroup

	for i, input := range inputs {
		wg.Add(1)
		go func(idx, val int) {
			defer wg.Done()
			results[idx] = val * val
		}(i, input)
	}

	wg.Wait()
	fmt.Printf("Results: %v\n", results)
}

// Example5_ErrorHandling 错误处理
func Example5_ErrorHandling() {
	fmt.Println("\n=== Example 5: Error Handling ===")

	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		errors []error
	)

	process := func(id int) error {
		if id%2 == 0 {
			return fmt.Errorf("error processing %d", id)
		}
		return nil
	}

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if err := process(id); err != nil {
				mu.Lock()
				errors = append(errors, err)
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()

	if len(errors) > 0 {
		fmt.Printf("Encountered %d errors:\n", len(errors))
		for _, err := range errors {
			fmt.Printf("  - %v\n", err)
		}
	}
}

// Example6_WorkerPool Worker Pool 模式
func Example6_WorkerPool() {
	fmt.Println("\n=== Example 6: Worker Pool ===")

	const numWorkers = 3
	jobs := make(chan int, 10)
	var wg sync.WaitGroup

	// 启动 workers
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				fmt.Printf("Worker %d processing job %d\n", id, job)
				time.Sleep(100 * time.Millisecond)
			}
		}(w)
	}

	// 发送任务
	for j := 0; j < 10; j++ {
		jobs <- j
	}
	close(jobs)

	wg.Wait()
	fmt.Println("All jobs processed")
}

// Example7_WithTimeout 带超时的等待
func Example7_WithTimeout() {
	fmt.Println("\n=== Example 7: With Timeout ===")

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

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		time.Sleep(2 * time.Second)
	}()

	if waitWithTimeout(&wg, time.Second) {
		fmt.Println("Completed in time")
	} else {
		fmt.Println("Timeout!")
	}
}

// Example8_WithContext 结合 Context 使用
func Example8_WithContext() {
	fmt.Println("\n=== Example 8: With Context ===")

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

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		time.Sleep(2 * time.Second)
	}()

	if err := waitWithContext(ctx, &wg); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Println("Completed")
	}
}

// Example9_RateLimiting 限流
func Example9_RateLimiting() {
	fmt.Println("\n=== Example 9: Rate Limiting ===")

	const maxConcurrent = 3
	var wg sync.WaitGroup
	sem := make(chan struct{}, maxConcurrent)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		sem <- struct{}{} // 获取令牌

		go func(id int) {
			defer wg.Done()
			defer func() { <-sem }() // 释放令牌

			fmt.Printf("Task %d starting\n", id)
			time.Sleep(200 * time.Millisecond)
			fmt.Printf("Task %d done\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("All tasks completed")
}

// Example10_NestedWaitGroups 嵌套 WaitGroup
func Example10_NestedWaitGroups() {
	fmt.Println("\n=== Example 10: Nested WaitGroups ===")

	var outerWg sync.WaitGroup

	for i := 0; i < 3; i++ {
		outerWg.Add(1)
		go func(groupID int) {
			defer outerWg.Done()
			fmt.Printf("Group %d starting\n", groupID)

			var innerWg sync.WaitGroup
			for j := 0; j < 3; j++ {
				innerWg.Add(1)
				go func(taskID int) {
					defer innerWg.Done()
					fmt.Printf("  Group %d, Task %d\n", groupID, taskID)
					time.Sleep(50 * time.Millisecond)
				}(j)
			}

			innerWg.Wait()
			fmt.Printf("Group %d completed\n", groupID)
		}(i)
	}

	outerWg.Wait()
	fmt.Println("All groups completed")
}

func main() {
	Example1_BasicWaitGroup()
	Example2_MultipleAdds()
	Example3_PassingByPointer()
	Example4_CollectingResults()
	Example5_ErrorHandling()
	Example6_WorkerPool()
	Example7_WithTimeout()
	Example8_WithContext()
	Example9_RateLimiting()
	Example10_NestedWaitGroups()

	fmt.Println("\n=== All examples completed ===")
}
