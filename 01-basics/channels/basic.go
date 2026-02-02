package main

import (
	"fmt"
	"time"
)

// Example1_UnbufferedChannel 演示无缓冲 channel
func Example1_UnbufferedChannel() {
	fmt.Println("=== Example 1: Unbuffered Channel ===")

	ch := make(chan int)

	// 启动接收者
	go func() {
		value := <-ch
		fmt.Printf("Received: %d\n", value)
	}()

	// 发送会阻塞直到有接收者
	fmt.Println("Sending...")
	ch <- 42
	fmt.Println("Sent!")

	time.Sleep(100 * time.Millisecond)
}

// Example2_BufferedChannel 演示有缓冲 channel
func Example2_BufferedChannel() {
	fmt.Println("\n=== Example 2: Buffered Channel ===")

	ch := make(chan int, 3)

	// 发送不会阻塞（缓冲区未满）
	ch <- 1
	fmt.Println("Sent 1")
	ch <- 2
	fmt.Println("Sent 2")
	ch <- 3
	fmt.Println("Sent 3")

	// 接收
	fmt.Printf("Received: %d\n", <-ch)
	fmt.Printf("Received: %d\n", <-ch)
	fmt.Printf("Received: %d\n", <-ch)

	fmt.Printf("Length: %d, Capacity: %d\n", len(ch), cap(ch))
}

// Example3_ChannelClose 演示关闭 channel
func Example3_ChannelClose() {
	fmt.Println("\n=== Example 3: Channel Close ===")

	ch := make(chan int, 3)

	// 发送一些值
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch) // 关闭 channel

	// 可以继续接收
	fmt.Printf("Received: %d\n", <-ch)
	fmt.Printf("Received: %d\n", <-ch)
	fmt.Printf("Received: %d\n", <-ch)

	// 从已关闭的空 channel 接收会得到零值
	value, ok := <-ch
	fmt.Printf("Received: %d, OK: %v\n", value, ok)
}

// Example4_RangeOverChannel 演示 range 遍历 channel
func Example4_RangeOverChannel() {
	fmt.Println("\n=== Example 4: Range Over Channel ===")

	ch := make(chan int)

	// 发送者
	go func() {
		for i := 0; i < 5; i++ {
			ch <- i
		}
		close(ch) // 必须关闭，否则 range 会死锁
	}()

	// 接收者
	for value := range ch {
		fmt.Printf("Received: %d\n", value)
	}
	fmt.Println("Channel closed, range exited")
}

// Example5_DirectionalChannels 演示单向 channel
func Example5_DirectionalChannels() {
	fmt.Println("\n=== Example 5: Directional Channels ===")

	// 发送者函数
	sender := func(ch chan<- int) {
		for i := 0; i < 3; i++ {
			ch <- i
		}
		close(ch)
	}

	// 接收者函数
	receiver := func(ch <-chan int) {
		for value := range ch {
			fmt.Printf("Received: %d\n", value)
		}
	}

	ch := make(chan int)
	go sender(ch)
	receiver(ch)
}

// Example6_DoneChannel 演示 done channel 模式
func Example6_DoneChannel() {
	fmt.Println("\n=== Example 6: Done Channel ===")

	done := make(chan struct{})

	go func() {
		for {
			select {
			case <-done:
				fmt.Println("Worker received done signal")
				return
			default:
				fmt.Println("Working...")
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()

	time.Sleep(time.Second)
	fmt.Println("Sending done signal")
	close(done)
	time.Sleep(200 * time.Millisecond)
}

// Example7_SimplePipeline 演示简单的 pipeline
func Example7_SimplePipeline() {
	fmt.Println("\n=== Example 7: Simple Pipeline ===")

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

	// 组合 pipeline
	for n := range square(generate(1, 2, 3, 4, 5)) {
		fmt.Printf("%d ", n)
	}
	fmt.Println()
}

// Example8_MultipleProducers 演示多个生产者
func Example8_MultipleProducers() {
	fmt.Println("\n=== Example 8: Multiple Producers ===")

	ch := make(chan int, 10)

	// 启动多个生产者
	for i := 0; i < 3; i++ {
		go func(id int) {
			for j := 0; j < 3; j++ {
				value := id*10 + j
				ch <- value
				fmt.Printf("Producer %d sent %d\n", id, value)
			}
		}(i)
	}

	// 等待一会儿
	time.Sleep(100 * time.Millisecond)

	// 接收所有值
	close(ch)
	for value := range ch {
		fmt.Printf("Received: %d\n", value)
	}
}

// Example9_Semaphore 演示使用 channel 作为信号量
func Example9_Semaphore() {
	fmt.Println("\n=== Example 9: Semaphore ===")

	const maxConcurrent = 3
	sem := make(chan struct{}, maxConcurrent)

	for i := 0; i < 10; i++ {
		sem <- struct{}{} // 获取令牌

		go func(id int) {
			defer func() { <-sem }() // 释放令牌

			fmt.Printf("Task %d started\n", id)
			time.Sleep(200 * time.Millisecond)
			fmt.Printf("Task %d finished\n", id)
		}(i)
	}

	// 等待所有任务完成
	for i := 0; i < maxConcurrent; i++ {
		sem <- struct{}{}
	}
	fmt.Println("All tasks completed")
}

// Example10_Timeout 演示超时模式
func Example10_Timeout() {
	fmt.Println("\n=== Example 10: Timeout ===")

	ch := make(chan int)

	// 模拟慢速操作
	go func() {
		time.Sleep(2 * time.Second)
		ch <- 42
	}()

	select {
	case value := <-ch:
		fmt.Printf("Received: %d\n", value)
	case <-time.After(time.Second):
		fmt.Println("Timeout!")
	}
}

func main() {
	Example1_UnbufferedChannel()
	Example2_BufferedChannel()
	Example3_ChannelClose()
	Example4_RangeOverChannel()
	Example5_DirectionalChannels()
	Example6_DoneChannel()
	Example7_SimplePipeline()
	Example8_MultipleProducers()
	Example9_Semaphore()
	Example10_Timeout()

	fmt.Println("\n=== All examples completed ===")
}
