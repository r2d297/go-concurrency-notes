# Goroutines 学习笔记

## 个人学习记录

### 日期：[填写你的学习日期]

---

## 核心要点

### 1. Goroutine 的本质

- **轻量级**：初始栈只有 2KB，可以创建成千上万个
- **协作式调度**：由 Go 运行时管理，不是操作系统线程
- **自动扩容**：栈可以根据需要增长和收缩

### 2. 创建 Goroutine 的代价

```
操作                  开销
--------------------------------
创建 goroutine       ~2μs
创建 OS 线程         ~1ms  (500倍差距)
Goroutine 栈        2KB
OS 线程栈           1-2MB (500-1000倍差距)
```

### 3. 何时使用 Goroutine？

✅ **适合使用的场景：**
- I/O 密集型操作（网络请求、文件读写）
- 并发处理多个独立任务
- 异步事件处理
- 实现并发服务器

❌ **不适合的场景：**
- CPU 密集型小任务（上下文切换开销）
- 需要精确控制线程数量
- 需要线程本地存储

---

## 重要概念深入

### GPM 调度模型

```
G (Goroutine)
├── 用户创建的执行单元
├── 包含栈、寄存器等状态
└── 非常轻量级

P (Processor)
├── 逻辑处理器
├── 数量 = GOMAXPROCS
├── 维护本地运行队列
└── 包含调度器资源

M (Machine)
├── 操作系统线程
├── 执行 goroutine
└── 数量动态调整

关系：M 绑定 P，P 调度 G
```

### 调度时机详解

1. **主动让出**
   ```go
   runtime.Gosched() // 显式让出 CPU
   ```

2. **阻塞操作**
   ```go
   <-ch              // channel 操作
   time.Sleep()      // 睡眠
   mu.Lock()         // 等待锁
   ```

3. **系统调用**
   ```go
   syscall.Read()    // 阻塞系统调用时，P 会解绑
   ```

4. **抢占调度**
   - 运行超过 10ms 的 goroutine 会被抢占
   - Go 1.14+ 支持基于信号的抢占

---

## 常见模式总结

### 模式 1: 等待单个 Goroutine

```go
// 使用 channel
done := make(chan struct{})
go func() {
    // work
    close(done)
}()
<-done

// 使用 WaitGroup (推荐)
var wg sync.WaitGroup
wg.Add(1)
go func() {
    defer wg.Done()
    // work
}()
wg.Wait()
```

### 模式 2: 等待多个 Goroutine

```go
var wg sync.WaitGroup
for i := 0; i < n; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        // work
    }(i)
}
wg.Wait()
```

### 模式 3: Worker Pool

```go
jobs := make(chan Job, 100)
results := make(chan Result, 100)

// 启动 workers
for w := 0; w < numWorkers; w++ {
    go worker(jobs, results)
}

// 发送任务
for _, job := range allJobs {
    jobs <- job
}
close(jobs)

// 收集结果
for i := 0; i < len(allJobs); i++ {
    <-results
}
```

### 模式 4: 优雅关闭

```go
type Service struct {
    done chan struct{}
    wg   sync.WaitGroup
}

func (s *Service) Start() {
    s.wg.Add(1)
    go func() {
        defer s.wg.Done()
        for {
            select {
            case <-s.done:
                return
            default:
                // work
            }
        }
    }()
}

func (s *Service) Stop() {
    close(s.done)
    s.wg.Wait()
}
```

---

## 错误和陷阱

### 陷阱 1: 循环变量捕获

```go
// ❌ 错误
for i := 0; i < 5; i++ {
    go func() {
        fmt.Println(i) // 所有可能打印 5
    }()
}

// ✅ 正确方式 1
for i := 0; i < 5; i++ {
    go func(n int) {
        fmt.Println(n)
    }(i)
}

// ✅ 正确方式 2
for i := 0; i < 5; i++ {
    i := i // 创建新变量
    go func() {
        fmt.Println(i)
    }()
}
```

### 陷阱 2: Goroutine 泄漏

```go
// ❌ 泄漏示例
func leak() {
    ch := make(chan int)
    go func() {
        <-ch // 永远阻塞
    }()
} // 函数返回，但 goroutine 永远运行

// ✅ 正确：提供退出机制
func noLeak() {
    ch := make(chan int)
    done := make(chan struct{})

    go func() {
        select {
        case <-ch:
            // 处理
        case <-done:
            return
        }
    }()

    // 使用完后
    close(done)
}
```

