package spinlock

import (
	"sync"
	"testing"
	"time"
)

// 测试参数
const (
	numGoroutines = 10     // 并发 goroutine 数量
	opsPerGoroutine = 1000 // 每个 goroutine 的操作次数
)

// 共享计数器，用于测试锁的正确性
var counter int

// ===========================
// TAS Lock 基准测试
// ===========================

func BenchmarkTASLock(b *testing.B) {
	lock := NewTASLock()
	benchmarkLock(b, lock)
}

func BenchmarkTASLock_HighContention(b *testing.B) {
	lock := NewTASLock()
	benchmarkLockHighContention(b, lock)
}

// ===========================
// TTAS Lock 基准测试
// ===========================

func BenchmarkTTASLock(b *testing.B) {
	lock := NewTTASLock()
	benchmarkLock(b, lock)
}

func BenchmarkTTASLock_HighContention(b *testing.B) {
	lock := NewTTASLock()
	benchmarkLockHighContention(b, lock)
}

// ===========================
// TTAS with Yield 基准测试
// ===========================

func BenchmarkTTASYieldLock(b *testing.B) {
	lock := NewTTASYieldLock()
	benchmarkLock(b, lock)
}

func BenchmarkTTASYieldLock_HighContention(b *testing.B) {
	lock := NewTTASYieldLock()
	benchmarkLockHighContention(b, lock)
}

// ===========================
// Backoff Lock 基准测试
// ===========================

func BenchmarkBackoffLock(b *testing.B) {
	lock := NewBackoffLock(time.Nanosecond, time.Microsecond)
	benchmarkLock(b, lock)
}

func BenchmarkBackoffLock_HighContention(b *testing.B) {
	lock := NewBackoffLock(time.Nanosecond, time.Microsecond)
	benchmarkLockHighContention(b, lock)
}

// ===========================
// Ticket Lock 基准测试
// ===========================

func BenchmarkTicketLock(b *testing.B) {
	lock := NewTicketLock()
	benchmarkLock(b, lock)
}

func BenchmarkTicketLock_HighContention(b *testing.B) {
	lock := NewTicketLock()
	benchmarkLockHighContention(b, lock)
}

// ===========================
// Adaptive Lock 基准测试
// ===========================

func BenchmarkAdaptiveLock(b *testing.B) {
	lock := NewAdaptiveLock(100)
	benchmarkLock(b, lock)
}

func BenchmarkAdaptiveLock_HighContention(b *testing.B) {
	lock := NewAdaptiveLock(100)
	benchmarkLockHighContention(b, lock)
}

// ===========================
// sync.Mutex 基准测试（对照组）
// ===========================

type mutexLock struct {
	mu sync.Mutex
}

func (m *mutexLock) Lock()   { m.mu.Lock() }
func (m *mutexLock) Unlock() { m.mu.Unlock() }

func BenchmarkMutex(b *testing.B) {
	lock := &mutexLock{}
	benchmarkLock(b, lock)
}

func BenchmarkMutex_HighContention(b *testing.B) {
	lock := &mutexLock{}
	benchmarkLockHighContention(b, lock)
}

// ===========================
// 基准测试辅助函数
// ===========================

// benchmarkLock 测试低到中等竞争场景
func benchmarkLock(b *testing.B, lock Spinlock) {
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			lock.Lock()
			// 临界区：非常短的操作
			counter++
			lock.Unlock()
		}
	})
}

// benchmarkLockHighContention 测试高竞争场景
// 使用固定数量的 goroutine 竞争同一个锁
func benchmarkLockHighContention(b *testing.B, lock Spinlock) {
	b.ResetTimer()

	var wg sync.WaitGroup
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < b.N/numGoroutines; j++ {
				lock.Lock()
				counter++
				lock.Unlock()
			}
		}()
	}
	wg.Wait()
}

// ===========================
// 不同临界区大小的测试
// ===========================

// BenchmarkLocksWithWork 测试临界区有实际工作的情况
func BenchmarkTASLock_WithWork(b *testing.B) {
	lock := NewTASLock()
	benchmarkLockWithWork(b, lock, 100)
}

func BenchmarkTTASLock_WithWork(b *testing.B) {
	lock := NewTTASLock()
	benchmarkLockWithWork(b, lock, 100)
}

func BenchmarkBackoffLock_WithWork(b *testing.B) {
	lock := NewBackoffLock(time.Nanosecond, time.Microsecond)
	benchmarkLockWithWork(b, lock, 100)
}

func BenchmarkMutex_WithWork(b *testing.B) {
	lock := &mutexLock{}
	benchmarkLockWithWork(b, lock, 100)
}

// benchmarkLockWithWork 在临界区中执行一些计算
func benchmarkLockWithWork(b *testing.B, lock Spinlock, workSize int) {
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			lock.Lock()
			// 临界区：执行一些计算
			sum := 0
			for i := 0; i < workSize; i++ {
				sum += i
			}
			counter = sum
			lock.Unlock()
		}
	})
}

// ===========================
// 可扩展性测试
// ===========================

// BenchmarkScalability 测试不同 goroutine 数量下的性能
func BenchmarkTASLock_Scalability(b *testing.B) {
	for _, n := range []int{1, 2, 4, 8, 16, 32} {
		b.Run(b.Name()+"_"+string(rune(n))+"goroutines", func(b *testing.B) {
			lock := NewTASLock()
			benchmarkWithNGoroutines(b, lock, n)
		})
	}
}

func BenchmarkTTASLock_Scalability(b *testing.B) {
	for _, n := range []int{1, 2, 4, 8, 16, 32} {
		b.Run(b.Name()+"_"+string(rune(n))+"goroutines", func(b *testing.B) {
			lock := NewTTASLock()
			benchmarkWithNGoroutines(b, lock, n)
		})
	}
}

func BenchmarkMutex_Scalability(b *testing.B) {
	for _, n := range []int{1, 2, 4, 8, 16, 32} {
		b.Run(b.Name()+"_"+string(rune(n))+"goroutines", func(b *testing.B) {
			lock := &mutexLock{}
			benchmarkWithNGoroutines(b, lock, n)
		})
	}
}

func benchmarkWithNGoroutines(b *testing.B, lock Spinlock, n int) {
	b.ResetTimer()
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < b.N/n; j++ {
				lock.Lock()
				counter++
				lock.Unlock()
			}
		}()
	}
	wg.Wait()
}

// ===========================
// 内存分配测试
// ===========================

func BenchmarkTASLock_Allocs(b *testing.B) {
	lock := NewTASLock()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		lock.Lock()
		lock.Unlock()
	}
}

func BenchmarkTTASLock_Allocs(b *testing.B) {
	lock := NewTTASLock()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		lock.Lock()
		lock.Unlock()
	}
}

func BenchmarkMutex_Allocs(b *testing.B) {
	lock := &mutexLock{}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		lock.Lock()
		lock.Unlock()
	}
}
