package spinlock

import (
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"
)

// Spinlock 接口定义了所有自旋锁实现的通用方法
type Spinlock interface {
	Lock()
	Unlock()
}

// ===========================
// 1. TAS (Test-and-Set) Spinlock
// ===========================

// TASLock 是最简单的自旋锁实现
// 使用 atomic.CompareAndSwapUint32 不断尝试获取锁
type TASLock struct {
	state uint32 // 0: 未锁定, 1: 已锁定
}

func NewTASLock() *TASLock {
	return &TASLock{}
}

func (s *TASLock) Lock() {
	// 持续尝试将 state 从 0 设置为 1
	// 如果成功，说明获取到锁
	for !atomic.CompareAndSwapUint32(&s.state, 0, 1) {
		// 自旋：不断重试
		// 问题：高竞争时会产生大量的缓存一致性流量
	}
}

func (s *TASLock) Unlock() {
	// 释放锁：将 state 设置为 0
	atomic.StoreUint32(&s.state, 0)
}

// ===========================
// 2. TTAS (Test-and-Test-and-Set) Spinlock
// ===========================

// TTASLock 是 TAS 的优化版本
// 先测试（读取）锁的状态，只有当锁看起来可用时才尝试 CAS
type TTASLock struct {
	state uint32
}

func NewTTASLock() *TTASLock {
	return &TTASLock{}
}

func (s *TTASLock) Lock() {
	for {
		// 第一次测试：只读取，不修改
		// 这个操作可以在本地 CPU 缓存中完成，不会产生缓存一致性流量
		if atomic.LoadUint32(&s.state) == 0 {
			// 第二次测试并设置：尝试获取锁
			if atomic.CompareAndSwapUint32(&s.state, 0, 1) {
				return // 获取成功
			}
		}
		// 如果锁被占用，继续自旋
	}
}

func (s *TTASLock) Unlock() {
	atomic.StoreUint32(&s.state, 0)
}

// ===========================
// 3. TTAS with Yield - 带让步的 TTAS
// ===========================

// TTASYieldLock 在自旋时主动让出 CPU
// 使用 runtime.Gosched() 让调度器运行其他 goroutine
type TTASYieldLock struct {
	state uint32
}

func NewTTASYieldLock() *TTASYieldLock {
	return &TTASYieldLock{}
}

func (s *TTASYieldLock) Lock() {
	for {
		if atomic.LoadUint32(&s.state) == 0 {
			if atomic.CompareAndSwapUint32(&s.state, 0, 1) {
				return
			}
		}
		// 主动让出 CPU，让其他 goroutine 运行
		// 这在 Go 中很重要，可以避免饿死其他 goroutine
		runtime.Gosched()
	}
}

func (s *TTASYieldLock) Unlock() {
	atomic.StoreUint32(&s.state, 0)
}

// ===========================
// 4. Backoff Spinlock - 带退避的自旋锁
// ===========================

// BackoffLock 使用指数退避策略
// 每次获取失败后，等待时间翻倍，直到达到最大值
type BackoffLock struct {
	state      uint32
	minBackoff time.Duration
	maxBackoff time.Duration
}

func NewBackoffLock(minBackoff, maxBackoff time.Duration) *BackoffLock {
	if minBackoff <= 0 {
		minBackoff = time.Nanosecond
	}
	if maxBackoff < minBackoff {
		maxBackoff = minBackoff * 1024
	}
	return &BackoffLock{
		minBackoff: minBackoff,
		maxBackoff: maxBackoff,
	}
}

func (s *BackoffLock) Lock() {
	backoff := s.minBackoff
	for {
		if atomic.CompareAndSwapUint32(&s.state, 0, 1) {
			return
		}
		// 等待一段时间再重试
		time.Sleep(backoff)
		// 指数退避：等待时间翻倍
		backoff *= 2
		if backoff > s.maxBackoff {
			backoff = s.maxBackoff
		}
	}
}

func (s *BackoffLock) Unlock() {
	atomic.StoreUint32(&s.state, 0)
}

// ===========================
// 5. Ticket Lock - 公平的自旋锁
// ===========================

// TicketLock 实现了 FIFO 顺序的公平锁
// 类似于银行排队取号系统
type TicketLock struct {
	serving    uint32 // 当前服务的票号
	nextTicket uint32 // 下一个要分配的票号
}

func NewTicketLock() *TicketLock {
	return &TicketLock{}
}

func (s *TicketLock) Lock() {
	// 获取我的票号
	myTicket := atomic.AddUint32(&s.nextTicket, 1) - 1
	// 等待轮到我
	for atomic.LoadUint32(&s.serving) != myTicket {
		runtime.Gosched() // 让出 CPU
	}
}

