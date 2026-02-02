# Channels 学习笔记

## 个人学习记录

### 日期：[填写你的学习日期]

---

## 核心概念总结

### Channel 的本质

**Channel 是一个类型安全的管道**
- 用于在 goroutine 之间传递数据
- First-class citizen（一等公民）
- 内置 goroutine 同步机制

### 关键特性

```
特性                说明
-------------------------------------------
类型安全            编译时检查
阻塞语义            自动同步
FIFO 顺序           先进先出
关闭通知            可以通知所有接收者
单向限制            可以限制为只读或只写
```

---

## 无缓冲 vs 有缓冲

### 无缓冲 Channel

```go
ch := make(chan int) // 容量为 0
```

**行为：**
- 发送阻塞，直到接收
- 接收阻塞，直到发送
- 强同步保证
- "握手"通信

**使用场景：**
✅ 需要确保接收者准备好
✅ 同步信号
✅ 控制流程
❌ 高吞吐量场景（阻塞开销）

### 有缓冲 Channel

```go
ch := make(chan int, 10) // 容量为 10
```

**行为：**
- 未满时发送不阻塞
- 非空时接收不阻塞
- 解耦发送和接收
- 异步通信

**使用场景：**
✅ 批量处理
✅ 限流/信号量
✅ 工作队列
✅ 解耦生产者和消费者
❌ 需要立即确认

### 缓冲区大小选择

```go
// 根据场景选择
make(chan T)           // 同步，确保接收者准备好
make(chan T, 1)        // 解耦单次发送/接收
make(chan T, N)        // N = 预期并发度
make(chan T, len(items)) // 缓冲所有元素
```

---

## Channel 操作速查表

| 操作 | Nil Channel | 已关闭 | 未关闭 |
|------|------------|--------|--------|
| 发送 | 永远阻塞 | panic | 阻塞或成功 |
| 接收 | 永远阻塞 | 返回零值 | 阻塞或成功 |
| 关闭 | panic | panic | 成功 |

### 关闭规则（重要！）

✅ **可以做：**
- 发送者关闭 channel
- 从已关闭的 channel 接收（得到零值）
- 关闭后使用 range 遍历完剩余值

❌ **不能做：**
- 向已关闭的 channel 发送（panic）
- 重复关闭 channel（panic）
- 接收者关闭 channel（可能导致 panic）
- 关闭 nil channel（panic）

---

## 常见模式深入

### 1. Done Channel (退出信号)

```go
// 最常用的模式
done := make(chan struct{})

// 通知方式
close(done) // 通知所有等待者

// 检查方式
select {
case <-done:
    return
default:
    // 继续工作
}
```

**为什么用 `struct{}`？**
- 零内存开销
- 语义明确（只用于信号，不传递数据）

### 2. Pipeline (管道)

```go
// 模式：生成器 → 处理器 → 消费者
gen() → transform() → consume()

// 每个阶段：
// - 接收上游数据
// - 处理
// - 发送到下游
// - defer close(out)
```

**优点：**
- 模块化
- 可组合
- 易于理解和测试

### 3. Fan-out/Fan-in

```go
// Fan-out: 1 → N
input → worker1
      → worker2
      → worker3

// Fan-in: N → 1
worker1 →
worker2 → output
worker3 →
```

**使用场景：**
- 并行处理
- 负载分担
- 结果聚合

### 4. Or-Done Channel

```go
// 包装 channel，自动处理取消
for v := range orDone(done, ch) {
    // 使用 v
}
```

**好处：**
- 统一取消处理
- 减少重复代码
- 更清晰的业务逻辑

### 5. 信号量模式

```go
sem := make(chan struct{}, maxConcurrent)

// 使用模式
sem <- struct{}{}      // 获取
defer func() { <-sem }() // 释放
```

**等价于：**
```go
import "golang.org/x/sync/semaphore"
sem := semaphore.NewWeighted(maxConcurrent)
```

---

## 性能考虑

### 操作成本

```
操作                     大约耗时
-----------------------------------
无缓冲 channel send/recv  ~50-100 ns
有缓冲 channel send/recv  ~30-50 ns
Mutex Lock/Unlock        ~20-30 ns
Atomic operation         ~1-5 ns
```

### 何时用 Channel vs Mutex？

**使用 Channel：**
- ✅ 传递数据所有权
- ✅ 分发任务
- ✅ 异步结果传递
- ✅ 协调 goroutine

**使用 Mutex：**
- ✅ 保护共享状态
- ✅ 短临界区
- ✅ 缓存访问
- ✅ 简单计数

