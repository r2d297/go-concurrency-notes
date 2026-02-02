# Struct、方法集与内存对齐

## 目录
- [Struct 内存布局与对齐](#struct-内存布局与对齐)
- [值接收者 vs 指针接收者](#值接收者-vs-指针接收者)
- [方法集规则](#方法集规则)
- [Struct 嵌入 vs 继承](#struct-嵌入-vs-继承)
- [空 Struct 的用途](#空-struct-的用途)
- [Comparable 约束](#comparable-约束)
- [常见面试题](#常见面试题)

---

## Struct 内存布局与对齐

### 内存对齐规则

CPU 访问对齐的内存更高效。Go 的对齐规则：

- 每个字段的偏移量必须是其**对齐值**的整数倍
- 对齐值 = min(字段大小, 平台最大对齐值)
- struct 总大小必须是最大对齐值的整数倍

### 示例：字段顺序影响大小

```go
// 浪费空间的排列
type Bad struct {
    a bool    // 1 byte  + 7 padding
    b int64   // 8 bytes
    c bool    // 1 byte  + 7 padding
}
// sizeof = 24 bytes

// 紧凑的排列
type Good struct {
    b int64   // 8 bytes
    a bool    // 1 byte
    c bool    // 1 byte + 6 padding
}
// sizeof = 16 bytes
```

**内存布局对比：**

```
Bad (24 bytes):
│a│padding(7)│    b(8)    │c│padding(7)│

Good (16 bytes):
│    b(8)    │a│c│padding(6)│
```

### 查看 struct 大小和对齐

```go
package main

import (
    "fmt"
    "unsafe"
)

type Example struct {
    a bool
    b int64
    c bool
}

func main() {
    var e Example
    fmt.Println("Size:", unsafe.Sizeof(e))           // 24
    fmt.Println("Align:", unsafe.Alignof(e))         // 8
    fmt.Println("Offset a:", unsafe.Offsetof(e.a))   // 0
    fmt.Println("Offset b:", unsafe.Offsetof(e.b))   // 8
    fmt.Println("Offset c:", unsafe.Offsetof(e.c))   // 16
}
```

### 工具检查

```bash
# 使用 fieldalignment 检查 struct 对齐
go install golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment@latest
fieldalignment ./...
```

---

## 值接收者 vs 指针接收者

```go
type Point struct {
    X, Y float64
}

// 值接收者：操作的是拷贝
func (p Point) Distance() float64 {
    return math.Sqrt(p.X*p.X + p.Y*p.Y)
}

// 指针接收者：操作的是原对象
func (p *Point) Scale(factor float64) {
    p.X *= factor
    p.Y *= factor
}
```

### 选择原则

| 场景 | 推荐 | 原因 |
|------|------|------|
| 需要修改接收者 | 指针接收者 | 值接收者是拷贝，修改无效 |
| 大 struct | 指针接收者 | 避免拷贝开销 |
| struct 包含 Mutex 等 | 指针接收者 | Mutex 不可拷贝 |
| 小的不可变类型 | 值接收者 | 语义清晰，无副作用 |
| 统一性 | 如果有指针方法，全用指针 | 保持一致 |

---

## 方法集规则

| 类型 | 方法集 |
|------|--------|
| `T`（值类型） | 只包含值接收者方法 |
| `*T`（指针类型） | 包含值接收者 + 指针接收者方法 |

**对接口实现的影响：**

```go
type Stringer interface {
    String() string
}

type MyType struct{ Name string }

func (m MyType) String() string { return m.Name }   // 值接收者
func (m *MyType) Set(name string) { m.Name = name }  // 指针接收者

type Setter interface {
    Set(string)
}

var _ Stringer = MyType{}    // ✅ 值实现了 Stringer
var _ Stringer = &MyType{}   // ✅ 指针也实现了 Stringer
var _ Setter = &MyType{}     // ✅ 指针实现了 Setter
// var _ Setter = MyType{}   // ❌ 值没有实现 Setter
```

**为什么值类型不能调用指针接收者方法（在接口场景）：**

值类型不一定可寻址。例如 map 的值、函数返回值等不可取地址，因此编译器不能保证可以获取指针。

---

## Struct 嵌入 vs 继承

Go 没有继承，使用**组合（embedding）**代替：

```go
type Animal struct {
    Name string
}

func (a Animal) Speak() string {
    return a.Name + " speaks"
}

type Dog struct {
    Animal  // 嵌入，不是继承
    Breed string
}

func main() {
    d := Dog{
        Animal: Animal{Name: "Rex"},
        Breed:  "Labrador",
    }

    // 提升的方法：直接调用
    fmt.Println(d.Speak())  // Rex speaks
    fmt.Println(d.Name)     // Rex（字段也提升了）

    // 如果有同名方法，外层覆盖内层
}
```

### 嵌入 vs 继承的区别

```go
type Base struct{}

func (b Base) Who() string { return "Base" }
func (b Base) Greet() string { return "Hello, I am " + b.Who() }

type Derived struct{ Base }

func (d Derived) Who() string { return "Derived" }

func main() {
    d := Derived{}
    fmt.Println(d.Greet())  // "Hello, I am Base" ← 不是多态！
    fmt.Println(d.Who())    // "Derived"
}
```

**关键区别：** 嵌入不是继承，没有多态。`Base.Greet()` 中调用的 `Who()` 仍然是 `Base.Who()`，不会动态派发到 `Derived.Who()`。

### 嵌入接口

```go
type ReadCloser struct {
    io.Reader  // 嵌入接口
    io.Closer
}
```

嵌入接口时，外层类型自动满足被嵌入的接口（前提是方法得到实现）。

---

## 空 Struct 的用途

`struct{}` 大小为 0，不占内存：

```go
fmt.Println(unsafe.Sizeof(struct{}{}))  // 0
```

### 常见用途

```go
// 1. Set（集合）实现
set := make(map[string]struct{})
set["key"] = struct{}{}
if _, ok := set["key"]; ok {
    // 存在
}

// 2. Channel 信号（只关心事件，不关心数据）
done := make(chan struct{})
go func() {
    // 工作完成
    close(done)
}()
<-done

// 3. 方法接收者（无状态的方法集合）
type Validator struct{}

func (Validator) ValidateEmail(email string) bool {
    // ...
    return true
}

// 4. 嵌入只为实现接口
type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}
```

### 空 struct 的地址

```go
a := struct{}{}
b := struct{}{}
fmt.Println(&a == &b)  // 可能是 true（编译器优化，指向 runtime.zerobase）
```

---

## Comparable 约束

Go 中可比较类型用于 map key 和 `==` 操作：

```go
// 可比较类型
// bool, int, float, complex, string
// pointer, channel
// array（元素可比较）
// struct（所有字段可比较）

// 不可比较类型
// slice, map, function

// 泛型中使用 comparable 约束
func Contains[T comparable](s []T, target T) bool {
    for _, v := range s {
        if v == target {
            return true
        }
    }
    return false
}
```

**注意：** `interface{}` 是 comparable 的（编译期），但运行时比较不可比较的值会 panic。

---

## 常见面试题

### 题目 1：以下 struct 各占多少字节？

```go
type A struct {
    a int8
    b int64
    c int8
}

type B struct {
    a int8
    c int8
    b int64
}
```

<details>
<summary>答案</summary>

- `A`：24 字节（1 + 7padding + 8 + 1 + 7padding）
- `B`：16 字节（1 + 1 + 6padding + 8）

字段顺序影响 struct 大小。将大字段放前面或将小字段放一起可以减少 padding。

</details>

### 题目 2：值接收者和指针接收者可以混用吗？

<details>
<summary>答案</summary>

可以混用，但要理解方法集的差异：

- 值类型变量可以调用值接收者和指针接收者的方法（编译器自动取址）
- 但在接口匹配时，值类型只有值接收者的方法集

建议：一个类型的方法要么全用值接收者，要么全用指针接收者，保持一致性。

</details>

### 题目 3：如何防止 struct 被拷贝？

<details>
<summary>答案</summary>

嵌入 `noCopy` 字段，配合 `go vet` 检测：

```go
type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

type MyStruct struct {
    noCopy noCopy
    // ...
}

// go vet 会检测到拷贝
s := MyStruct{}
s2 := s  // go vet: assignment copies lock value
```

标准库中 `sync.Mutex`、`sync.WaitGroup` 等都用了这个技巧。

</details>
