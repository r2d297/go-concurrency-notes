# 04-advanced - 高级并发主题

## 概述

本目录涵盖高级并发编程技术和实用工具，用于构建生产级并发应用。

## 学习顺序

### 1. context/ - Context 深入
掌握 Go 的上下文管理
- Context 的四种类型
- 传递请求范围的值
- 取消传播
- 超时和截止时间
- 最佳实践和反模式

**关键主题：**
- `context.Background()` vs `context.TODO()`
- `WithCancel`, `WithTimeout`, `WithDeadline`, `WithValue`
- Context 在 HTTP 服务中的应用
- 避免 context.Value 的滥用

### 2. rate-limiting/ - 速率限制
学习控制并发请求速率
- Token Bucket 算法
- Leaky Bucket 算法
- time/rate 包的使用
- 分布式速率限制
- 动态速率调整

**应用场景：**
- API 限流
- 资源保护
- 防止服务过载
- 公平性保证

### 3. semaphore/ - 信号量
学习限制并发数量
- golang.org/x/sync/semaphore
- 自实现信号量
- 带权重的信号量
- 与 context 的集成

**应用场景：**
- 限制并发 goroutine 数量
- 资源池管理
- 数据库连接限制
- 并发下载控制

### 4. concurrent-ds/ - 并发安全数据结构
学习构建和使用并发安全的数据结构
- sync.Map
- 并发安全的队列
- 并发安全的栈
- Lock-free 数据结构
- 分片锁技术

**数据结构：**
- Concurrent Map
- Concurrent Queue（MPMC, SPSC, MPSC）
- Concurrent Set
- Concurrent Ring Buffer

## 学习目标

完成本章后，你应该能够：

1. 熟练使用 Context 管理请求生命周期
2. 实现各种速率限制策略
3. 使用信号量控制并发度
4. 设计和实现并发安全的数据结构
5. 识别和解决复杂的并发问题
6. 进行性能优化和调优

## 关键原则

### Context 使用原则：
1. Context 应该作为第一个参数传递
2. 不要存储 Context 在结构体中
3. 使用 context.Value 传递请求范围的数据
4. 不要传递 nil context

### 速率限制原则：
1. 选择合适的算法
2. 考虑突发流量
3. 提供清晰的错误信息
4. 监控和调整限流策略

### 并发数据结构原则：
1. 优先使用标准库
2. 理解性能权衡
3. 避免过早优化
4. 进行充分的测试

## 性能考虑

### Sync.Map vs Regular Map + Mutex

```
Sync.Map 适用于：
- 读多写少
- 键的集合相对稳定
- 多个 goroutine 读取不同的键

Regular Map + Mutex 适用于：
- 键的集合频繁变化
- 需要原子性的复合操作
```

### 速率限制的开销

```
- Token bucket: O(1) 时间复杂度，低开销
- Leaky bucket: O(1) 时间复杂度，中等开销
- 分布式限流: 需要网络调用，高开销
```

## 实践项目

### 项目 1: HTTP 请求限流器
实现一个中间件，限制 API 请求速率
- 支持多种限流算法
- 支持不同用户不同限流策略
- 提供限流统计信息

### 项目 2: 并发任务执行器
实现一个支持并发度控制的任务执行器
- 使用 semaphore 控制并发数
- 使用 context 支持取消
- 提供进度报告

### 项目 3: 缓存系统
实现一个并发安全的缓存系统
- LRU 淘汰策略
- TTL 支持
- 分片减少锁竞争
- 性能统计

### 项目 4: 工作队列
实现一个高性能的工作队列
- 支持优先级
- 支持延迟任务
- 持久化支持
- 监控和可观测性

## 调试和分析

### Context 调试
```go
// 添加调试信息
ctx = context.WithValue(ctx, "request_id", generateID())

// 检查 context 是否被取消
select {
case <-ctx.Done():
    fmt.Printf("Context cancelled: %v\n", ctx.Err())
default:
    // 继续执行
}
```

### 性能分析
```bash
# 基准测试
go test -bench=. -benchmem

# CPU 分析
go test -bench=. -cpuprofile=cpu.prof
go tool pprof cpu.prof

# 内存分析
go test -bench=. -memprofile=mem.prof
go tool pprof mem.prof

# 阻塞分析
go test -bench=. -blockprofile=block.prof
go tool pprof block.prof
```

## 常见陷阱

1. **Context Value 滥用**
   - 不要用于传递可选参数
   - 不要用于传递大量数据

2. **速率限制绕过**
   - 注意分布式环境下的一致性
   - 防止时钟偏移问题

3. **并发数据结构的误用**
   - sync.Map 不是万能的
   - 理解读写模式再选择

4. **信号量死锁**
   - 注意获取顺序
   - 确保总是释放

## 参考资源

### 官方文档
- [context Package](https://pkg.go.dev/context)
- [x/sync/semaphore](https://pkg.go.dev/golang.org/x/sync/semaphore)
- [x/time/rate](https://pkg.go.dev/golang.org/x/time/rate)

### 博客文章
- [Go Concurrency Patterns: Context](https://go.dev/blog/context)
- [Using contexts to avoid leaking goroutines](https://go.dev/blog/context-and-structs)

### 书籍
- "Concurrency in Go" - Katherine Cox-Buday
- "Go in Practice" - Matt Butcher & Matt Farina

## 下一步

掌握这些高级主题后，通过 `05-real-world/` 中的实战项目巩固知识。
