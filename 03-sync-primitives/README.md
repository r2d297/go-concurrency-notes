# 03-sync-primitives - 同步原语

## 概述

本目录介绍 Go 标准库提供的同步原语，以及自定义实现的底层同步机制。

## 学习顺序

### 1. mutex/ - Mutex 和 RWMutex
学习互斥锁的使用
- sync.Mutex 基础
- sync.RWMutex 读写锁
- 锁的粒度控制
- 死锁检测和避免
- 性能考虑

### 2. spinlock/ - 自旋锁 ⭐️
学习自旋锁的实现和原理
- TAS 和 TTAS 实现
- 带退避的自旋锁
- Ticket Lock（公平锁）
- MCS Lock（可扩展锁）
- 与 Mutex 的性能对比
- CPU 缓存影响分析

### 3. atomic/ - 原子操作
学习无锁编程的基础
- atomic.Value
- CAS 操作
- 原子计数器
- 无锁数据结构
- 内存顺序

### 4. once/ - sync.Once
学习一次性初始化
- 单例模式
- 延迟初始化
- 内部实现原理

### 5. cond/ - sync.Cond
学习条件变量
- 等待和通知
- 广播
- 与 Mutex 的配合
- 使用场景

## 何时使用什么？

### 使用 Channel 当：
- 需要在 goroutine 之间传递数据
- 需要分发工作
- 需要聚合结果

### 使用 Mutex 当：
- 保护共享状态
- 临界区较短
- 不需要传递数据

### 使用 RWMutex 当：
- 读操作远多于写操作
- 读操作耗时较长
- 需要并发读

### 使用 Atomic 当：
- 操作非常简单（计数、标志）
- 需要最高性能
- 不需要保护复杂的不变量

### 使用 Spinlock 当：
- 临界区极短（< 100 纳秒）
- 已通过基准测试证明比 Mutex 更好
- **几乎从不在应用层使用**

## 学习目标

完成本章后，你应该能够：

1. 选择合适的同步原语
2. 理解各种锁的实现原理
3. 避免死锁和竞态条件
4. 进行性能分析和优化
5. 实现自定义的同步机制

## 性能考虑

### 锁的开销（从低到高）：

1. 无竞争的 atomic 操作: ~1-5 ns
2. 无竞争的 Mutex: ~20-50 ns
3. 有竞争的 Mutex: ~100-1000 ns
4. Channel 操作: ~50-200 ns

**注意**：这些数字仅供参考，实际性能取决于很多因素。

## 常见陷阱

1. **复制锁**: `Mutex` 不能被复制
2. **忘记解锁**: 使用 `defer` 确保解锁
3. **死锁**: 注意锁的获取顺序
4. **优先级反转**: 低优先级 goroutine 持有锁
5. **过度使用锁**: 考虑是否真的需要锁

## 调试工具

```bash
# 竞态检测
go test -race

# 死锁检测
go run -race main.go

# CPU 性能分析
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof
```

## 实践项目

1. 实现一个线程安全的 LRU 缓存
2. 构建一个读写锁保护的配置管理器
3. 实现一个无锁的环形缓冲区
4. 创建一个带超时的锁

## 参考资源

- [sync Package Documentation](https://pkg.go.dev/sync)
- [sync/atomic Package](https://pkg.go.dev/sync/atomic)
- [The Go Memory Model](https://go.dev/ref/mem)
- "The Art of Multiprocessor Programming" - Maurice Herlihy

## 下一步

掌握同步原语后，继续学习 `04-advanced/` 中的高级主题。
