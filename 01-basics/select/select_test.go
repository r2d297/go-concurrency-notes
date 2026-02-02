package main

import (
	"context"
	"testing"
	"time"
)

// TestBasicSelect 测试基本 select
func TestBasicSelect(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 42

	select {
	case v := <-ch:
		if v != 42 {
			t.Errorf("Expected 42, got %d", v)
		}
	case <-time.After(time.Second):
		t.Fatal("Timeout")
	}
}

// TestDefaultCase 测试 default case
func TestDefaultCase(t *testing.T) {
	ch := make(chan int)

	select {
	case <-ch:
		t.Error("Should not receive from empty channel")
	default:
		// Expected
	}
}

// TestTimeout 测试超时
func TestTimeout(t *testing.T) {
	ch := make(chan int)

	select {
	case <-ch:
		t.Error("Should timeout")
	case <-time.After(100 * time.Millisecond):
		// Expected
	}
}

// TestMultipleChannels 测试多个 channel
func TestMultipleChannels(t *testing.T) {
	ch1 := make(chan int, 1)
	ch2 := make(chan int, 1)

	ch1 <- 1
	ch2 <- 2

	received := 0
	for i := 0; i < 2; i++ {
		select {
		case <-ch1:
			received++
		case <-ch2:
			received++
		}
	}

	if received != 2 {
		t.Errorf("Expected 2 receives, got %d", received)
	}
}

// TestNilChannel 测试 nil channel
func TestNilChannel(t *testing.T) {
	var nilCh chan int
	readyCh := make(chan int, 1)
	readyCh <- 42

	select {
	case <-nilCh:
		t.Error("Nil channel should never be ready")
	case v := <-readyCh:
		if v != 42 {
			t.Errorf("Expected 42, got %d", v)
		}
	}
}

// TestContextCancellation 测试 context 取消
func TestContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	ch := make(chan int)

	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	select {
	case <-ch:
		t.Error("Should be cancelled")
	case <-ctx.Done():
		// Expected
	}
}

// TestContextTimeout 测试 context 超时
func TestContextTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	ch := make(chan int)

	select {
	case <-ch:
		t.Error("Should timeout")
	case <-ctx.Done():
		if ctx.Err() != context.DeadlineExceeded {
			t.Errorf("Expected DeadlineExceeded, got %v", ctx.Err())
		}
	}
}

// TestNonBlockingSend 测试非阻塞发送
func TestNonBlockingSend(t *testing.T) {
	ch := make(chan int)

	// 非阻塞发送到空 channel
	sent := false
	select {
	case ch <- 42:
		sent = true
	default:
		sent = false
	}

	if sent {
		t.Error("Should not be able to send to empty unbuffered channel")
	}
}

// TestNonBlockingReceive 测试非阻塞接收
func TestNonBlockingReceive(t *testing.T) {
	ch := make(chan int)

	select {
	case <-ch:
		t.Error("Should not receive from empty channel")
	default:
		// Expected
	}
}

// TestSelectPriority 测试 select 不保证顺序
func TestSelectRandomness(t *testing.T) {
	ch1 := make(chan int, 1)
	ch2 := make(chan int, 1)

	// 两个都准备好
	ch1 <- 1
	ch2 <- 2

	// Select 应该随机选择（但我们无法可靠测试随机性）
	// 这里只测试能正常工作
	select {
	case <-ch1:
		// OK
	case <-ch2:
		// OK
	}
}

// BenchmarkSelect 基准测试 select
func BenchmarkSelect(b *testing.B) {
	ch := make(chan int, 1)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		select {
		case ch <- i:
		default:
		}
	}
}

// BenchmarkSelectMultipleChannels 多 channel 基准测试
func BenchmarkSelectMultipleChannels(b *testing.B) {
	ch1 := make(chan int, 1)
	ch2 := make(chan int, 1)
	ch3 := make(chan int, 1)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		select {
		case ch1 <- i:
		case ch2 <- i:
		case ch3 <- i:
		default:
		}
	}
}

// BenchmarkChannelDirect 直接 channel 操作基准测试
func BenchmarkChannelDirect(b *testing.B) {
	ch := make(chan int, b.N)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ch <- i
	}
}
