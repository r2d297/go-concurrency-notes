# Spinlock 学习笔记

## 核心概念总结

### 什么时候使用自旋锁？

自旋锁的黄金法则：**只有当临界区执行时间远小于上下文切换时间时才使用自旋锁**

典型的上下文切换时间：1-10 微秒
因此临界区应该在纳秒级别（< 100 纳秒）

### 为什么 Go 中很少使用自旋锁？

1. **Go 调度器的影响**
   - Goroutine 比线程更轻量
   - Go 调度器可能在自旋期间抢占 goroutine
   - 这可能导致持有锁的 goroutine 被抢占，而其他 goroutine 在自旋等待

2. **sync.Mutex 已经很优秀**
   - Go 的 Mutex 实现了混合策略
   - 先自旋，然后切换到阻塞
   - 在大多数场景下表现优异

3. **内存模型**
   - 需要仔细使用 atomic 操作
   - 容易出错，难以调试

## 各种自旋锁实现对比

### 1. TAS (Test-and-Set)

**原理：**
```go
for !atomic.CompareAndSwapUint32(&lock, 0, 1) {
    // 自旋
}
```

**优点：**
- 实现简单
- 代码最少

**缺点：**
- 性能最差
- 每次自旋都执行 CAS，导致大量缓存一致性流量
- 在多核系统上会使所有核心的缓存失效

**性能特征：**
- 单核：还可以
- 多核低竞争：尚可
- 多核高竞争：很差

**何时使用：**
- 教学目的
- 实际上几乎不应该使用

### 2. TTAS (Test-and-Test-and-Set)

**原理：**
```go
for {
    if atomic.LoadUint32(&lock) == 0 {  // 第一次测试（读）
        if atomic.CompareAndSwapUint32(&lock, 0, 1) {  // 第二次测试并设置
            break
        }
    }
}
```

**优点：**
- 减少了缓存一致性流量
- Load 操作可以在本地缓存中完成
- 只有当锁看起来可用时才执行 CAS

**缺点：**
- 仍然在忙等待
- 在高竞争场景下性能仍然不理想

**性能改进：**
相比 TAS，在多核系统上提升约 2-5 倍

**何时使用：**
- 临界区极短（< 100 纳秒）
- 低到中等竞争
- 多核系统

### 3. TTAS with Yield

**原理：**
```go
for {
    if atomic.LoadUint32(&lock) == 0 {
        if atomic.CompareAndSwapUint32(&lock, 0, 1) {
            break
        }
    }
    runtime.Gosched()  // 让出 CPU
}
```

**优点：**
- 在 Go 中特别重要
- 避免饿死其他 goroutine
- 减少 CPU 浪费

**缺点：**
- Gosched() 有一定开销
- 可能增加延迟

**Go 语言最佳实践：**
在 Go 中，如果使用自旋锁，应该总是包含 Gosched()

### 4. Backoff Spinlock

**原理：**
```go
backoff := minBackoff
for {
    if CAS成功 {
        break
    }
    sleep(backoff)
    backoff *= 2  // 指数退避
}
```

**优点：**
- 自适应等待时间
- 减少高竞争时的 CPU 浪费
- 在各种负载下都有较好表现

**缺点：**
- 参数调优困难（minBackoff, maxBackoff）
- 可能增加延迟
- 失去了"自旋"锁的本质优势

**调优建议：**
- minBackoff: 1-10 纳秒
- maxBackoff: 1-10 微秒
- 需要根据实际工作负载测试

### 5. Ticket Lock

**原理：**
```go
myTicket := atomic.Add(&nextTicket, 1) - 1
for atomic.Load(&serving) != myTicket {
    // 等待
}
```

**优点：**
- FIFO 公平性保证
- 避免饥饿
- 预测性好

**缺点：**
- 性能不如 TTAS
- 每次解锁都会使所有等待者的缓存失效
- 不可扩展（N 个等待者 = N 次缓存失效）

**何时使用：**
- 需要严格公平性
- 等待者数量少
- 教学示例

### 6. MCS Lock

**原理：**
```
每个等待者在自己的本地节点上自旋
形成一个链表队列
```

