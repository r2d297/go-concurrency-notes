# Map 底层原理

## 目录
- [Map 底层结构](#map-底层结构)
- [哈希冲突解决](#哈希冲突解决)
- [扩容机制](#扩容机制)
- [Map 遍历为何无序](#map-遍历为何无序)
- [Map 非并发安全](#map-非并发安全)
- [sync.Map](#syncmap)
- [常见面试题](#常见面试题)

---

## Map 底层结构

Go map 的底层是哈希表，核心结构定义在 `runtime/map.go`：

### hmap 结构

```go
type hmap struct {
    count     int    // 元素个数，len() 返回此值
    flags     uint8  // 状态标记（是否正在写入等）
    B         uint8  // bucket 数量 = 2^B
    noverflow uint16 // 溢出桶的近似数量
    hash0     uint32 // 哈希种子（随机化）

    buckets    unsafe.Pointer // bucket 数组指针，2^B 个桶
    oldbuckets unsafe.Pointer // 扩容时旧 bucket 数组
    nevacuate  uintptr        // 扩容进度计数器

    extra *mapextra // 溢出桶相关
}
```

### bmap 结构（单个 bucket）

```go
// 编译时实际结构（runtime 中只声明了 tophash）
type bmap struct {
    tophash [8]uint8   // 每个 key 哈希值的高8位
    // 后面紧跟：
    // keys   [8]keyType
    // values [8]valueType
    // overflow *bmap      // 溢出桶指针
}
```

**内存布局：**

```
hmap
 ├── count: 5
 ├── B: 2 (4个bucket)
 └── buckets ──▶ ┌─────────────────────┐
                  │ bucket 0            │
                  │ tophash[8]          │
                  │ keys[8]             │
                  │ values[8]           │
                  │ overflow ──▶ (溢出桶)│
                  ├─────────────────────┤
                  │ bucket 1            │
                  ├─────────────────────┤
                  │ bucket 2            │
                  ├─────────────────────┤
                  │ bucket 3            │
                  └─────────────────────┘
```

### Key 定位过程

```
hash(key) ──▶ 64位哈希值
                │
          ┌─────┴─────┐
          │           │
     低B位          高8位
     (bucket index) (tophash)
          │           │
          ▼           ▼
   定位到哪个bucket  在bucket内快速比较
```

1. 用哈希值的**低 B 位**确定 bucket 编号
2. 用哈希值的**高 8 位**（tophash）在 bucket 内快速筛选
3. tophash 匹配后再做完整 key 比较

**为什么 key 和 value 分开存储（不是 key/value/key/value）：**

```
// 如果 key/value 交替存储:
// map[int64]int8 → 每对需要 padding
// key(8) + value(1) + padding(7) = 16 bytes × 8 = 128 bytes

// 实际的 keys/values 分开存储:
// keys: 8 × 8 = 64 bytes
// values: 8 × 1 = 8 bytes
// 总计 = 72 bytes，节省内存
```

---

## 哈希冲突解决

Go map 使用**链地址法**（拉链法）：

- 每个 bucket 存储 8 个 key-value 对
- 超出 8 个时，创建 overflow bucket（溢出桶），链表连接
- 先在 bucket 内线性查找，再沿 overflow 链继续查找

```
bucket 0: [k0 k1 k2 k3 k4 k5 k6 k7] → overflow: [k8 k9 ...] → overflow: [...]
bucket 1: [k0 k1 __ __ __ __ __ __]
bucket 2: [k0 k1 k2 k3 __ __ __ __]
```

---

## 扩容机制

### 触发条件

两种情况触发扩容：

1. **负载因子超过 6.5**（`count / 2^B > 6.5`）→ **翻倍扩容**
2. **溢出桶过多**（overflow buckets ≥ 2^B 或 ≥ 2^15）→ **等量扩容**

### 翻倍扩容

- bucket 数量翻倍（B + 1）
- 原来同一个 bucket 的 key 会分流到两个新 bucket

```
扩容前 B=2 (4 buckets):
bucket 0: [k1, k5, k9]    // hash & 0b11 == 0

扩容后 B=3 (8 buckets):
bucket 0: [k1, k9]        // hash & 0b111 == 000
bucket 4: [k5]            // hash & 0b111 == 100
```

### 等量扩容（sameSizeGrow）

- bucket 数量不变
- 目的是整理溢出桶，使数据更紧凑
- 类似碎片整理

### 渐进式 rehash

Go map 扩容是**渐进式**的，不会一次性搬迁所有数据：

- 每次**读写**操作时，搬迁 1-2 个 bucket
- `nevacuate` 记录搬迁进度
- 搬迁期间，读操作可能需要查两个 bucket（old + new）

这保证了单次操作的延迟可控，不会出现大的 GC pause 类似的停顿。

---

## Map 遍历为何无序

```go
m := map[string]int{"a": 1, "b": 2, "c": 3}

// 每次遍历顺序可能不同
for k, v := range m {
    fmt.Println(k, v)
}
```

**原因：**

1. **Go 故意加入随机性**：遍历起始 bucket 和 bucket 内起始位置都是随机的
2. **防止依赖**：防止开发者依赖 map 遍历顺序
3. **扩容影响**：扩容会改变 key 的 bucket 分布，顺序本来就不稳定

如果需要有序遍历：

```go
keys := make([]string, 0, len(m))
for k := range m {
    keys = append(keys, k)
}
sort.Strings(keys)
for _, k := range keys {
    fmt.Println(k, m[k])
}
```

---

## Map 非并发安全

### 并发写会 panic

```go
m := make(map[int]int)

// 并发写 → fatal error: concurrent map writes
go func() {
    for i := 0; i < 1000; i++ {
        m[i] = i
    }
}()
go func() {
    for i := 0; i < 1000; i++ {
        m[i] = i
    }
}()
```

**检测原理：** map 的 `flags` 字段有写标记位。写操作开始时设置标记，其他写操作检测到标记直接 `throw`（不是 panic，无法 recover）。

### 解决方案

```go
// 方案1: sync.Mutex
var mu sync.Mutex
mu.Lock()
m[key] = value
mu.Unlock()

// 方案2: sync.RWMutex（读多写少场景）
var rw sync.RWMutex
rw.RLock()
v := m[key]
rw.RUnlock()

// 方案3: sync.Map（特定场景）
var sm sync.Map
sm.Store(key, value)
v, ok := sm.Load(key)
```

---

## sync.Map

### 适用场景

1. **key 稳定**：一次写入多次读取（如缓存）
2. **key 分离**：不同 goroutine 操作不同的 key 集合

### 底层原理

```go
type Map struct {
    mu     Mutex          // 保护 dirty map
    read   atomic.Pointer  // 只读 map（无锁读）
    dirty  map[any]*entry  // 可写 map
    misses int            // read 未命中计数
}
```

**双 map 结构：**

```
read map (atomic, 无锁读)          dirty map (mutex 保护)
┌──────┬──────────┐               ┌──────┬──────────┐
│ key1 │ *entry1  │               │ key1 │ *entry1  │ ← 同一个 entry
│ key2 │ *entry2  │               │ key2 │ *entry2  │
│ key3 │ *entry3  │               │ key3 │ *entry3  │
└──────┴──────────┘               │ key4 │ *entry4  │ ← 新 key 只在 dirty
                                  └──────┴──────────┘
```

**工作流程：**
- **Load**：先查 read（无锁），未命中再加锁查 dirty
- **Store**：key 存在于 read 中则 CAS 更新 entry；否则加锁写 dirty
- **miss 累计**：read 未命中次数达到 dirty 长度时，dirty 提升为 read

### 不适合的场景

- 频繁写入新 key → 大量 miss，频繁加锁，性能退化
- 此时用 `sync.RWMutex + map` 更好

---

## 常见面试题

### 题目 1：map 的 key 可以是哪些类型？

<details>
<summary>答案</summary>

map 的 key 必须是**可比较的（comparable）**类型：
- 基本类型：bool, int, float, complex, string
- 指针、channel
- 只包含可比较字段的 struct
- 只包含可比较元素的 array

**不能作为 key 的类型：**
- slice
- map
- function
- 包含以上类型的 struct

```go
// 可以
m1 := map[[2]int]string{}
m2 := map[struct{X,Y int}]string{}

// 不可以
// m3 := map[[]int]string{}     // 编译错误
// m4 := map[map[int]int]string{} // 编译错误
```

</details>

### 题目 2：如何判断 map 中 key 是否存在？

<details>
<summary>答案</summary>

```go
v, ok := m[key]
if ok {
    // key 存在, v 是值
} else {
    // key 不存在, v 是零值
}

// 只检查存在性
if _, ok := m[key]; ok {
    // ...
}
```

**注意：** 不能用 `v == 零值` 来判断，因为值本身可能就是零值。

</details>

### 题目 3：对 nil map 读写会怎样？

<details>
<summary>答案</summary>

```go
var m map[string]int  // nil map

// 读：不会 panic，返回零值
v := m["key"]  // v = 0

// 取长度：不会 panic
l := len(m)    // l = 0

// 写：panic!
m["key"] = 1   // panic: assignment to entry in nil map

// 删除：不会 panic
delete(m, "key")  // 正常执行
```

</details>

### 题目 4：map 扩容期间元素如何访问？

<details>
<summary>答案</summary>

扩容是渐进式的。查找 key 时：
1. 先判断该 key 所在的 old bucket 是否已经搬迁
2. 如果已搬迁，在新 bucket 中查找
3. 如果未搬迁，在 old bucket 中查找

写入时会触发搬迁：每次写操作搬迁至多 2 个 bucket。

</details>
