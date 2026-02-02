# 01-basics - Go 并发基础

## 概述

本目录包含 Go 并发编程的基础知识，这些是理解更高级并发模式的基石。

## 学习顺序

建议按以下顺序学习：

### 1. goroutines/ - Goroutines 基础
学习如何创建和管理 goroutines
- Goroutine 的创建
- Goroutine 的生命周期
- Goroutine 泄漏及如何避免
- GOMAXPROCS 的影响

### 2. channels/ - Channels 基础
学习 Go 的核心通信机制
- 无缓冲 channel
- 有缓冲 channel
- Channel 的关闭
- 单向 channel
- range 和 for 循环

### 3. select/ - Select 语句
学习多路复用通信
- 基本 select 用法
- 非阻塞操作
- 超时处理
- default 分支

### 4. waitgroup/ - WaitGroup
学习如何等待多个 goroutine 完成
- 基本用法
- 常见错误
- 与其他并发原语的组合

## 学习目标

完成本章后，你应该能够：

1. 理解 goroutine 的工作原理
2. 熟练使用 channel 进行通信
3. 使用 select 处理多个 channel
4. 正确使用 WaitGroup 同步 goroutine
5. 识别和避免常见的并发陷阱

## 关键概念

- **CSP (Communicating Sequential Processes)**: Go 的并发模型基础
- **"不要通过共享内存来通信，而要通过通信来共享内存"**
- Goroutine 调度器的工作原理
- Channel 的内部实现

## 练习建议

1. 实现一个简单的生产者-消费者模式
2. 使用 channel 实现信号量
3. 编写会导致 goroutine 泄漏的代码，然后修复它
4. 实现一个超时机制

## 下一步

完成基础知识后，继续学习 `02-patterns/` 中的并发模式。
