package spinlock

import (
	"sync"
	"testing"
	"time"
)

// TestTASLock_Correctness 测试 TAS Lock 的正确性
func TestTASLock_Correctness(t *testing.T) {
	lock := NewTASLock()
	testLockCorrectness(t, lock, "TASLock")
}

// TestTTASLock_Correctness 测试 TTAS Lock 的正确性
func TestTTASLock_Correctness(t *testing.T) {
	lock := NewTTASLock()
	testLockCorrectness(t, lock, "TTASLock")
}

// TestTTASYieldLock_Correctness 测试 TTAS Yield Lock 的正确性
func TestTTASYieldLock_Correctness(t *testing.T) {
	lock := NewTTASYieldLock()
	testLockCorrectness(t, lock, "TTASYieldLock")
}

// TestBackoffLock_Correctness 测试 Backoff Lock 的正确性
func TestBackoffLock_Correctness(t *testing.T) {
	lock := NewBackoffLock(time.Nanosecond, time.Microsecond)
	testLockCorrectness(t, lock, "BackoffLock")
}

// TestTicketLock_Correctness 测试 Ticket Lock 的正确性
func TestTicketLock_Correctness(t *testing.T) {
	lock := NewTicketLock()
	testLockCorrectness(t, lock, "TicketLock")
}

// TestAdaptiveLock_Correctness 测试 Adaptive Lock 的正确性
func TestAdaptiveLock_Correctness(t *testing.T) {
	lock := NewAdaptiveLock(100)
	testLockCorrectness(t, lock, "AdaptiveLock")
}

// testLockCorrectness 通用的锁正确性测试函数
func testLockCorrectness(t *testing.T, lock Spinlock, name string) {
	const (
		numGoroutines = 100
		increments    = 1000
	)

	counter := 0
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				lock.Lock()
				counter++
				lock.Unlock()
			}
		}()
	}

	wg.Wait()

	expected := numGoroutines * increments
	if counter != expected {
		t.Errorf("%s: expected counter=%d, got %d", name, expected, counter)
	}
}

// TestLocks_MutualExclusion 测试互斥性
func TestLocks_MutualExclusion(t *testing.T) {
	tests := []struct {
		name string
		lock Spinlock
	}{
		{"TASLock", NewTASLock()},
		{"TTASLock", NewTTASLock()},
		{"TTASYieldLock", NewTTASYieldLock()},
		{"BackoffLock", NewBackoffLock(time.Nanosecond, time.Microsecond)},
		{"TicketLock", NewTicketLock()},
		{"AdaptiveLock", NewAdaptiveLock(100)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testMutualExclusion(t, tt.lock)
		})
	}
}

func testMutualExclusion(t *testing.T, lock Spinlock) {
	const numGoroutines = 10
	const iterations = 100

	inCriticalSection := 0
	maxConcurrent := 0
	var mu sync.Mutex // 用于保护 maxConcurrent 的更新

	var wg sync.WaitGroup
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				lock.Lock()

				// 进入临界区
				inCriticalSection++
				if inCriticalSection > 1 {
					t.Errorf("Mutual exclusion violated! %d goroutines in critical section", inCriticalSection)
				}

				// 更新最大并发数（用于调试）
				mu.Lock()
				if inCriticalSection > maxConcurrent {
					maxConcurrent = inCriticalSection
				}
				mu.Unlock()

				// 模拟一些工作
				time.Sleep(time.Microsecond)

				// 离开临界区
				inCriticalSection--

				lock.Unlock()
			}
		}()
	}

	wg.Wait()

	if inCriticalSection != 0 {
		t.Errorf("Critical section counter should be 0, got %d", inCriticalSection)
	}

	t.Logf("Max concurrent in critical section: %d (should be 1)", maxConcurrent)
}

// TestTicketLock_Fairness 测试 Ticket Lock 的公平性
func TestTicketLock_Fairness(t *testing.T) {
	lock := NewTicketLock()
	const numGoroutines = 5
	const iterations = 100

	acquisitions := make([]int, numGoroutines)
	var mu sync.Mutex

	var wg sync.WaitGroup
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				lock.Lock()
				mu.Lock()
				acquisitions[id]++
				mu.Unlock()
				lock.Unlock()
			}
		}(i)
	}

	wg.Wait()

	// 检查分布是否相对公平
	total := 0
	for _, count := range acquisitions {
		total += count
		t.Logf("Goroutine acquisitions: %d", count)
	}

	expected := numGoroutines * iterations
	if total != expected {
		t.Errorf("Total acquisitions: expected %d, got %d", expected, total)
	}

	// 检查标准差（公平性指标）
	mean := float64(total) / float64(numGoroutines)
	variance := 0.0
	for _, count := range acquisitions {
		diff := float64(count) - mean
		variance += diff * diff
	}
	variance /= float64(numGoroutines)
	stddev := variance

	// 对于公平锁，标准差应该很小
	// 理想情况下每个 goroutine 都是 100 次，标准差为 0
	// 我们允许一定的偏差
	maxStdDev := mean * 0.2 // 允许 20% 的偏差
	if stddev > maxStdDev {
		t.Logf("Warning: High standard deviation %.2f (mean=%.2f), may indicate unfairness", stddev, mean)
	} else {
		t.Logf("Good fairness: stddev=%.2f (mean=%.2f)", stddev, mean)
	}
}