### 陷阱 3: 忘记等待

```go
// ❌ 错误
func main() {
    for i := 0; i < 10; i++ {
        go fmt.Println(i)
    }
    // main 立即退出
}

// ✅ 正确
func main() {
    var wg sync.WaitGroup
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(n int) {
            defer wg.Done()
            fmt.Println(n)
        }(i)
    }
    wg.Wait()
}
```

---

## 性能优化技巧

### 1. 限制并发数量

```go
// 使用 buffered channel 作为信号量
sem := make(chan struct{}, maxConcurrent)

for _, item := range items {
    sem <- struct{}{} // 获取令牌
    go func(item Item) {
        defer func() { <-sem }() // 释放令牌
        process(item)
    }(item)
}

// 等待所有完成
for i := 0; i < maxConcurrent; i++ {
    sem <- struct{}{}
}
```

### 2. 批处理

```go
// 批量处理减少 goroutine 数量
batchSize := 100
for i := 0; i < len(items); i += batchSize {
    end := i + batchSize
    if end > len(items) {
        end = len(items)
    }
    batch := items[i:end]

    go processBatch(batch)
}
```

### 3. 复用 Goroutine (Worker Pool)

```go
// 避免频繁创建/销毁 goroutine
// 使用 worker pool 复用
```

---

## 调试技巧

### 1. 检测 Goroutine 泄漏

```go
func TestNoLeak(t *testing.T) {
    before := runtime.NumGoroutine()

    // 运行测试代码
    runTest()

    time.Sleep(100 * time.Millisecond)
    after := runtime.NumGoroutine()

    if after > before {
        t.Errorf("Leaked %d goroutines", after-before)
    }
}
```

### 2. 使用 pprof 分析

```go
import _ "net/http/pprof"

go http.ListenAndServe("localhost:6060", nil)

// 访问:
// http://localhost:6060/debug/pprof/goroutine
```

### 3. 设置 GOTRACEBACK

```bash
GOTRACEBACK=all go run main.go
```

### 4. 使用 -race 检测竞态

```bash
go run -race main.go
go test -race ./...
```

---

## GOMAXPROCS 调优

### 何时调整？

| 场景 | 建议值 |
|------|--------|
| CPU 密集型 | NumCPU() |
| I/O 密集型 | NumCPU() * 2 |
| 混合负载 | 测试确定 |
| 容器环境 | 根据限制调整 |

### 示例

```go
import "runtime"

func init() {
    // 方式 1: 代码设置
    runtime.GOMAXPROCS(runtime.NumCPU())

    // 方式 2: 环境变量
    // GOMAXPROCS=4 go run main.go
}
```

---

## 实验和练习

### 练习 1: 并发计算
实现一个并发的素数查找器

### 练习 2: 泄漏检测
编写一个会泄漏的程序，然后修复它

### 练习 3: Worker Pool
实现一个可配置的 worker pool

### 练习 4: 性能对比
对比不同 GOMAXPROCS 值的性能差异

---

## 性能基准参考

在我的机器上（填写你的配置）：

```
BenchmarkGoroutineCreation-8         xxxxx ns/op
BenchmarkChannelCommunication-8      xxxxx ns/op
BenchmarkAtomicIncrement-8           xxxxx ns/op
BenchmarkMutexIncrement-8            xxxxx ns/op
```

---

## 个人总结

### 最重要的收获

1.
2.
3.

### 仍然困惑的地方

1.
2.

### 下一步学习计划

1. 深入学习 Channels
2. 了解更多并发模式
3. 实践 worker pool

---

## 参考资源

- [Effective Go - Concurrency](https://go.dev/doc/effective_go#concurrency)
- [Go Scheduler Design](https://docs.google.com/document/d/1TTj4T2JO42uD5ID9e89oa0sLKhJYD0Y_kqxDv3I3XMw)
- [Analysis of the Go runtime scheduler](http://www.cs.columbia.edu/~aho/cs6998/reports/12-12-11_DeshpandeSponslerWeiss_GO.pdf)

---

## 代码片段收藏

```go
// 在这里记录有用的代码片段




```