**优点：**
- 高度可扩展
- 每个等待者在本地变量上自旋
- 最小化缓存一致性流量
- FIFO 公平性

**缺点：**
- 实现复杂
- 需要为每个 Lock 调用分配内存
- 解锁路径更长

**性能特征：**
- 低竞争：比简单自旋锁慢
- 高竞争：明显更好
- 高核心数：扩展性最好

**何时使用：**
- 高竞争场景
- 多核系统（8+ 核）
- 可以接受复杂性

### 7. Adaptive Lock

**原理：**
根据历史竞争情况动态调整策略

**优点：**
- 自适应不同负载
- 无需手动调优

**缺点：**
- 实现复杂
- 额外的状态维护开销

## 性能分析方法

### 1. 使用 Go Benchmark

```bash
# 运行所有基准测试
go test -bench=. -benchmem

# 比较不同实现
go test -bench=TASLock -benchtime=5s
go test -bench=TTASLock -benchtime=5s

# 生成 CPU profile
go test -bench=. -cpuprofile=cpu.prof
go tool pprof cpu.prof
```

### 2. 关键指标

- **ns/op**: 每次操作的纳秒数（越低越好）
- **B/op**: 每次操作的字节分配（应该为 0）
- **allocs/op**: 每次操作的内存分配次数（应该为 0）

### 3. 测试不同场景

```go
// 场景1: 低竞争（2 个 goroutine）
// 场景2: 中等竞争（4-8 个 goroutine）
// 场景3: 高竞争（16+ 个 goroutine）
// 场景4: 不同临界区大小（空、短、中、长）
```

## 实验结果（示例）

### 典型性能数据（仅供参考）

**低竞争（2 goroutines）：**
```
TAS Lock:        ~50 ns/op
TTAS Lock:       ~40 ns/op
Backoff Lock:    ~60 ns/op
Ticket Lock:     ~45 ns/op
sync.Mutex:      ~30 ns/op  ← 最快！
```

**高竞争（16 goroutines）：**
```
TAS Lock:        ~500 ns/op
TTAS Lock:       ~300 ns/op
Backoff Lock:    ~200 ns/op
Ticket Lock:     ~350 ns/op
MCS Lock:        ~250 ns/op
sync.Mutex:      ~150 ns/op  ← 仍然最快！
```

**结论：在 Go 中，sync.Mutex 几乎总是最佳选择！**

## CPU 缓存影响

### Cache Coherence（缓存一致性）

现代 CPU 使用缓存一致性协议（如 MESI）：

1. **Modified（已修改）**: 缓存行被修改，与内存不一致
2. **Exclusive（独占）**: 缓存行未修改，只存在于一个核心
3. **Shared（共享）**: 缓存行未修改，可能存在于多个核心
4. **Invalid（无效）**: 缓存行无效

### 自旋锁对缓存的影响

**TAS Lock 的问题：**
```
Core 0: CAS(&lock) → lock 缓存行变为 Modified
Core 1: CAS(&lock) → Core 0 的缓存失效
Core 2: CAS(&lock) → Core 0, 1 的缓存失效
...
结果：缓存一致性流量爆炸！
```

**TTAS Lock 的改进：**
```
Core 0: Load(&lock) → lock 缓存行变为 Shared（所有核心）
Core 1: Load(&lock) → 从本地缓存读取（快！）
Core 2: Load(&lock) → 从本地缓存读取（快！）
...
只有当 lock 被释放时才会有一次 CAS
```

**MCS Lock 的优势：**
```
每个核心在自己的节点上自旋
node1 只在 Core 0 的缓存中
node2 只在 Core 1 的缓存中
...
几乎没有缓存一致性流量！
```

## 常见错误和陷阱

### 1. 忘记 Unlock

```go
// 错误：如果 doWork() panic，锁不会被释放
lock.Lock()
doWork()
lock.Unlock()

// 正确：使用 defer
lock.Lock()
defer lock.Unlock()
doWork()
```

### 2. 递归锁定（重入）

```go
// 错误：死锁！
func recursive(n int) {
    lock.Lock()
    defer lock.Unlock()
    if n > 0 {
        recursive(n - 1)  // 尝试再次获取锁 → 死锁！
    }
}
```

