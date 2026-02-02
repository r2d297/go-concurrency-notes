# 05-real-world - 实战项目

## 概述

本目录包含综合性的实战项目，将前面学到的并发知识应用到实际问题中。

## 项目列表

### 1. web-crawler/ - 并发网络爬虫
构建一个高性能的网络爬虫

**技术要点：**
- Worker pool 模式
- URL 去重（使用 sync.Map）
- 速率限制（避免被封禁）
- 优雅关闭
- 错误处理和重试

**功能特性：**
- 深度控制
- 并发度控制
- Robots.txt 遵守
- 结果持久化
- 进度监控

**学习目标：**
- 综合应用多种并发模式
- 处理网络 I/O 并发
- 实现健壮的错误处理

### 2. downloader/ - 并发下载器
实现一个支持断点续传的并发下载器

**技术要点：**
- 分片下载
- 并发写入文件
- Context 取消支持
- 进度报告
- 限流控制

**功能特性：**
- 多线程下载
- 断点续传
- 下载队列
- 速度统计
- 校验和验证

**学习目标：**
- 文件 I/O 并发控制
- 资源管理
- 状态同步

### 3. task-scheduler/ - 任务调度器
构建一个分布式任务调度系统

**技术要点：**
- 优先级队列
- Cron 表达式解析
- 定时任务执行
- 并发度控制
- 任务持久化

**功能特性：**
- 延迟任务
- 周期性任务
- 任务依赖
- 失败重试
- 监控和日志

**学习目标：**
- 复杂并发系统设计
- 状态机实现
- 可靠性保证

### 4. data-processor/ - 实时数据处理器
实现一个流式数据处理系统

**技术要点：**
- Pipeline 模式
- 背压处理
- 动态扩缩容
- 窗口聚合
- 状态管理

**功能特性：**
- 数据转换
- 过滤和聚合
- 时间窗口
- 状态查询
- 性能指标

**学习目标：**
- 流式处理架构
- 性能优化
- 资源控制

## 项目结构建议

每个项目应包含：

```
project-name/
├── README.md          # 项目说明
├── main.go            # 主程序入口
├── internal/          # 内部包
│   ├── worker/        # Worker 实现
│   ├── queue/         # 队列实现
│   └── ...
├── pkg/               # 可导出的包
├── config/            # 配置文件
├── examples/          # 使用示例
└── tests/             # 测试文件
    ├── unit/          # 单元测试
    ├── integration/   # 集成测试
    └── benchmark/     # 性能测试
```

## 通用最佳实践

### 1. 配置管理
```go
type Config struct {
    MaxWorkers     int           `json:"max_workers"`
    QueueSize      int           `json:"queue_size"`
    Timeout        time.Duration `json:"timeout"`
    RateLimit      int           `json:"rate_limit"`
}
```

### 2. 优雅关闭
```go
func (s *Service) Shutdown(ctx context.Context) error {
    s.shutdownOnce.Do(func() {
        close(s.shutdown)
        s.wg.Wait()
    })
    return nil
}
```

### 3. 错误处理
```go
type Result struct {
    Data  interface{}
    Error error
}

// 使用 channel 传递结果
results := make(chan Result)
```

### 4. 监控和指标
```go
type Metrics struct {
    TasksProcessed atomic.Uint64
    TasksFailed    atomic.Uint64
    AvgDuration    atomic.Value // time.Duration
}
```

## 性能优化技巧

### 1. 减少锁竞争
- 使用分片锁
- 减小临界区
- 使用 atomic 操作

### 2. 内存优化
- 对象池（sync.Pool）
- 复用缓冲区
- 避免不必要的分配

### 3. I/O 优化
- 批量操作
- 异步写入
- 缓冲区大小调优

### 4. CPU 优化
- 减少 goroutine 创建销毁
- 使用 worker pool
- 避免频繁的上下文切换

## 测试策略

### 1. 单元测试
```go
func TestWorkerPool_ProcessTask(t *testing.T) {
    pool := NewWorkerPool(5)
    // 测试逻辑
}
```

### 2. 并发测试
```go
func TestConcurrentAccess(t *testing.T) {
    t.Parallel()
    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            // 并发操作
        }()
    }
    wg.Wait()
}
```

### 3. 竞态检测
```bash
go test -race ./...
```

### 4. 基准测试
```go
func BenchmarkWorkerPool(b *testing.B) {
    pool := NewWorkerPool(10)
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        pool.Submit(task)
    }
}
```

### 5. 压力测试
```go
func TestHighLoad(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping stress test")
    }
    // 高负载测试
}
```

## 调试技巧

### 1. 日志记录
```go
log.Printf("[Worker %d] Processing task %s", workerID, taskID)
```

### 2. 分布式追踪
```go
ctx, span := tracer.Start(ctx, "processTask")
defer span.End()
```

### 3. 指标收集
```go
prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "tasks_processed_total",
    },
    []string{"status"},
)
```

### 4. pprof 分析
```go
import _ "net/http/pprof"

go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()
```

## 部署考虑

### 1. 配置外部化
使用环境变量或配置文件

### 2. 健康检查
```go
func (s *Service) Health() error {
    if s.isStopped() {
        return errors.New("service stopped")
    }
    return nil
}
```

### 3. 资源限制
- 设置合理的 GOMAXPROCS
- 限制内存使用
- 控制 goroutine 数量

### 4. 监控告警
- CPU 使用率
- 内存使用
- 任务队列长度
- 错误率

## 评估标准

完成项目后，检查是否满足：

- [ ] 功能完整性
- [ ] 并发安全性（通过 -race 测试）
- [ ] 优雅关闭
- [ ] 错误处理
- [ ] 测试覆盖率 > 80%
- [ ] 性能达标
- [ ] 代码可读性
- [ ] 文档完整

## 学习路径

### 初级（选一个）：
从 web-crawler 或 downloader 开始

### 中级（选一个）：
完成 task-scheduler

### 高级：
挑战 data-processor

## 扩展想法

1. **Web Crawler 扩展**
   - 添加 JavaScript 渲染支持
   - 实现分布式爬取
   - 添加代理池

2. **Downloader 扩展**
   - 支持 BitTorrent
   - 实现 P2P 下载
   - 添加视频流下载

3. **Task Scheduler 扩展**
   - 实现分布式调度
   - 添加工作流支持
   - DAG 依赖管理

4. **Data Processor 扩展**
   - 实现 exactly-once 语义
   - 添加 SQL 查询支持
   - 状态持久化

## 参考开源项目

- [colly](https://github.com/gocolly/colly) - Web scraping framework
- [aria2](https://github.com/aria2/aria2) - Download utility
- [asynq](https://github.com/hibiken/asynq) - Task queue
- [benthos](https://github.com/benthosdev/benthos) - Stream processor

## 总结

通过完成这些实战项目，你将：

1. 深入理解 Go 并发编程
2. 掌握生产级代码的编写
3. 学会性能优化和调试
4. 具备解决复杂并发问题的能力

开始你的第一个项目吧！
