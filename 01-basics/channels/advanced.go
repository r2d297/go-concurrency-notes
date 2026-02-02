package main

import (
	"fmt"
	"sync"
	"time"
)

// Example11_FanOut 演示 fan-out 模式
func Example11_FanOut() {
	fmt.Println("\n=== Example 11: Fan-out ===")

	// 生成任务
	jobs := make(chan int, 10)
	go func() {
		for i := 0; i < 10; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	// 启动多个 worker (fan-out)
	results := make([]<-chan int, 3)
	for i := 0; i < 3; i++ {
		results[i] = worker(i, jobs)
	}

	// 等待所有结果
	time.Sleep(time.Second)
}

func worker(id int, jobs <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for job := range jobs {
			fmt.Printf("Worker %d processing job %d\n", id, job)
			time.Sleep(100 * time.Millisecond)
			out <- job * 2
		}
	}()
	return out
}

// Example12_FanIn 演示 fan-in 模式
func Example12_FanIn() {
	fmt.Println("\n=== Example 12: Fan-in ===")

	// 创建多个输入 channel
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	// 生产者
	go func() {
		for i := 0; i < 3; i++ {
			ch1 <- i
		}
		close(ch1)
	}()

	go func() {
		for i := 10; i < 13; i++ {
			ch2 <- i
		}
		close(ch2)
	}()

	go func() {
		for i := 20; i < 23; i++ {
			ch3 <- i
		}
		close(ch3)
	}()

	// Fan-in: 合并所有 channel
	merged := merge(ch1, ch2, ch3)
	for value := range merged {
		fmt.Printf("Received: %d\n", value)
	}
}

// merge 合并多个 channel 为一个
func merge(channels ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	// 为每个输入 channel 启动一个 goroutine
	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for value := range c {
				out <- value
			}
		}(ch)
	}

	// 等待所有输入关闭，然后关闭输出
	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

// Example13_OrDone 演示 or-done 模式
func Example13_OrDone() {
	fmt.Println("\n=== Example 13: Or-done ===")

	done := make(chan struct{})
	values := make(chan int)

	// 生产者
	go func() {
		defer close(values)
		for i := 0; i < 10; i++ {
			select {
			case values <- i:
			case <-done:
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// 使用 or-done 包装
	for value := range orDone(done, values) {
		fmt.Printf("Received: %d\n", value)
		if value == 3 {
			close(done) // 提前取消
			break
		}
	}
	time.Sleep(200 * time.Millisecond)
}

// orDone 包装 channel，在 done 时自动退出
func orDone(done <-chan struct{}, c <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case <-done:
				return
			case v, ok := <-c:
				if !ok {
					return
				}
				select {
				case out <- v:
				case <-done:
					return
				}
			}
		}
	}()
	return out
}

// Example14_Bridge 演示桥接 channel 的 channel
func Example14_Bridge() {
	fmt.Println("\n=== Example 14: Bridge Channel ===")

	// 创建一个 channel of channels
	chStream := make(chan (<-chan int))

	// 生成多个 channel
	go func() {
		defer close(chStream)
		for i := 0; i < 3; i++ {
			ch := make(chan int)
			chStream <- ch
			go func(ch chan int, base int) {
				defer close(ch)
				for j := 0; j < 3; j++ {
					ch <- base*10 + j
				}
			}(ch, i)
		}
	}()

	// 桥接所有 channel
	for value := range bridge(nil, chStream) {
		fmt.Printf("Received: %d\n", value)
	}
}

// bridge 将 channel of channels 桥接为单个 channel
func bridge(done <-chan struct{}, chStream <-chan <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			var stream <-chan int
			select {
			case maybeStream, ok := <-chStream:
				if !ok {
					return
				}
				stream = maybeStream
			case <-done:
				return
			}

			for value := range orDone(done, stream) {
				select {
				case out <- value:
				case <-done:
					return
				}
			}
		}
	}()
	return out
}

// Example15_Tee 演示 tee 模式
func Example15_Tee() {
	fmt.Println("\n=== Example 15: Tee Channel ===")

	in := make(chan int)

	// 生产者
	go func() {
		defer close(in)
		for i := 0; i < 5; i++ {
			in <- i
		}
	}()

	// Tee: 复制到两个 channel
	out1, out2 := tee(nil, in)

	// 两个消费者
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for value := range out1 {
			fmt.Printf("Consumer 1: %d\n", value)
		}
	}()

	go func() {
		defer wg.Done()
		for value := range out2 {
			fmt.Printf("Consumer 2: %d\n", value)
		}
	}()

	wg.Wait()
}