### 3. 在 GOMAXPROCS=1 时使用

```go
// 危险：可能死锁
// 如果持有锁的 goroutine 被抢占，自旋的 goroutine 永远等待
```

### 4. 长时间持有锁

```go
// 错误：自旋锁不适合长临界区
lock.Lock()
time.Sleep(time.Second)  // 太长了！
lock.Unlock()

// 这种情况应该使用 sync.Mutex
```

### 5. 忘记对齐

```go
// 潜在的性能问题：false sharing
type BadStruct struct {
    lock1 TASLock  // 可能与 lock2 在同一缓存行
    lock2 TASLock
}

// 更好的做法：使用 padding
type GoodStruct struct {
    lock1 TASLock
    _pad  [64]byte  // 缓存行 padding
    lock2 TASLock
}
```

## 实践建议

### 何时使用 Spinlock

1. **几乎从不**在应用层代码中使用
2. 只在以下特殊情况考虑：
   - 构建其他并发原语
   - 极低延迟要求（微秒级）
   - 临界区确实极短（< 100 纳秒）
   - 已经通过基准测试证明比 Mutex 更好

### 优先使用 sync.Mutex

Go 的 `sync.Mutex` 实现了混合策略：
1. 先快速自旋（如果持有者正在运行）
2. 然后进入睡眠状态
3. 实现了饥饿模式防止尾部延迟

这使得 Mutex 在几乎所有场景下都是最佳选择。

### 学习价值

虽然实际中很少使用自旋锁，但学习它们有重要价值：

1. **理解底层原理**
   - CPU 缓存如何工作
   - 原子操作的代价
   - 并发编程的权衡

2. **构建直觉**
   - 何时使用何种同步原语
   - 性能分析和优化
   - 并发问题的调试

3. **面试准备**
   - 常见的技术面试话题
   - 展示对底层细节的理解

## 进阶主题

### 1. Memory Ordering

```go
// 需要理解 happens-before 关系
atomic.StoreUint32(&lock, 0)  // Release语义
atomic.LoadUint32(&lock)      // Acquire语义
atomic.CompareAndSwapUint32() // Full barrier
```

### 2. False Sharing

```go
// 两个独立的锁可能在同一缓存行
// 导致不必要的缓存失效
type Counter struct {
    lock1 uint32
    lock2 uint32  // 可能与 lock1 在同一个 64 字节缓存行
}
```

### 3. Lock-Free 数据结构

自旋锁是构建 lock-free 数据结构的基础
- 无锁队列
- 无锁栈
- 无锁哈希表

### 4. 混合锁策略

模仿 sync.Mutex 的实现：
```go
// 伪代码
func Lock() {
    // 1. 快速路径：尝试直接获取
    if CAS(lock, 0, 1) {
        return
    }

    // 2. 自旋几次
    for i := 0; i < spinCount; i++ {
        if CAS(lock, 0, 1) {
            return
        }
    }

    // 3. 进入慢路径：阻塞等待
    blockAndWait()
}
```

## 延伸阅读

1. **Go 源码**
   - `runtime/lock_*.go` - Go runtime 的锁实现
   - `sync/mutex.go` - sync.Mutex 源码

2. **论文**
   - "Algorithms for Scalable Synchronization" (Mellor-Crummey & Scott, 1991)
   - "The Performance of Spin Lock Alternatives for Shared-Memory Multiprocessors"

3. **博客文章**
   - Mechanical Sympathy: CPU Cache Effects
   - Go Memory Model

4. **工具**
   - `go test -race` - 竞态检测
   - `pprof` - 性能分析
   - `perf` - Linux 性能工具

## 总结

自旋锁是理解并发编程的优秀教学工具，但在 Go 的实际应用中很少使用。关键要点：

1. ✅ **学习自旋锁**以理解底层原理
2. ✅ **使用 sync.Mutex** 解决实际问题
3. ✅ **进行基准测试**验证性能假设
4. ✅ **理解权衡**：简单性 vs 性能 vs 正确性

记住：**过早优化是万恶之源。先让代码正确，再让它快速。**
