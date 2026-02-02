# GC 与内存管理

## 目录
- [Go 内存分配](#go-内存分配)
- [栈 vs 堆](#栈-vs-堆)
- [逃逸分析](#逃逸分析)
- [GC 三色标记法](#gc-三色标记法)
- [写屏障](#写屏障)
- [GC 调优](#gc-调优)
- [pprof 内存分析](#pprof-内存分析)
- [常见面试题](#常见面试题)

---

## Go 内存分配

### 分配器架构：TCMalloc 思想

```
                    ┌─────────────────┐
                    │     mheap       │  全局堆（管理所有内存）
                    │  (全局，加锁)    │
                    └────────┬────────┘
                             │
              ┌──────────────┼──────────────┐
              ▼              ▼              ▼
        ┌──────────┐  ┌──────────┐  ┌──────────┐
        │ mcentral │  │ mcentral │  │ mcentral │  每种 size class 一个
        │ (加锁)    │  │ (加锁)    │  │ (加锁)    │
        └─────┬────┘  └─────┬────┘  └─────┬────┘
              │              │              │
    ┌─────────┼────┐   ┌────┼────┐   ┌────┼────┐
    ▼         ▼    ▼   ▼    ▼    ▼   ▼    ▼    ▼
 mcache    mcache     mcache       mcache       ...
 (P本地    (P本地     (无锁)
  无锁)     无锁)
```

### 三级缓存

| 层级 | 组件 | 特点 |
|------|------|------|
| L1 | mcache | 每个 P 本地缓存，无锁分配 |
| L2 | mcentral | 全局，按 size class 分类，加锁 |
| L3 | mheap | 全局堆，管理所有 span，加锁 |

### 对象大小分类

| 分类 | 大小 | 分配方式 |
|------|------|---------|
| Tiny | < 16B（无指针） | tiny allocator，多个对象合并到一个16B块 |
| Small | 16B ~ 32KB | mcache → mcentral → mheap |
| Large | > 32KB | 直接从 mheap 分配 |

### mspan

```
mspan 是内存管理的基本单位:
┌──────────────────────────────────────────┐
│ mspan                                    │
│ startAddr: 起始地址                        │
│ npages: 页数                              │
│ spanclass: size class                     │
│ freeindex: 空闲对象起始位置                  │
│ allocBits: 分配位图                        │
│ gcmarkBits: GC标记位图                     │
└──────────────────────────────────────────┘
```

---

## 栈 vs 堆

| 特性 | 栈 | 堆 |
|------|------|------|
| 分配速度 | 极快（移动指针） | 较慢（需要内存分配器） |
| 回收方式 | 函数返回自动回收 | GC 回收 |
| 大小 | goroutine 栈初始 2KB-8KB | 几乎无限制 |
| 管理方 | 编译器 | 运行时 |
| 碎片化 | 无 | 可能产生 |

**Go 的特殊性：** goroutine 栈是可增长的，初始很小（2KB-8KB），按需增长（最大默认 1GB）。

---

## 逃逸分析

编译器在编译期决定变量分配在栈还是堆上。**逃逸到堆上的变量需要 GC 回收。**

### 查看逃逸分析

```bash
go build -gcflags="-m" main.go
go build -gcflags="-m -m" main.go  # 更详细
```

### 常见逃逸场景

```go
// 1. 返回局部变量的指针 → 逃逸
func newInt() *int {
    x := 42
    return &x  // x 逃逸到堆上
}

// 2. 发送指针到 channel → 逃逸
ch <- &x

// 3. 闭包引用局部变量 → 可能逃逸
func f() func() int {
    x := 0
    return func() int {
        x++       // x 被闭包捕获，逃逸
        return x
    }
}

// 4. 接口类型赋值 → 可能逃逸
var w io.Writer = &bytes.Buffer{}  // Buffer 可能逃逸

// 5. slice/map 存储指针 → 逃逸
s := make([]*int, 10)
s[0] = &x  // x 逃逸

// 6. 大对象 → 可能逃逸
buf := make([]byte, 64*1024)  // 大于一定阈值可能逃逸
```

### 不逃逸的场景

```go
// 局部使用不返回 → 不逃逸
func f() {
    x := 42
    fmt.Println(x)  // x 不逃逸（注意：x 不逃逸但 fmt.Println 的参数可能逃逸）
}

// 编译器能证明生命周期在栈帧内 → 不逃逸
func g() int {
    p := new(int)   // 虽然用了 new，但 p 不逃逸
    *p = 42
    return *p
}
```

---

## GC 三色标记法

### 三色抽象

```
白色（White）: 未被标记，GC 结束后回收
灰色（Gray）:  已标记，但子对象未扫描
黑色（Black）: 已标记，子对象已扫描
```

### 标记过程

```
初始状态：所有对象为白色
    │
    ▼
将根对象（全局变量、栈上变量等）标记为灰色
    │
    ▼
┌─────────────────────────────────┐
│ 从灰色集合取出一个对象           │ ◄─┐
│ 1. 将其标记为黑色               │   │
│ 2. 将其引用的白色对象标记为灰色   │   │
│ 3. 灰色集合不为空？              │───┘
└─────────────────────────────────┘
    │ 灰色集合为空
    ▼
回收所有白色对象
```

### 三色不变式

为了在并发标记中保证正确性（不错误回收存活对象），需要维护：

**强三色不变式：** 黑色对象不能直接引用白色对象
**弱三色不变式：** 黑色对象可以引用白色对象，但白色对象必须有灰色对象（直接或间接）保护

Go 使用混合写屏障维护弱三色不变式。

---

## 写屏障

### 为什么需要写屏障

GC 和应用程序（mutator）并发执行时，应用程序可能修改对象引用关系，导致：
- 黑色对象指向白色对象（白色对象可能被错误回收）

### Go 的混合写屏障（Hybrid Write Barrier）

Go 1.8+ 使用混合写屏障，结合了 Dijkstra 插入屏障和 Yuasa 删除屏障：

```
writePointer(slot, ptr):
    shade(*slot)  // 删除屏障：对被覆盖的旧指针指向的对象着灰
    shade(ptr)    // 插入屏障：对新指针指向的对象着灰
    *slot = ptr   // 实际写操作
```

**优势：**
- 栈上的指针写入不需要屏障（栈在 STW 期间扫描）
- 无需重新扫描栈（Go 1.8 之前需要）

### STW（Stop The World）

Go GC 有两个短暂的 STW 阶段：
1. **Mark Setup**：开启写屏障
2. **Mark Termination**：关闭写屏障，清理

并发标记和并发清除阶段不需要 STW。现代 Go 的 STW 通常在亚毫秒级别。

---

## GC 调优

### GOGC

`GOGC` 控制 GC 的触发频率：

```bash
GOGC=100  # 默认：堆增长 100% 时触发 GC
GOGC=200  # 堆增长 200% 时触发（GC 频率更低，内存使用更多）
GOGC=50   # 堆增长 50% 时触发（GC 更频繁，内存使用更少）
GOGC=off  # 关闭 GC
```

```go
import "runtime/debug"

debug.SetGCPercent(200)  // 运行时设置
```

### SetMemoryLimit（Go 1.19+）

```go
debug.SetMemoryLimit(1 << 30)  // 设置软内存上限 1GB
```

当堆内存接近限制时，GC 会更频繁地触发。解决了 GOGC 难以精确控制内存上限的问题。

**推荐组合：**

```go
debug.SetGCPercent(100)            // 保持默认
debug.SetMemoryLimit(4 << 30)     // 4GB 上限
```

### GC 相关环境变量

```bash
GODEBUG=gctrace=1    # 打印 GC 信息
GODEBUG=gcpacertrace=1  # 打印 GC pacer 信息
```

**gctrace 输出解读：**

```
gc 1 @0.012s 2%: 0.014+1.2+0.003 ms clock, 0.11+0.6/1.1/0+0.025 ms cpu, 4->4->1 MB, 5 MB goal, 8 P
│    │       │   │                │                                │           │         │
│    │       │   STW时间          并发标记时间                      堆大小       目标堆大小   P数量
│    │       CPU占比
│    GC开始时间
GC序号
```

---

## pprof 内存分析

### 代码中嵌入 pprof

```go
import _ "net/http/pprof"

go func() {
    http.ListenAndServe("localhost:6060", nil)
}()
```

### 命令行分析

```bash
# 查看堆内存分配
go tool pprof http://localhost:6060/debug/pprof/heap

# 查看内存分配次数
go tool pprof -alloc_objects http://localhost:6060/debug/pprof/heap

# 查看累计分配量
go tool pprof -alloc_space http://localhost:6060/debug/pprof/heap

# 查看当前使用量
go tool pprof -inuse_space http://localhost:6060/debug/pprof/heap
```

### 测试中使用

```bash
go test -bench=. -benchmem -memprofile=mem.prof
go tool pprof mem.prof
```

---

## 常见面试题

### 题目 1：什么是逃逸分析？如何查看？

<details>
<summary>答案</summary>

逃逸分析是编译器在编译期分析变量生命周期，决定变量应分配在栈还是堆上的优化技术。

- 变量不逃逸 → 分配在栈上 → 函数返回自动回收，无需 GC
- 变量逃逸 → 分配在堆上 → 需要 GC 回收

查看方式：`go build -gcflags="-m" main.go`

常见逃逸：返回指针、闭包捕获、接口赋值、大对象、channel 发送。

</details>

### 题目 2：Go GC 的触发时机？

<details>
<summary>答案</summary>

三种触发方式：

1. **堆内存达到阈值**：堆增长到上次 GC 后的 GOGC% 时（默认 100%，即翻倍）
2. **定时触发**：超过 2 分钟没有 GC，强制触发（`forcegcperiod`）
3. **手动触发**：调用 `runtime.GC()`

</details>

### 题目 3：如何减少 GC 压力？

<details>
<summary>答案</summary>

1. **减少堆分配**：
   - 使用值类型代替指针
   - 预分配 slice/map 容量
   - 对象池 `sync.Pool`

2. **复用对象**：
   ```go
   var pool = sync.Pool{
       New: func() interface{} { return new(bytes.Buffer) },
   }
   buf := pool.Get().(*bytes.Buffer)
   buf.Reset()
   defer pool.Put(buf)
   ```

3. **避免不必要的逃逸**：
   - 减少返回指针
   - 减少接口类型参数
   - 使用 `go build -gcflags="-m"` 检查逃逸

4. **调整 GC 参数**：
   - 增大 GOGC（如 200）
   - 设置 `SetMemoryLimit`

</details>

### 题目 4：new 和 make 有什么区别？

<details>
<summary>答案</summary>

| | new(T) | make(T, args) |
|---|---|---|
| 适用类型 | 任何类型 | slice, map, channel |
| 返回值 | `*T`（指针） | `T`（值） |
| 内存初始化 | 零值 | 根据参数初始化内部结构 |
| 用途 | 分配内存 | 初始化内部数据结构 |

```go
p := new(int)       // *int, *p == 0
s := make([]int, 5) // []int, len=5, cap=5
m := make(map[string]int) // map[string]int, 已初始化可用
ch := make(chan int, 10)   // chan int, 缓冲大小 10
```

**注意：** `new` 分配的对象不一定在堆上，逃逸分析可能将其分配在栈上。

</details>
