# 02-patterns - 并发模式

## 概述

本目录包含常见的 Go 并发设计模式，这些模式是构建复杂并发应用的基础。

## 学习顺序

### 1. pipeline/ - Pipeline 模式
学习如何构建数据处理管道
- Stage 的概念
- 连接多个 stage
- 扇入和扇出
- Pipeline 的优雅关闭

### 2. fan-out-fan-in/ - Fan-out/Fan-in 模式
学习如何并行处理和聚合结果
- 扇出：启动多个 worker
- 扇入：聚合多个输入
- 负载均衡
- 结果排序

### 3. worker-pool/ - Worker Pool 模式
学习如何管理固定数量的 worker
- 创建 worker pool
- 任务分发
- 结果收集
- 优雅关闭

### 4. cancellation/ - 取消和超时
学习如何取消正在运行的操作
- Done channel 模式
- Context 的使用
- 超时处理
- 级联取消

### 5. error-handling/ - 错误处理
学习在并发环境中处理错误
- 错误传播
- errgroup 的使用
- 部分失败处理
- 重试机制

## 学习目标

完成本章后，你应该能够：

1. 识别并应用常见的并发模式
2. 构建健壮的数据处理管道
3. 正确处理并发操作的取消
4. 在并发环境中优雅地处理错误
5. 设计可扩展的并发系统

## 关键原则

1. **明确的所有权**: 谁负责创建、谁负责关闭
2. **优雅关闭**: 确保资源正确释放
3. **错误传播**: 不要丢失错误信息
4. **避免泄漏**: goroutine 和资源必须被清理

## 实践项目

1. 构建一个并发的文件处理系统
2. 实现一个并发的 HTTP 请求处理器
3. 创建一个任务队列系统
4. 实现一个数据聚合器

## 参考资源

- [Go Concurrency Patterns (Google I/O 2012)](https://www.youtube.com/watch?v=f6kdp27TYZs)
- [Advanced Go Concurrency Patterns](https://www.youtube.com/watch?v=QDDwwePbDtw)
- [Pipelines and cancellation](https://go.dev/blog/pipelines)

## 下一步

掌握这些模式后，学习 `03-sync-primitives/` 中的同步原语。