// TestLocks_NoDeadlock 测试是否会发生死锁
func TestLocks_NoDeadlock(t *testing.T) {
	tests := []struct {
		name string
		lock Spinlock
	}{
		{"TASLock", NewTASLock()},
		{"TTASLock", NewTTASLock()},
		{"TTASYieldLock", NewTTASYieldLock()},
		{"BackoffLock", NewBackoffLock(time.Nanosecond, time.Microsecond)},
		{"TicketLock", NewTicketLock()},
		{"AdaptiveLock", NewAdaptiveLock(100)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testNoDeadlock(t, tt.lock)
		})
	}
}

func testNoDeadlock(t *testing.T, lock Spinlock) {
	done := make(chan bool, 1)

	go func() {
		const iterations = 100
		for i := 0; i < iterations; i++ {
			lock.Lock()
			lock.Unlock()
		}
		done <- true
	}()

	select {
	case <-done:
		// 成功完成
	case <-time.After(5 * time.Second):
		t.Fatal("Deadlock detected: lock operations did not complete in time")
	}
}

// TestLocks_StressTest 压力测试
func TestLocks_StressTest(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping stress test in short mode")
	}

	tests := []struct {
		name string
		lock Spinlock
	}{
		{"TASLock", NewTASLock()},
		{"TTASLock", NewTTASLock()},
		{"TTASYieldLock", NewTTASYieldLock()},
		{"BackoffLock", NewBackoffLock(time.Nanosecond, time.Microsecond)},
		{"TicketLock", NewTicketLock()},
		{"AdaptiveLock", NewAdaptiveLock(100)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testStress(t, tt.lock)
		})
	}
}

func testStress(t *testing.T, lock Spinlock) {
	const (
		numGoroutines = 50
		iterations    = 10000
	)

	counter := 0
	var wg sync.WaitGroup

	start := time.Now()

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				lock.Lock()
				counter++
				lock.Unlock()
			}
		}()
	}

	wg.Wait()
	elapsed := time.Since(start)

	expected := numGoroutines * iterations
	if counter != expected {
		t.Errorf("Expected counter=%d, got %d", expected, counter)
	}

	t.Logf("Stress test completed in %v (%d ops)", elapsed, expected)
}

// TestAdaptiveLock_Adaptation 测试自适应锁的自适应性
func TestAdaptiveLock_Adaptation(t *testing.T) {
	lock := NewAdaptiveLock(50)

	// 阶段 1: 低竞争
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				lock.Lock()
				lock.Unlock()
			}
		}()
	}
	wg.Wait()

	contentionLow := lock.ContentionCount()
	t.Logf("Low contention: %d contentions", contentionLow)

	// 阶段 2: 高竞争
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				lock.Lock()
				lock.Unlock()
			}
		}()
	}
	wg.Wait()

	contentionHigh := lock.ContentionCount()
	t.Logf("High contention: %d contentions", contentionHigh)

	// 高竞争时应该有更多的竞争计数
	if contentionHigh <= contentionLow {
		t.Errorf("Expected higher contention in high contention phase")
	}
}

// TestLocks_Concurrent 并发测试，同时测试多个锁
func TestLocks_Concurrent(t *testing.T) {
	locks := []Spinlock{
		NewTASLock(),
		NewTTASLock(),
		NewTTASYieldLock(),
		NewBackoffLock(time.Nanosecond, time.Microsecond),
		NewTicketLock(),
		NewAdaptiveLock(100),
	}

	var wg sync.WaitGroup
	for i, lock := range locks {
		wg.Add(1)
		go func(id int, l Spinlock) {
			defer wg.Done()
			counter := 0
			for j := 0; j < 1000; j++ {
				l.Lock()
				counter++
				l.Unlock()
			}
			if counter != 1000 {
				t.Errorf("Lock %d: expected 1000, got %d", id, counter)
			}
		}(i, lock)
	}

	wg.Wait()
}
