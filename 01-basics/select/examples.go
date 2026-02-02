package main

import (
	"context"
	"fmt"
	"time"
)

// Example1_BasicSelect 基本的 select 用法
func Example1_BasicSelect() {
	fmt.Println("=== Example 1: Basic Select ===")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "from ch1"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "from ch2"
	}()

	select {
	case msg1 := <-ch1:
		fmt.Println(msg1)
	case msg2 := <-ch2:
		fmt.Println(msg2)
	}
}

// Example2_DefaultCase default case 示例
func Example2_DefaultCase() {
	fmt.Println("\n=== Example 2: Default Case ===")

	ch := make(chan int)

	select {
	case v := <-ch:
		fmt.Printf("Received: %d\n", v)
	default:
		fmt.Println("No value ready, using default")
	}
}

// Example3_Timeout 超时模式
func Example3_Timeout() {
	fmt.Println("\n=== Example 3: Timeout ===")

	ch := make(chan string)

	go func() {
		time.Sleep(2 * time.Second)
		ch <- "result"
	}()

	select {
	case result := <-ch:
		fmt.Println(result)
	case <-time.After(time.Second):
		fmt.Println("Timeout!")
	}
}

// Example4_MultipleChannels 处理多个 channel
func Example4_MultipleChannels() {
	fmt.Println("\n=== Example 4: Multiple Channels ===")

	ch1 := make(chan int)
	ch2 := make(chan string)
	ch3 := make(chan bool)

	go func() {
		ch1 <- 42
	}()

	go func() {
		ch2 <- "hello"
	}()

	go func() {
		ch3 <- true
	}()

	for i := 0; i < 3; i++ {
		select {
		case v := <-ch1:
			fmt.Printf("ch1: %d\n", v)
		case v := <-ch2:
			fmt.Printf("ch2: %s\n", v)
		case v := <-ch3:
			fmt.Printf("ch3: %v\n", v)
		}
	}
}

// Example5_DonePattern done 模式
func Example5_DonePattern() {
	fmt.Println("\n=== Example 5: Done Pattern ===")

	done := make(chan struct{})
	ch := make(chan int)

	go func() {
		for {
			select {
			case <-done:
				fmt.Println("Worker stopping")
				return
			case work := <-ch:
				fmt.Printf("Processing: %d\n", work)
			}
		}
	}()

	ch <- 1
	ch <- 2
	ch <- 3

	time.Sleep(100 * time.Millisecond)
	close(done)
	time.Sleep(100 * time.Millisecond)
}

// Example6_Ticker 定时器示例
func Example6_Ticker() {
	fmt.Println("\n=== Example 6: Ticker ===")

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	done := make(chan bool)

	go func() {
		time.Sleep(2 * time.Second)
		done <- true
	}()

	for {
		select {
		case t := <-ticker.C:
			fmt.Printf("Tick at %v\n", t.Format("15:04:05"))
		case <-done:
			fmt.Println("Done!")
			return
		}
	}
}

// Example7_NonBlockingSend 非阻塞发送
func Example7_NonBlockingSend() {
	fmt.Println("\n=== Example 7: Non-blocking Send ===")

	ch := make(chan int, 1)
	ch <- 1 // 填满缓冲区

	select {
	case ch <- 2:
		fmt.Println("Sent 2")
	default:
		fmt.Println("Channel is full, cannot send")
	}
}

// Example8_NilChannel nil channel 示例
func Example8_NilChannel() {
	fmt.Println("\n=== Example 8: Nil Channel ===")

	var ch1 chan int
	ch2 := make(chan int)

	go func() {
		ch2 <- 42
	}()

	select {
	case <-ch1:
		fmt.Println("ch1 (never happens)")
	case v := <-ch2:
		fmt.Printf("ch2: %d\n", v)
	}
}

// Example9_PrioritySelect 优先级 select
func Example9_PrioritySelect() {
	fmt.Println("\n=== Example 9: Priority Select ===")

	highPriority := make(chan int, 10)
	lowPriority := make(chan int, 10)

	// 填充两个队列
	for i := 0; i < 5; i++ {
		highPriority <- i
		lowPriority <- i + 100
	}

	for i := 0; i < 10; i++ {
		select {
		case v := <-highPriority:
			fmt.Printf("High: %d\n", v)
		default:
			select {
			case v := <-lowPriority:
				fmt.Printf("Low: %d\n", v)
			default:
				fmt.Println("Nothing to do")
			}
		}
	}
}

// Example10_ContextCancellation context 取消示例
func Example10_ContextCancellation() {
	fmt.Println("\n=== Example 10: Context Cancellation ===")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	ch := make(chan int)

	go func() {
		time.Sleep(2 * time.Second)
		ch <- 42
	}()

	select {
	case v := <-ch:
		fmt.Printf("Received: %d\n", v)
	case <-ctx.Done():
		fmt.Printf("Cancelled: %v\n", ctx.Err())
	}
}

func main() {
	Example1_BasicSelect()
	Example2_DefaultCase()
	Example3_Timeout()
	Example4_MultipleChannels()
	Example5_DonePattern()
	Example6_Ticker()
	Example7_NonBlockingSend()
	Example8_NilChannel()
	Example9_PrioritySelect()
	Example10_ContextCancellation()

	fmt.Println("\n=== All examples completed ===")
}
