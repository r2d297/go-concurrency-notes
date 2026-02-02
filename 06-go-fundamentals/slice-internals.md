# Slice 底层原理

## 目录
- [Slice Header 结构](#slice-header-结构)
- [Slice vs Array](#slice-vs-array)
- [Append 扩容策略](#append-扩容策略)
- [Slice 截取与底层数组共享](#slice-截取与底层数组共享)
- [Nil Slice vs Empty Slice](#nil-slice-vs-empty-slice)
- [常见面试题](#常见面试题)

---

## Slice Header 结构

Slice 在 runtime 中的表示（`reflect.SliceHeader`）：

```go
type SliceHeader struct {
    Data uintptr  // 指向底层数组的指针
    Len  int      // 当前长度
    Cap  int      // 容量
}
```

**内存布局：**

```
slice variable (24 bytes on 64-bit)
┌──────────┬──────────┬──────────┐
│   Data   │   Len    │   Cap    │
│ (8 bytes)│ (8 bytes)│ (8 bytes)│
└────┬─────┴──────────┴──────────┘
     │
     ▼
┌────┬────┬────┬────┬────┬────┐
│ e0 │ e1 │ e2 │ e3 │ e4 │ e5 │  底层数组
└────┴────┴────┴────┴────┴────┘
```

**验证代码：**

```go
package main

import (
    "fmt"
    "unsafe"
)

func main() {
    s := make([]int, 3, 5)
    fmt.Printf("Len: %d, Cap: %d\n", len(s), cap(s))
    fmt.Printf("Slice header size: %d bytes\n", unsafe.Sizeof(s))
    // Output: Slice header size: 24 bytes
}
```

---

## Slice vs Array

| 特性 | Array | Slice |
|------|-------|-------|
| 长度 | 固定，编译时确定 | 动态，运行时可变 |
| 类型 | `[N]T`，N 是类型的一部分 | `[]T` |
| 赋值/传参 | 值拷贝（整个数组） | 值拷贝（仅 header，24字节） |
| 比较 | 支持 `==` | 不支持 `==`（只能与 nil 比较） |
| 零值 | 各元素零值 | nil |

```go
// Array: 长度是类型的一部分
var a [3]int  // [3]int 和 [4]int 是不同类型
var b [4]int
// a = b  // 编译错误！类型不同

// Slice: 传参只拷贝 header
func modify(s []int) {
    s[0] = 100  // 会影响原 slice（共享底层数组）
}

s := []int{1, 2, 3}
modify(s)
fmt.Println(s[0])  // 100
```

---

## Append 扩容策略

### Go 1.18 之前

```
if newCap > 2 * oldCap:
    newCap = newCap
else if oldLen < 1024:
    newCap = 2 * oldCap        // 小于1024，翻倍
else:
    newCap = oldCap * 1.25     // 大于等于1024，增长25%
```

### Go 1.18+ 新策略

```
if newCap > 2 * oldCap:
    newCap = newCap
else if oldCap < 256:
    newCap = 2 * oldCap        // 阈值从1024改为256
else:
    newCap = oldCap + (oldCap + 3*256) / 4  // 更平滑的增长
```

新策略的优势：消除了 1024 处增长率的跳变，增长更加平滑。

**验证扩容：**

```go
package main

import "fmt"

func main() {
    s := make([]int, 0)
    prevCap := cap(s)

    for i := 0; i < 2000; i++ {
        s = append(s, i)
        if cap(s) != prevCap {
            fmt.Printf("len=%-5d cap: %d -> %d (growth: %.2fx)\n",
                len(s), prevCap, cap(s), float64(cap(s))/float64(prevCap))
            prevCap = cap(s)
        }
    }
}
```

**注意：** 最终分配的内存还会受到内存对齐的影响，实际 cap 可能比计算值略大。

---

## Slice 截取与底层数组共享

### 基本截取

```go
a := []int{0, 1, 2, 3, 4, 5}
b := a[2:4]  // b = [2, 3], len=2, cap=4

// b 和 a 共享底层数组！
b[0] = 20
fmt.Println(a)  // [0 1 20 3 4 5]  ← a 也被修改了
```

**内存示意：**

```
a: Data──▶ [0, 1, 2, 3, 4, 5]
                    ▲
b: Data─────────────┘  len=2, cap=4
           b 看到的: [2, 3, 4, 5]（cap范围）
           b 访问的: [2, 3]（len范围）
```

### 三索引截取（Full Slice Expression）

使用 `s[low:high:max]` 限制 cap，避免共享问题：

```go
a := []int{0, 1, 2, 3, 4, 5}
b := a[2:4:4]  // len=2, cap=2（而不是4）

b = append(b, 100)  // 触发扩容，分配新底层数组
fmt.Println(a)       // [0 1 2 3 4 5]  ← a 不受影响
```

### 陷阱：append 可能不会触发扩容

```go
a := []int{0, 1, 2, 3, 4, 5}
b := a[2:4]          // len=2, cap=4
b = append(b, 100)   // cap 够用，不扩容！
fmt.Println(a)       // [0 1 2 3 100 5]  ← a[4] 被覆盖了！
```

---

## Nil Slice vs Empty Slice

```go
var s1 []int          // nil slice: Data=nil, Len=0, Cap=0
s2 := []int{}         // empty slice: Data=non-nil, Len=0, Cap=0
s3 := make([]int, 0)  // empty slice: Data=non-nil, Len=0, Cap=0

fmt.Println(s1 == nil)  // true
fmt.Println(s2 == nil)  // false
fmt.Println(s3 == nil)  // false

// 但功能上几乎一样：
fmt.Println(len(s1), len(s2))  // 0, 0
s1 = append(s1, 1)  // 正常工作
s2 = append(s2, 1)  // 正常工作

// JSON 序列化不同！
// nil slice  → null
// empty slice → []
```

**最佳实践：**
- 声明但不初始化时用 `var s []T`（nil slice）
- 需要空的非 nil slice 时用 `make([]T, 0)` 或 `[]T{}`
- JSON API 返回空数组时，用 empty slice

---

## 常见面试题

### 题目 1：以下代码输出什么？

```go
func main() {
    s := []int{1, 2, 3, 4, 5}
    s1 := s[1:3]
    s1 = append(s1, 6)
    fmt.Println(s)
    fmt.Println(s1)
}
```

<details>
<summary>答案</summary>

```
[1 2 3 6 5]
[2 3 6]
```

**解析：** `s1 := s[1:3]` 得到 `[2,3]`，len=2, cap=4。`append(s1, 6)` 时 cap 够用，不扩容，直接写入底层数组 index 3 的位置，覆盖了原来的 4。

</details>

### 题目 2：函数内 append 能改变外部 slice 吗？

```go
func appendVal(s []int) {
    s = append(s, 4)
}

func main() {
    s := []int{1, 2, 3}
    appendVal(s)
    fmt.Println(s)      // ?
    fmt.Println(len(s)) // ?
}
```

<details>
<summary>答案</summary>

```
[1 2 3]
3
```

**解析：** Go 是值传递。函数内的 `s` 是 slice header 的副本。`append` 触发扩容后，函数内 `s` 指向新的底层数组，外部 `s` 不受影响。即使不扩容，外部 `s` 的 len 也不会改变（因为 len 是值拷贝的）。

</details>

### 题目 3：如何安全地拷贝 slice？

<details>
<summary>答案</summary>

```go
// 方法1: copy
src := []int{1, 2, 3}
dst := make([]int, len(src))
copy(dst, src)

// 方法2: append
dst2 := append([]int(nil), src...)

// 方法3: Go 1.21+ slices.Clone
dst3 := slices.Clone(src)
```

这三种方式都会创建新的底层数组，修改 dst 不会影响 src。

</details>

### 题目 4：slice 作为函数参数时是值传递还是引用传递？

<details>
<summary>答案</summary>

**值传递。** Go 中所有参数都是值传递。传递 slice 时，拷贝的是 SliceHeader（24字节），包含 Data 指针、Len 和 Cap。因为 Data 指针被拷贝了，所以函数内通过索引修改元素会影响原 slice。但修改 Len/Cap（如 append）不会影响外部。

</details>
