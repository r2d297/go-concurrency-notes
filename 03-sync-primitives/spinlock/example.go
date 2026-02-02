package spinlock

import (
	"fmt"
	"sync"
	"time"
)

// Example1_BasicUsage 演示基本的自旋锁使用
func Example1_BasicUsage() {
	lock := NewTTASLock()
	counter := 0

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				lock.Lock()
				counter++
				fmt.Printf("Goroutine %d: counter = %d\n", id, counter)
				lock.Unlock()
			}
		}(i)
	}

	wg.Wait()
	fmt.Printf("Final counter: %d\n", counter)
}

// Example2_ComparingLocks 比较不同自旋锁的性能
func Example2_ComparingLocks() {
	iterations := 10000
	goroutines := 4

	// 测试 TAS Lock
	fmt.Println("Testing TAS Lock...")
	tasStart := time.Now()
	testLock(NewTASLock(), iterations, goroutines)
	fmt.Printf("TAS Lock took: %v\n", time.Since(tasStart))

	// 测试 TTAS Lock
	fmt.Println("\nTesting TTAS Lock...")
	ttasStart := time.Now()
	testLock(NewTTASLock(), iterations, goroutines)
	fmt.Printf("TTAS Lock took: %v\n", time.Since(ttasStart))

	// 测试 TTAS with Yield
	fmt.Println("\nTesting TTAS Yield Lock...")
	yieldStart := time.Now()
	testLock(NewTTASYieldLock(), iterations, goroutines)
	fmt.Printf("TTAS Yield Lock took: %v\n", time.Since(yieldStart))

	// 测试 Backoff Lock
	fmt.Println("\nTesting Backoff Lock...")
	backoffStart := time.Now()
	testLock(NewBackoffLock(time.Nanosecond, time.Microsecond), iterations, goroutines)
	fmt.Printf("Backoff Lock took: %v\n", time.Since(backoffStart))

	// 测试 Ticket Lock
	fmt.Println("\nTesting Ticket Lock...")
	ticketStart := time.Now()
	testLock(NewTicketLock(), iterations, goroutines)
	fmt.Printf("Ticket Lock took: %v\n", time.Since(ticketStart))
}

// testLock 是一个辅助函数，用于测试锁的性能
func testLock(lock Spinlock, iterations, goroutines int) {
	counter := 0
	var wg sync.WaitGroup

	for i := 0; i < goroutines; i++ {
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
	if counter != iterations*goroutines {
		fmt.Printf("ERROR: Expected %d, got %d\n", iterations*goroutines, counter)
	}
}

// Example3_TicketLockFairness 演示 Ticket Lock 的公平性
func Example3_TicketLockFairness() {
	lock := NewTicketLock()
	acquisitions := make([]int, 5)
	var mu sync.Mutex // 用于保护 acquisitions 数组

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				lock.Lock()
				mu.Lock()
				acquisitions[id]++
				mu.Unlock()
				lock.Unlock()
			}
		}(i)
	}

	wg.Wait()

	fmt.Println("Ticket Lock - Lock acquisitions per goroutine:")
	for i, count := range acquisitions {
		fmt.Printf("Goroutine %d: %d times\n", i, count)
	}
	fmt.Println("Notice how the distribution is relatively fair")
}

// Example4_AdaptiveLock 演示自适应锁如何响应竞争
func Example4_AdaptiveLock() {
	lock := NewAdaptiveLock(50)
	counter := 0

	// 低竞争阶段
	fmt.Println("Phase 1: Low contention (2 goroutines)")
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				lock.Lock()
				counter++
				lock.Unlock()
			}
		}()
	}
	wg.Wait()
	fmt.Printf("Contention count: %d\n", lock.ContentionCount())

	// 高竞争阶段
	fmt.Println("\nPhase 2: High contention (10 goroutines)")
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				lock.Lock()
				counter++
				lock.Unlock()
			}
		}()
	}
	wg.Wait()
	fmt.Printf("Contention count: %d\n", lock.ContentionCount())
	fmt.Printf("Final counter: %d\n", counter)
}

// Example5_DangerOfSpinlocks 演示自旋锁的危险性
func Example5_DangerOfSpinlocks() {
	fmt.Println("WARNING: This example demonstrates dangerous spinlock behavior")
	fmt.Println("It may hang if GOMAXPROCS=1")

	// 这个例子展示了为什么在某些情况下自旋锁可能导致问题
	lock := NewTASLock()

	// 如果 GOMAXPROCS=1，这可能会挂起
	// 因为持有锁的 goroutine 可能被抢占，而自旋的 goroutine 永远等待
	done := make(chan bool)

	go func() {
		lock.Lock()
		fmt.Println("Goroutine 1: Acquired lock")
		time.Sleep(100 * time.Millisecond) // 模拟长时间持有锁
		fmt.Println("Goroutine 1: Releasing lock")
		lock.Unlock()
		done <- true
	}()

	// 等一小会儿确保第一个 goroutine 获取了锁
	time.Sleep(10 * time.Millisecond)

	go func() {
		fmt.Println("Goroutine 2: Trying to acquire lock...")
		lock.Lock()
		fmt.Println("Goroutine 2: Acquired lock")
		lock.Unlock()
		done <- true
	}()

	// 等待完成
	<-done
	<-done
	fmt.Println("Example completed successfully")
}

// Example6_WorkloadComparison 比较不同工作负载下的性能
func Example6_WorkloadComparison() {
	iterations := 5000
	goroutines := 4

	// 测试场景1: 空临界区（最短）
	fmt.Println("Scenario 1: Empty critical section")
	testWorkload(NewTTASLock(), iterations, goroutines, 0)

	// 测试场景2: 短临界区
	fmt.Println("\nScenario 2: Short critical section (10 ops)")
	testWorkload(NewTTASLock(), iterations, goroutines, 10)

	// 测试场景3: 中等临界区
	fmt.Println("\nScenario 3: Medium critical section (100 ops)")
	testWorkload(NewTTASLock(), iterations, goroutines, 100)

	// 测试场景4: 长临界区
	fmt.Println("\nScenario 4: Long critical section (1000 ops)")
	testWorkload(NewTTASLock(), iterations, goroutines, 1000)
}

func testWorkload(lock Spinlock, iterations, goroutines, workSize int) {
	counter := 0
	var wg sync.WaitGroup

	start := time.Now()
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				lock.Lock()
				// 模拟临界区工作
				sum := 0
				for k := 0; k < workSize; k++ {
					sum += k
				}
				counter += sum
				lock.Unlock()
			}
		}()
	}

	wg.Wait()
	elapsed := time.Since(start)
	fmt.Printf("Completed in %v (counter=%d)\n", elapsed, counter)
}

// Example7_CorrectUsagePattern 展示正确的使用模式
func Example7_CorrectUsagePattern() {
	lock := NewTTASLock()

	// 最佳实践：使用 defer 确保锁总是被释放
	safeIncrement := func(counter *int) {
		lock.Lock()
		defer lock.Unlock() // 确保即使 panic 也会释放锁

		*counter++
		// 其他可能 panic 的代码...
	}

	counter := 0
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			safeIncrement(&counter)
		}()
	}

	wg.Wait()
	fmt.Printf("Final counter: %d\n", counter)
	fmt.Println("All locks were properly released!")
}
