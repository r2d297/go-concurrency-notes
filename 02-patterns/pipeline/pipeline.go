package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Example1_SimplePipeline 简单的 pipeline
func Example1_SimplePipeline() {
	fmt.Println("=== Example 1: Simple Pipeline ===")

	// Stage 1: 生成数字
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

	// Stage 2: 平方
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

	// Stage 3: 过滤偶数
	filterEven := func(in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for n := range in {
				if n%2 == 0 {
					out <- n
				}
			}
		}()
		return out
	}

	// 组合 pipeline
	pipeline := filterEven(square(generate(1, 2, 3, 4, 5, 6)))

	// 消费结果
	for n := range pipeline {
		fmt.Printf("%d ", n)
	}
	fmt.Println()
}

// Example2_StringProcessing 字符串处理 pipeline
func Example2_StringProcessing() {
	fmt.Println("\n=== Example 2: String Processing ===")

	lines := []string{
		"hello world",
		"",
		"  go programming  ",
		"PIPELINE PATTERN",
		"",
	}

	// Stage 1: 生成
	gen := func(lines []string) <-chan string {
		out := make(chan string)
		go func() {
			defer close(out)
			for _, line := range lines {
				out <- line
			}
		}()
		return out
	}

	// Stage 2: 修剪空格
	trim := func(in <-chan string) <-chan string {
		out := make(chan string)
		go func() {
			defer close(out)
			for s := range in {
				out <- strings.TrimSpace(s)
			}
		}()
		return out
	}

	// Stage 3: 过滤空字符串
	filterEmpty := func(in <-chan string) <-chan string {
		out := make(chan string)
		go func() {
			defer close(out)
			for s := range in {
				if s != "" {
					out <- s
				}
			}
		}()
		return out
	}

	// Stage 4: 转小写
	toLower := func(in <-chan string) <-chan string {
		out := make(chan string)
		go func() {
			defer close(out)
			for s := range in {
				out <- strings.ToLower(s)
			}
		}()
		return out
	}

	// 组合
	pipeline := toLower(filterEmpty(trim(gen(lines))))

	for s := range pipeline {
		fmt.Println(s)
	}
}

// Example3_WithContext context 取消
func Example3_WithContext() {
	fmt.Println("\n=== Example 3: With Context ===")

	generate := func(ctx context.Context, nums ...int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for _, n := range nums {
				select {
				case out <- n:
				case <-ctx.Done():
					return
				}
			}
		}()
		return out
	}

	square := func(ctx context.Context, in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for n := range in {
				select {
				case out <- n * n:
				case <-ctx.Done():
					return
				}
			}
		}()
		return out
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	pipeline := square(ctx, generate(ctx, 1, 2, 3, 4, 5))

	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel() // 提前取消
	}()

	count := 0
	for n := range pipeline {
		fmt.Printf("%d ", n)
		count++
	}
	fmt.Printf("\nProcessed %d items before cancellation\n", count)
}

// Example4_ParallelStage 并行阶段
func Example4_ParallelStage() {
	fmt.Println("\n=== Example 4: Parallel Stage ===")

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

	// 慢速处理（模拟）
	slowSquare := func(in <-chan int, workers int) <-chan int {
		out := make(chan int)

		// 启动多个 worker
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				for n := range in {
					time.Sleep(10 * time.Millisecond)
					fmt.Printf("Worker %d: %d^2 = %d\n", id, n, n*n)
					out <- n * n
				}
			}(i)
		}

		go func() {
			wg.Wait()
			close(out)
		}()

		return out
	}

	start := time.Now()
	pipeline := slowSquare(generate(1, 2, 3, 4, 5), 3)

	results := []int{}
	for n := range pipeline {
		results = append(results, n)
	}

	fmt.Printf("Results: %v\n", results)
	fmt.Printf("Time: %v\n", time.Since(start))
}

// Example5_Batching 批处理
func Example5_Batching() {
	fmt.Println("\n=== Example 5: Batching ===")

	generate := func(n int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for i := 0; i < n; i++ {
				out <- i
			}
		}()
		return out
	}

	batch := func(in <-chan int, size int) <-chan []int {
		out := make(chan []int)
		go func() {
			defer close(out)
			b := make([]int, 0, size)
			for n := range in {
				b = append(b, n)
				if len(b) >= size {
					out <- b
					b = make([]int, 0, size)
				}
			}
			if len(b) > 0 {
				out <- b
			}
		}()
		return out
	}

	pipeline := batch(generate(10), 3)

	for b := range pipeline {
		fmt.Printf("Batch: %v\n", b)
	}
}

func main() {
	Example1_SimplePipeline()
	Example2_StringProcessing()
	Example3_WithContext()
	Example4_ParallelStage()
	Example5_Batching()

	fmt.Println("\n=== All examples completed ===")
}
