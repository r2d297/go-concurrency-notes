# Interface 底层原理

## 目录
- [eface 与 iface](#eface-与-iface)
- [接口的隐式实现](#接口的隐式实现)
- [类型断言与 Type Switch](#类型断言与-type-switch)
- [interface{} 与 any](#interface-与-any)
- [接口值的 nil 陷阱](#接口值的-nil-陷阱)
- [接口组合](#接口组合)
- [常见面试题](#常见面试题)

---

## eface 与 iface

Go 接口有两种底层结构：

### eface：空接口 (`interface{}` / `any`)

```go
// runtime/runtime2.go
type eface struct {
    _type *_type          // 类型信息
    data  unsafe.Pointer  // 数据指针
}
```

### iface：非空接口（有方法的接口）

```go
type iface struct {
    tab  *itab            // 接口表（类型+方法集）
    data unsafe.Pointer   // 数据指针
}

type itab struct {
    inter *interfacetype  // 接口类型
    _type *_type          // 具体类型
    hash  uint32          // 类型哈希，用于类型断言快速判断
    _     [4]byte
    fun   [1]uintptr      // 方法地址数组（变长）
}
```

**内存示意：**

```
var r io.Reader = os.Stdin

iface (16 bytes)
┌────────┬────────┐
│  tab   │  data  │
└───┬────┴───┬────┘
    │        │
    ▼        ▼
  itab     *os.File 实际数据
  ├── inter: io.Reader 类型信息
  ├── _type: *os.File 类型信息
  └── fun[0]: (*os.File).Read 方法地址
```

### itab 缓存

Go runtime 会缓存 `<接口类型, 具体类型>` 对应的 itab，存在全局哈希表中。第一次赋值时查找/构建 itab，后续赋值直接复用。

---

## 接口的隐式实现

Go 不需要 `implements` 关键字，只要类型实现了接口的所有方法，就自动满足该接口：

```go
type Writer interface {
    Write(p []byte) (n int, err error)
}

type MyWriter struct{}

// MyWriter 隐式实现了 Writer
func (w MyWriter) Write(p []byte) (int, error) {
    return len(p), nil
}

var w Writer = MyWriter{}  // 自动满足
```

**编译期检查技巧：**

```go
// 确保 MyWriter 实现了 Writer 接口
var _ Writer = (*MyWriter)(nil)
var _ Writer = MyWriter{}
```

---

## 类型断言与 Type Switch

### 类型断言

```go
var i interface{} = "hello"

// 安全断言（推荐）
s, ok := i.(string)
if ok {
    fmt.Println(s)  // hello
}

// 不安全断言（失败会 panic）
s := i.(string)    // ok
n := i.(int)       // panic: interface conversion
```

### Type Switch

```go
func describe(i interface{}) {
    switch v := i.(type) {
    case int:
        fmt.Printf("int: %d\n", v)
    case string:
        fmt.Printf("string: %s\n", v)
    case bool:
        fmt.Printf("bool: %t\n", v)
    default:
        fmt.Printf("unknown: %T\n", v)
    }
}
```

### 类型断言的性能

- 空接口断言为具体类型：比较 `_type` 指针，O(1)
- 非空接口断言为具体类型：比较 `itab.hash`，O(1)
- 具体类型断言为非空接口：需要检查方法集，有 itab 缓存

---

## interface{} 与 any

Go 1.18 引入 `any` 作为 `interface{}` 的别名：

```go
// 完全等价
type any = interface{}
```

使用建议：
- 新代码使用 `any`
- `interface{}` 仍然有效，不需要特意迁移

---

## 接口值的 nil 陷阱

**这是 Go 面试最经典的陷阱之一。**

```go
type MyError struct{}

func (e *MyError) Error() string {
    return "my error"
}

func getError() error {
    var err *MyError = nil
    return err  // 返回的 error 不是 nil！
}

func main() {
    err := getError()
    fmt.Println(err == nil)  // false!
}
```

**原因分析：**

```
getError 返回时:

err 的内部结构 (iface):
┌──────────────────┬──────────────┐
│ tab = &itab{...} │ data = nil   │
│ (类型不为nil)     │ (值为nil)    │
└──────────────────┴──────────────┘

接口值 == nil 要求 tab 和 data 都为 nil
tab 不为 nil → err != nil
```

**正确做法：**

```go
func getError() error {
    var err *MyError = nil
    if err == nil {
        return nil  // 直接返回 nil，而不是有类型的 nil 指针
    }
    return err
}
```

**判断接口内部值是否为 nil：**

```go
import "reflect"

func isNil(i interface{}) bool {
    if i == nil {
        return true
    }
    v := reflect.ValueOf(i)
    switch v.Kind() {
    case reflect.Ptr, reflect.Map, reflect.Slice,
         reflect.Chan, reflect.Func, reflect.Interface:
        return v.IsNil()
    }
    return false
}
```

---

## 接口组合

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

// 接口组合
type ReadWriter interface {
    Reader
    Writer
}

// 等价于
type ReadWriter interface {
    Read(p []byte) (n int, err error)
    Write(p []byte) (n int, err error)
}
```

Go 推荐小接口组合，而非大接口：

> "The bigger the interface, the weaker the abstraction." — Rob Pike

标准库示例：
- `io.Reader`（1 个方法）
- `io.Writer`（1 个方法）
- `io.ReadWriter`（组合 2 个）
- `io.ReadWriteCloser`（组合 3 个）

---

## 常见面试题

### 题目 1：以下代码能编译通过吗？

```go
type Animal interface {
    Speak() string
}

type Dog struct{}

func (d Dog) Speak() string { return "Woof" }

type Cat struct{}

func (c *Cat) Speak() string { return "Meow" }

func main() {
    var a1 Animal = Dog{}   // ?
    var a2 Animal = &Dog{}  // ?
    var a3 Animal = Cat{}   // ?
    var a4 Animal = &Cat{}  // ?
}
```

<details>
<summary>答案</summary>

- `a1`：✅ 编译通过。Dog 值类型实现了 Speak，值和指针都满足接口
- `a2`：✅ 编译通过。同上
- `a3`：❌ **编译失败**。Cat 只有指针接收者实现 Speak，Cat 值不满足接口
- `a4`：✅ 编译通过。`*Cat` 满足接口

**规则：值接收者的方法，值和指针都能调用。指针接收者的方法，只有指针能调用。**

原因：值接收者方法可以用值调用（拷贝值即可），也可以用指针调用（解引用后拷贝）。但指针接收者方法需要对象地址，值类型在某些场景（如存在 map 中）无法取地址。

</details>

### 题目 2：空接口和 nil 有什么关系？

<details>
<summary>答案</summary>

```go
var i interface{} = nil
fmt.Println(i == nil)  // true — eface{_type: nil, data: nil}

var p *int = nil
var j interface{} = p
fmt.Println(j == nil)  // false — eface{_type: *int, data: nil}
```

空接口值为 nil，当且仅当其类型和值都为 nil。将一个有类型的 nil 赋值给接口，接口不为 nil。

</details>

### 题目 3：接口能比较吗？

<details>
<summary>答案</summary>

接口可以用 `==` 比较，但有条件：

```go
var a, b interface{}

a = 1
b = 1
fmt.Println(a == b)  // true

a = []int{1}
b = []int{1}
fmt.Println(a == b)  // panic! slice 不可比较
```

两个接口比较时：
1. 类型不同 → 不相等
2. 类型相同，值相同 → 相等
3. 类型相同但类型不可比较（如 slice）→ **panic**

</details>