func (s *TicketLock) Unlock() {
	// 服务下一个票号
	atomic.AddUint32(&s.serving, 1)
}

// ===========================
// 6. MCS Lock - 可扩展的队列锁
// ===========================

// MCSNode 是 MCS 锁的队列节点
// 每个等待的 goroutine 都有自己的节点
type MCSNode struct {
	next   *MCSNode
	locked uint32 // 0: 可以获取锁, 1: 需要等待
}

// MCSLock 是高度可扩展的自旋锁
// 每个等待者在自己的本地变量上自旋，减少缓存一致性流量
type MCSLock struct {
	tail *MCSNode // 队列尾部
}

func NewMCSLock() *MCSLock {
	return &MCSLock{}
}

// Lock 需要传入一个节点（调用者分配）
// 这样可以避免在锁内部分配内存
func (s *MCSLock) LockWithNode(node *MCSNode) {
	node.next = nil
	node.locked = 1 // 初始化为锁定状态

	// 将我的节点加入队列尾部
	prev := (*MCSNode)(atomic.SwapPointer(
		(*unsafe.Pointer)(unsafe.Pointer(&s.tail)),
		unsafe.Pointer(node),
	))

	if prev == nil {
		// 队列为空，直接获取锁
		node.locked = 0
		return
	}

	// 队列不为空，将我的节点链接到前一个节点
	atomic.StorePointer(
		(*unsafe.Pointer)(unsafe.Pointer(&prev.next)),
		unsafe.Pointer(node),
	)

	// 在自己的节点上自旋等待
	for atomic.LoadUint32(&node.locked) == 1 {
		runtime.Gosched()
	}
}

func (s *MCSLock) UnlockWithNode(node *MCSNode) {
	// 检查是否有后继节点
	next := (*MCSNode)(atomic.LoadPointer(
		(*unsafe.Pointer)(unsafe.Pointer(&node.next)),
	))

	if next == nil {
		// 尝试将 tail 设置为 nil
		if atomic.CompareAndSwapPointer(
			(*unsafe.Pointer)(unsafe.Pointer(&s.tail)),
			unsafe.Pointer(node),
			nil,
		) {
			// 成功，队列为空
			return
		}
		// 失败，说明有其他 goroutine 正在加入队列
		// 等待它完成链接
		for {
			next = (*MCSNode)(atomic.LoadPointer(
				(*unsafe.Pointer)(unsafe.Pointer(&node.next)),
			))
			if next != nil {
				break
			}
			runtime.Gosched()
		}
	}

	// 通知下一个节点可以获取锁了
	atomic.StoreUint32(&next.locked, 0)
}

// Lock 提供一个简化的接口（内部分配节点）
// 注意：这不是最优的，因为每次都要分配内存
func (s *MCSLock) Lock() {
	// 这个简化版本不推荐用于生产环境
	// 仅用于演示和测试
	panic("MCSLock.Lock(): use LockWithNode instead")
}

func (s *MCSLock) Unlock() {
	panic("MCSLock.Unlock(): use UnlockWithNode instead")
}

// ===========================
// 7. 适应性自旋锁 - Adaptive Spinlock
// ===========================

// AdaptiveLock 会根据竞争情况自适应调整策略
type AdaptiveLock struct {
	state         uint32
	spinCount     uint32 // 自旋次数计数
	maxSpins      uint32 // 最大自旋次数
	contentionCnt uint32 // 竞争计数
}

func NewAdaptiveLock(maxSpins uint32) *AdaptiveLock {
	if maxSpins == 0 {
		maxSpins = 100
	}
	return &AdaptiveLock{
		maxSpins: maxSpins,
	}
}

func (s *AdaptiveLock) Lock() {
	spins := uint32(0)
	backoff := time.Nanosecond

	for {
		// 尝试获取锁
		if atomic.CompareAndSwapUint32(&s.state, 0, 1) {
			// 成功获取，重置自旋计数
			atomic.StoreUint32(&s.spinCount, 0)
			return
		}

		// 增加竞争计数
		atomic.AddUint32(&s.contentionCnt, 1)

		// 根据历史竞争情况决定策略
		if spins < s.maxSpins {
			// 先快速自旋
			spins++
			runtime.Gosched()
		} else {
			// 自旋次数过多，开始退避
			time.Sleep(backoff)
			backoff *= 2
			if backoff > time.Millisecond {
				backoff = time.Millisecond
			}
		}
	}
}

func (s *AdaptiveLock) Unlock() {
	atomic.StoreUint32(&s.state, 0)
}

func (s *AdaptiveLock) ContentionCount() uint32 {
	return atomic.LoadUint32(&s.contentionCnt)
}