### 优化技巧

1. **减少 channel 创建**
   ```go
   // 复用 channel，不要频繁创建
   ```

2. **选择合适的缓冲大小**
   ```go
   // 太小：频繁阻塞
   // 太大：内存浪费
   ```

3. **批量操作**
   ```go
   // 批量发送减少操作次数
   ```

---

## 常见错误和解决方案

### 错误 1: Goroutine 泄漏

```go
// ❌ 错误：永远阻塞
func leak() {
    ch := make(chan int)
    go func() {
        <-ch // 没有发送者
    }()
}

// ✅ 正确：提供退出机制
func noLeak() {
    ch := make(chan int)
    done := make(chan struct{})
    go func() {
        select {
        case <-ch:
        case <-done:
            return
        }
    }()
    defer close(done)
}
```

### 错误 2: 忘记关闭导致死锁

```go
// ❌ 错误
ch := make(chan int)
go func() {
    ch <- 1
    ch <- 2
    // 忘记 close(ch)
}()
for v := range ch { // 死锁
    fmt.Println(v)
}

// ✅ 正确
ch := make(chan int)
go func() {
    defer close(ch) // 使用 defer
    ch <- 1
    ch <- 2
}()
for v := range ch {
    fmt.Println(v)
}
```

### 错误 3: 接收者关闭 Channel

```go
// ❌ 错误：可能 panic
go func() {
    for i := 0; i < 10; i++ {
        ch <- i // 可能在 close 后执行
    }
}()

time.Sleep(100 * time.Millisecond)
close(ch) // 错误！发送者还在发送

// ✅ 正确：发送者关闭
go func() {
    defer close(ch)
    for i := 0; i < 10; i++ {
        ch <- i
    }
}()
```

---

## 高级技巧

### 1. 使用 Nil Channel 禁用 Select Case

```go
var ch1, ch2 chan int = make(chan int), make(chan int)

for {
    select {
    case v := <-ch1:
        fmt.Println(v)
        ch1 = nil // 禁用这个 case
    case v := <-ch2:
        fmt.Println(v)
    }
}
```

### 2. 超时模式

```go
// 单次超时
select {
case v := <-ch:
    // 处理
case <-time.After(time.Second):
    // 超时
}

// 重置超时
timeout := time.After(time.Second)
for {
    select {
    case v := <-ch:
        // 处理并重置
        timeout = time.After(time.Second)
    case <-timeout:
        return
    }
}
```

### 3. 心跳模式

```go
pulse := time.Tick(1 * time.Second)
for {
    select {
    case <-pulse:
        fmt.Println("❤️ Alive")
    case work := <-workCh:
        process(work)
    }
}
```

---

## 调试技巧

### 1. 检测 Channel 泄漏

```go
// 测试前后对比 goroutine 数量
before := runtime.NumGoroutine()
// ... 测试代码 ...
after := runtime.NumGoroutine()
if after > before {
    fmt.Printf("Leaked %d goroutines\n", after-before)
}
```

### 2. 可视化 Channel 状态

```go
fmt.Printf("len=%d, cap=%d\n", len(ch), cap(ch))
```

### 3. 使用 defer close

```go
// 总是使用 defer 关闭
func producer(out chan<- int) {
    defer close(out)
    // 即使 panic 也会关闭
}
```

---

## 实战模式总结

### 最常用的 5 个模式

1. **Done Channel** - 优雅退出
2. **Pipeline** - 数据处理流
3. **Fan-out/Fan-in** - 并行处理
4. **Timeout** - 防止无限等待
5. **Semaphore** - 限制并发

### 设计清单

设计并发程序时问自己：

- [ ] 谁创建 channel？
- [ ] 谁关闭 channel？
- [ ] 缓冲区大小合适吗？
- [ ] 如何处理退出？
- [ ] 有没有泄漏风险？
- [ ] 错误如何传递？

---

## 个人总结

### 最重要的收获

1. Channel 是用于通信，不是共享内存
2. 发送者关闭 channel（黄金规则）
3. 使用 select 处理多个 channel

### 仍然困惑的地方

1.
2.

### 下一步学习

1. 深入学习 Select 语句
2. 实践更多并发模式
3. 学习 Context 包

---

## 参考资源

- [Go Blog - Pipelines](https://go.dev/blog/pipelines)
- [Go Blog - Context](https://go.dev/blog/context)
- "Concurrency in Go" by Katherine Cox-Buday

---

## 代码片段收藏

```go
// 在这里记录有用的代码片段




```
