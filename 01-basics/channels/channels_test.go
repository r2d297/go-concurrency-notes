package main

import (
	"sync"
	"testing"
	"time"
)

// TestUnbufferedChannel 测试无缓冲 channel
func TestUnbufferedChannel(t *testing.T) {
	ch := make(chan int)

	go func() {
		ch <- 42
	}()

	value := <-ch
	if value != 42 {
		t.Errorf("Expected 42, got %d", value)
	}
}

// TestBufferedChannel 测试有缓冲 channel
func TestBufferedChannel(t *testing.T) {
	ch := make(chan int, 3)

	// 发送不应阻塞
	ch <- 1
	ch <- 2
	ch <- 3

	if len(ch) != 3 {
		t.Errorf("Expected length 3, got %d", len(ch))
	}

	if cap(ch) != 3 {
		t.Errorf("Expected capacity 3, got %d", cap(ch))
	}

	// 接收
	if <-ch != 1 || <-ch != 2 || <-ch != 3 {
		t.Error("Values don't match")
	}
}

// TestChannelClose 测试 channel 关闭
func TestChannelClose(t *testing.T) {
	ch := make(chan int, 2)

	ch <- 1
	ch <- 2
	close(ch)

	// 可以从已关闭的 channel 接收
	if v := <-ch; v != 1 {
		t.Errorf("Expected 1, got %d", v)
	}
	if v := <-ch; v != 2 {
		t.Errorf("Expected 2, got %d", v)
	}

	// 从已关闭且为空的 channel 接收
	value, ok := <-ch
	if ok {
		t.Error("Channel should be closed")
	}
	if value != 0 {
		t.Errorf("Expected zero value, got %d", value)
	}
}

// TestRangeOverChannel 测试 range 遍历 channel
func TestRangeOverChannel(t *testing.T) {
	ch := make(chan int)

	go func() {
		for i := 0; i < 5; i++ {
			ch <- i
		}
		close(ch)
	}()

	sum := 0
	for value := range ch {
		sum += value
	}

	expected := 0 + 1 + 2 + 3 + 4
	if sum != expected {
		t.Errorf("Expected sum %d, got %d", expected, sum)
	}
}

// TestDirectionalChannels 测试单向 channel
func TestDirectionalChannels(t *testing.T) {
	// 只能发送
	sendOnly := func(ch chan<- int) {
		ch <- 42
		close(ch)
	}

	// 只能接收
	receiveOnly := func(ch <-chan int) int {
		return <-ch
	}

	ch := make(chan int)
	go sendOnly(ch)
	value := receiveOnly(ch)

	if value != 42 {
		t.Errorf("Expected 42, got %d", value)
	}
}

// TestSelectOnChannels 测试 select 语句
func TestSelectOnChannels(t *testing.T) {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- 1
	}()

	go func() {
		time.Sleep(50 * time.Millisecond)
		ch2 <- 2
	}()

	select {
	case v := <-ch1:
		t.Errorf("Expected ch2 first, got ch1: %d", v)
	case v := <-ch2:
		if v != 2 {
			t.Errorf("Expected 2, got %d", v)
		}
	case <-time.After(time.Second):
		t.Error("Timeout")
	}
}

// TestNilChannel 测试 nil channel
func TestNilChannel(t *testing.T) {
	var ch chan int // nil channel

	select {
	case <-ch:
		t.Error("Nil channel should block forever")
	case <-time.After(100 * time.Millisecond):
		// Expected timeout
	}
}

// TestChannelAsSignal 测试 channel 作为信号
func TestChannelAsSignal(t *testing.T) {
	done := make(chan struct{})
	finished := false

	go func() {
		<-done
		finished = true
	}()

	close(done)
	time.Sleep(10 * time.Millisecond)

	if !finished {
		t.Error("Goroutine should have finished")
	}
}

// TestPipeline 测试 pipeline 模式
func TestPipeline(t *testing.T) {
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

	// Test pipeline
	expected := []int{1, 4, 9, 16, 25}
	i := 0
	for n := range square(generate(1, 2, 3, 4, 5)) {
		if n != expected[i] {
			t.Errorf("Expected %d, got %d", expected[i], n)
		}
		i++
	}
}

// TestFanOut 测试 fan-out 模式
func TestFanOut(t *testing.T) {
	jobs := make(chan int, 10)
	results := make(chan int, 10)

	// 生成任务
	go func() {
		for i := 0; i < 10; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	// 启动多个 worker
	var wg sync.WaitGroup
	for w := 0; w < 3; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				results <- job * 2
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	// 验证结果
	count := 0
	for range results {
		count++
	}

	if count != 10 {
		t.Errorf("Expected 10 results, got %d", count)
	}
}

// TestSemaphore 测试信号量模式
func TestSemaphore(t *testing.T) {
	const maxConcurrent = 3
	sem := make(chan struct{}, maxConcurrent)

	var running int
	var mu sync.Mutex
	var maxRunning int

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		sem <- struct{}{} // 获取令牌

		go func() {
			defer wg.Done()
			defer func() { <-sem }() // 释放令牌

			mu.Lock()
			running++
			if running > maxRunning {
				maxRunning = running
			}
			mu.Unlock()

			time.Sleep(10 * time.Millisecond)

			mu.Lock()
			running--
			mu.Unlock()
		}()
	}

	wg.Wait()

	if maxRunning > maxConcurrent {
		t.Errorf("Max concurrent exceeded: %d > %d", maxRunning, maxConcurrent)
	}
}

// TestTimeout 测试超时模式
func TestTimeout(t *testing.T) {
	ch := make(chan int)

	// 不发送任何东西

	select {
	case <-ch:
		t.Error("Should have timed out")
	case <-time.After(100 * time.Millisecond):
		// Expected
	}
}

// TestMerge 测试合并多个 channel
func TestMerge(t *testing.T) {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		ch1 <- 1
		ch1 <- 2
		close(ch1)
	}()

	go func() {
		ch2 <- 3
		ch2 <- 4
		close(ch2)
	}()

	merged := merge(ch1, ch2)

	count := 0
	sum := 0
	for v := range merged {
		count++
		sum += v
	}

	if count != 4 {
		t.Errorf("Expected 4 values, got %d", count)
	}
	if sum != 10 {
		t.Errorf("Expected sum 10, got %d", sum)
	}
}

// BenchmarkUnbufferedChannel 基准测试无缓冲 channel
func BenchmarkUnbufferedChannel(b *testing.B) {
	ch := make(chan int)

	go func() {
		for i := 0; i < b.N; i++ {
			<-ch
		}
	}()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ch <- i
	}
}

// BenchmarkBufferedChannel 基准测试有缓冲 channel
func BenchmarkBufferedChannel(b *testing.B) {
	ch := make(chan int, 100)

	go func() {
		for i := 0; i < b.N; i++ {
			<-ch
		}
	}()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ch <- i
	}
}

// BenchmarkSelect 基准测试 select
func BenchmarkSelect(b *testing.B) {
	ch := make(chan int)

	go func() {
		for i := 0; i < b.N; i++ {
			ch <- i
		}
	}()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		select {
		case <-ch:
		}
	}
}

// BenchmarkPipeline 基准测试 pipeline
func BenchmarkPipeline(b *testing.B) {
	generate := func() <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for i := 0; i < b.N; i++ {
				out <- i
			}
		}()
		return out
	}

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

	b.ResetTimer()
	for range square(generate()) {
	}
}