// tee 将一个 channel 复制到两个 channel
func tee(done <-chan struct{}, in <-chan int) (<-chan int, <-chan int) {
	out1 := make(chan int)
	out2 := make(chan int)

	go func() {
		defer close(out1)
		defer close(out2)

		for value := range orDone(done, in) {
			var out1, out2 = out1, out2
			for i := 0; i < 2; i++ {
				select {
				case out1 <- value:
					out1 = nil
				case out2 <- value:
					out2 = nil
				case <-done:
					return
				}
			}
		}
	}()

	return out1, out2
}

// Example16_RateLimiter 演示速率限制
func Example16_RateLimiter() {
	fmt.Println("\n=== Example 16: Rate Limiter ===")

	// 创建速率限制器：每 200ms 一个令牌
	limiter := time.Tick(200 * time.Millisecond)

	requests := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		requests <- i
	}
	close(requests)

	for req := range requests {
		<-limiter // 等待令牌
		fmt.Printf("Request %d at %v\n", req, time.Now().Format("15:04:05.000"))
	}
}

// Example17_BurstLimiter 演示突发限制
func Example17_BurstLimiter() {
	fmt.Println("\n=== Example 17: Burst Limiter ===")

	// 允许突发 3 个请求
	burstyLimiter := make(chan time.Time, 3)
	for i := 0; i < 3; i++ {
		burstyLimiter <- time.Now()
	}

	// 每 200ms 补充一个令牌
	go func() {
		for t := range time.Tick(200 * time.Millisecond) {
			burstyLimiter <- t
		}
	}()

	// 发送 10 个请求
	requests := make(chan int, 10)
	for i := 1; i <= 10; i++ {
		requests <- i
	}
	close(requests)

	for req := range requests {
		<-burstyLimiter
		fmt.Printf("Request %d at %v\n", req, time.Now().Format("15:04:05.000"))
	}
}

// Example18_ErrorHandling 演示通过 channel 传递错误
func Example18_ErrorHandling() {
	fmt.Println("\n=== Example 18: Error Handling ===")

	type Result struct {
		Value int
		Err   error
	}

	process := func(id int) Result {
		if id%2 == 0 {
			return Result{Err: fmt.Errorf("error processing %d", id)}
		}
		return Result{Value: id * 2}
	}

	// 处理任务
	results := make(chan Result)
	go func() {
		defer close(results)
		for i := 0; i < 5; i++ {
			results <- process(i)
		}
	}()

	// 收集结果和错误
	for result := range results {
		if result.Err != nil {
			fmt.Printf("Error: %v\n", result.Err)
		} else {
			fmt.Printf("Success: %d\n", result.Value)
		}
	}
}

// Example19_HeartbeatPattern 演示心跳模式
func Example19_HeartbeatPattern() {
	fmt.Println("\n=== Example 19: Heartbeat Pattern ===")

	doWork := func(done <-chan struct{}) (<-chan int, <-chan time.Time) {
		heartbeat := make(chan time.Time)
		results := make(chan int)

		go func() {
			defer close(heartbeat)
			defer close(results)

			pulse := time.Tick(500 * time.Millisecond)
			workGen := time.Tick(2 * time.Second)

			for {
				select {
				case <-done:
					return
				case <-pulse:
					select {
					case heartbeat <- time.Now():
					default:
					}
				case <-workGen:
					results <- 42
				}
			}
		}()

		return results, heartbeat
	}

	done := make(chan struct{})
	time.AfterFunc(5*time.Second, func() { close(done) })

	results, heartbeat := doWork(done)

	for {
		select {
		case _, ok := <-results:
			if !ok {
				return
			}
			fmt.Println("Result received")
		case <-heartbeat:
			fmt.Println("💓 Heartbeat")
		}
	}
}

// Example20_QueueChannels 演示使用 channel 实现队列
func Example20_QueueChannels() {
	fmt.Println("\n=== Example 20: Queue with Channels ===")

	type Queue struct {
		items chan int
	}

	q := Queue{items: make(chan int, 10)}

	// 入队
	go func() {
		for i := 0; i < 5; i++ {
			q.items <- i
			fmt.Printf("Enqueued: %d\n", i)
		}
	}()

	// 出队
	time.Sleep(100 * time.Millisecond)
	for i := 0; i < 5; i++ {
		value := <-q.items
		fmt.Printf("Dequeued: %d\n", value)
	}
}

// RunAdvancedExamples 运行所有高级示例
func RunAdvancedExamples() {
	Example11_FanOut()
	Example12_FanIn()
	Example13_OrDone()
	Example14_Bridge()
	Example15_Tee()
	Example16_RateLimiter()
	Example17_BurstLimiter()
	Example18_ErrorHandling()
	Example19_HeartbeatPattern()
	Example20_QueueChannels()
}
