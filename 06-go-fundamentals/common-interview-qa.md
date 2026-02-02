# 综合面试题精选

本文汇集 Go 语言面试中的高频综合问题，包含答案与解析。

---

## 目录
- [make vs new](#make-vs-new)
- [值传递 vs 引用传递](#值传递-vs-引用传递)
- [for range 的坑](#for-range-的坑)
- [select 随机性](#select-随机性)
- [Goroutine 调度与 GMP](#goroutine-调度与-gmp)
- [Channel 底层](#channel-底层)
- [其他高频问题](#其他高频问题)

---

## make vs new

```go
// new(T): 分配内存，返回 *T，初始化为零值
p := new(int)        // *int, *p == 0
s := new([]int)      // *[]int, *s == nil（nil slice）
m := new(map[string]int) // *map[string]int, *m == nil（不能直接用）

// make(T, args): 仅用于 slice/map/channel，返回 T（不是指针），初始化内部结构
s := make([]int, 5, 10)       // []int, len=5, cap=10
m := make(map[string]int)     // map[string]int, 已初始化可用
ch := make(chan int, 5)        // chan int, 缓冲区大小 5
```

| 对比 | new(T) | make(T, args) |
|------|--------|---------------|
| 适用类型 | 任何类型 | slice, map, channel |
| 返回类型 | `*T` | `T` |
| 初始化 | 零值 | 完整初始化内部结构 |
| 内存 | 只分配 | 分配 + 初始化 |

**为什么需要 make？**

slice/map/channel 底层都有复杂的内部数据结构（如 hmap、hchan），`new` 只分配了外壳（指针），内部结构未初始化，无法使用。`make` 会完整初始化这些结构。

---

## 值传递 vs 引用传递

**Go 只有值传递。** 没有引用传递。

```go
// 所有参数都是值拷贝
func modify(x int) { x = 10 }        // 拷贝 int
func modify(s []int) { s[0] = 10 }   // 拷贝 slice header（但共享底层数组）
func modify(m map[string]int) { ... } // 拷贝 map 指针
func modify(p *int) { *p = 10 }      // 拷贝指针值
```

### 看似"引用传递"的类型

| 类型 | 实际传递的 | 修改是否影响外部 |
|------|-----------|----------------|
| int, struct 等 | 值拷贝 | ❌ |
| pointer | 指针值拷贝 | ✅（通过解引用） |
| slice | header 拷贝（Data+Len+Cap） | ✅元素修改 / ❌ append |
| map | 指针拷贝（指向 hmap） | ✅ |
| channel | 指针拷贝（指向 hchan） | ✅ |
| interface | iface/eface 拷贝 | 视内部类型 |

```go
func main() {
    // slice: 修改元素影响外部，append 不影响
    s := []int{1, 2, 3}
    modifySlice(s)
    fmt.Println(s)  // [100 2 3]

    appendSlice(s)
    fmt.Println(s)  // [100 2 3]（不变）
}

func modifySlice(s []int) { s[0] = 100 }
func appendSlice(s []int) { s = append(s, 4) }
```

---

## for range 的坑

### 坑 1：循环变量复用（Go 1.22 之前）

```go
// Go 1.21 及之前
vals := []int{1, 2, 3}
var ptrs []*int
for _, v := range vals {
    ptrs = append(ptrs, &v)  // 所有元素指向同一个 v！
}
fmt.Println(*ptrs[0], *ptrs[1], *ptrs[2])  // 3 3 3

// 修复
for _, v := range vals {
    v := v  // 新变量
    ptrs = append(ptrs, &v)
}
```

> **Go 1.22+** 已修复此问题：每次迭代创建新变量。

### 坑 2：range 遍历时修改集合

```go
// slice: range 在开始时确定长度
s := []int{1, 2, 3}
for i := range s {
    if i == 0 {
        s = append(s, 4)  // 新增的 4 不会被遍历到
    }
    fmt.Println(s[i])
}
// Output: 1, 2, 3

// map: 遍历期间新增的 key 可能被访问也可能不被访问（未定义行为）
m := map[int]bool{1: true, 2: true}
for k := range m {
    m[k*10] = true  // 不确定是否会被遍历到
}
```

### 坑 3：range 的值是拷贝

```go
type Item struct{ Value int }

items := []Item{{1}, {2}, {3}}
for _, item := range items {
    item.Value = 0  // 修改的是拷贝，原 slice 不变
}
fmt.Println(items)  // [{1} {2} {3}]

// 修复：用索引
for i := range items {
    items[i].Value = 0
}
```

### 坑 4：range string 遍历 rune

```go
s := "Hello,世界"
for i, c := range s {
    fmt.Printf("i=%d, c=%c\n", i, c)
}
// i=0 H, i=1 e, ..., i=6 世, i=9 界
// 注意：i 不连续（因为 UTF-8 多字节）
```

---

## select 随机性

```go
ch1 := make(chan int, 1)
ch2 := make(chan int, 1)
ch1 <- 1
ch2 <- 2

select {
case v := <-ch1:
    fmt.Println("ch1:", v)
case v := <-ch2:
    fmt.Println("ch2:", v)
}
// 可能输出 ch1:1 或 ch2:2（随机选择就绪的 case）
```

**为什么随机？** 防止饥饿。如果总是选第一个就绪的 case，后面的 case 可能永远不会执行。

### select 常见用法

```go
// 1. 超时控制
select {
case result := <-ch:
    fmt.Println(result)
case <-time.After(3 * time.Second):
    fmt.Println("timeout")
}

// 2. 非阻塞操作
select {
case v := <-ch:
    fmt.Println(v)
default:
    fmt.Println("no data")
}

// 3. 多路复用
for {
    select {
    case msg := <-msgCh:
        handle(msg)
    case err := <-errCh:
        handleError(err)
    case <-ctx.Done():
        return
    }
}
```

---

## Goroutine 调度与 GMP

### GMP 模型

```
G (Goroutine)  - 用户态协程，轻量级
M (Machine)    - 操作系统线程
P (Processor)  - 逻辑处理器（调度上下文），数量 = GOMAXPROCS

关系：M 必须绑定 P 才能执行 G
```

```
        ┌──────────┐  ┌──────────┐
        │  M (OS)  │  │  M (OS)  │
        └────┬─────┘  └────┬─────┘
             │              │
        ┌────┴─────┐  ┌────┴─────┐
        │    P     │  │    P     │
        │ ┌──────┐ │  │ ┌──────┐ │
        │ │Local │ │  │ │Local │ │
        │ │Queue │ │  │ │Queue │ │
        │ │G G G │ │  │ │G G G │ │
        │ └──────┘ │  │ └──────┘ │
        └──────────┘  └──────────┘
                │
        ┌───────┴───────┐
        │ Global Queue  │
        │   G  G  G  G  │
        └───────────────┘
```

### 调度策略

1. **本地队列优先**：P 优先从本地队列取 G
2. **Work Stealing**：本地队列空时，从其他 P 的队列偷一半 G
3. **全局队列**：偷不到时从全局队列取
4. **netpoller**：网络 I/O 就绪的 G 会被放回队列

### 抢占式调度

- **Go 1.14 之前**：协作式抢占（函数调用时才检查）
  - 死循环不让出 CPU → 其他 G 饿死
- **Go 1.14+**：基于信号的异步抢占
  - 向运行超久的 G 发送信号（SIGURG）
  - 解决了无函数调用场景的公平性

### Goroutine 生命周期

```
创建 → Grunnable（可运行）→ Grunning（运行中）→ Gdead（完成）
                ↑               ↓
                └── Gwaiting（等待）
                    （channel/mutex/syscall）
```

---

## Channel 底层

### hchan 结构

```go
type hchan struct {
    qcount   uint   // 当前缓冲区中的元素数量
    dataqsiz uint   // 缓冲区大小（make 指定的）
    buf      unsafe.Pointer // 环形缓冲区
    elemsize uint16 // 元素大小
    closed   uint32 // 是否已关闭
    sendx    uint   // 发送位置索引
    recvx    uint   // 接收位置索引
    recvq    waitq  // 等待接收的 goroutine 队列
    sendq    waitq  // 等待发送的 goroutine 队列
    lock     mutex  // 互斥锁
}
```

### 环形缓冲区

```
buf (dataqsiz=4):
┌────┬────┬────┬────┐
│ d0 │ d1 │ d2 │    │
└────┴────┴────┴────┘
  ▲              ▲
recvx          sendx

qcount = 3
```

### 发送/接收流程

**发送 `ch <- v`：**
1. 如果有等待接收的 G → 直接将数据拷贝到接收方，唤醒接收方
2. 如果缓冲区有空间 → 数据拷贝到缓冲区
3. 否则 → 当前 G 加入 sendq，阻塞

**接收 `v := <-ch`：**
1. 如果有等待发送的 G → 取出数据，唤醒发送方
2. 如果缓冲区有数据 → 从缓冲区取
3. 否则 → 当前 G 加入 recvq，阻塞

### Channel 操作总结

| 操作 | nil channel | 已关闭 channel | 正常 channel |
|------|------------|---------------|-------------|
| 发送 | 永远阻塞 | **panic** | 阻塞或成功 |
| 接收 | 永远阻塞 | 返回零值 + false | 阻塞或成功 |
| 关闭 | **panic** | **panic** | 正常关闭 |

---

## 其他高频问题

### Q1: Go 如何实现多态？

<details>
<summary>答案</summary>

Go 通过**接口**实现多态：

```go
type Shape interface {
    Area() float64
}

type Circle struct{ Radius float64 }
func (c Circle) Area() float64 { return math.Pi * c.Radius * c.Radius }

type Rect struct{ W, H float64 }
func (r Rect) Area() float64 { return r.W * r.H }

func PrintArea(s Shape) {
    fmt.Println(s.Area())  // 动态派发
}

PrintArea(Circle{5})
PrintArea(Rect{3, 4})
```

Go 的多态是编译时检查 + 运行时派发（通过 itab 中的方法表）。

</details>

### Q2: Go 的 goroutine 和线程有什么区别？

<details>
<summary>答案</summary>

| 特性 | Goroutine | 线程 |
|------|-----------|------|
| 栈大小 | 2KB-8KB 初始，可增长 | 1-2MB 固定 |
| 创建开销 | ~2μs | ~1ms |
| 调度 | Go runtime（用户态） | 操作系统（内核态） |
| 上下文切换 | ~几十ns | ~1-2μs |
| 数量级 | 百万级 | 千级 |
| 通信 | channel（CSP 模型） | 共享内存 + 锁 |

</details>

### Q3: Go 中 nil 有哪些注意事项？

<details>
<summary>答案</summary>

```go
// nil 可以是以下类型的零值:
var p *int           = nil  // 指针
var s []int          = nil  // slice
var m map[string]int = nil  // map
var ch chan int       = nil  // channel
var f func()         = nil  // 函数
var i interface{}    = nil  // 接口
var e error          = nil  // error(接口)

// 不同类型的 nil 不能比较
// var _ = p == s  // 编译错误

// nil map 可以读不能写
_ = m["key"]    // ok, 返回零值
// m["key"] = 1  // panic

// nil slice 可以 append
s = append(s, 1)  // ok

// nil channel 永远阻塞
// <-ch  // 永远阻塞
// ch <- 1  // 永远阻塞

// nil 函数调用 panic
// f()  // panic

// 接口的 nil 陷阱（见 interface-internals.md）
```

</details>

### Q4: 什么时候用 struct{} 作为 channel 类型？

<details>
<summary>答案</summary>

当 channel 只用于**信号通知**，不传递实际数据时，使用 `chan struct{}`：

```go
// 信号通知
done := make(chan struct{})
go func() {
    // 工作完成
    close(done)  // 或 done <- struct{}{}
}()
<-done

// semaphore
sem := make(chan struct{}, maxConcurrency)
sem <- struct{}{}  // 获取
<-sem              // 释放
```

优势：`struct{}` 大小为 0，不占用内存。`chan bool` 虽然也能用，但语义不如 `chan struct{}` 清晰。

</details>

### Q5: Go 1.22 的 for range 有什么变化？

<details>
<summary>答案</summary>

Go 1.22 中，`for` 循环变量在每次迭代时创建新的副本：

```go
// Go 1.21: v 是同一个变量，循环结束后 v=3
// Go 1.22: 每次迭代创建新的 v
for _, v := range []int{1, 2, 3} {
    go func() {
        fmt.Println(v)  // Go 1.22: 输出 1,2,3（不确定顺序）
    }()
}
```

这消除了最常见的 goroutine 闭包陷阱。同时也影响了三段式 for 循环：

```go
for i := 0; i < 3; i++ {
    go func() {
        fmt.Println(i)  // Go 1.22: 每个 goroutine 捕获不同的 i
    }()
}
```

</details>

### Q6: Go 函数返回局部变量的指针安全吗？

<details>
<summary>答案</summary>

安全。Go 有逃逸分析，编译器会自动将需要在函数外使用的变量分配到堆上：

```go
func newInt() *int {
    x := 42   // x 逃逸到堆上
    return &x  // 安全
}
```

这和 C/C++ 不同——C 中返回局部变量指针是未定义行为。Go 编译器通过逃逸分析保证了这一点。

可以用 `go build -gcflags="-m"` 查看逃逸分析结果。

</details>
