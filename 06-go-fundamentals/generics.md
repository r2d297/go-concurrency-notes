# 泛型 (Go 1.18+)

## 目录
- [类型参数](#类型参数)
- [类型约束](#类型约束)
- [泛型函数 vs 泛型类型](#泛型函数-vs-泛型类型)
- [使用场景与限制](#使用场景与限制)
- [常见面试题](#常见面试题)

---

## 类型参数

### 基本语法

```go
// 泛型函数
func Min[T constraints.Ordered](a, b T) T {
    if a < b {
        return a
    }
    return b
}

// 调用
Min[int](1, 2)     // 显式指定类型
Min(1, 2)          // 类型推断（推荐）
Min("a", "b")      // 字符串也可以
```

### 泛型类型

```go
// 泛型 Stack
type Stack[T any] struct {
    items []T
}

func (s *Stack[T]) Push(v T) {
    s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }
    v := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return v, true
}

// 使用
s := Stack[int]{}  // 必须显式指定类型
s.Push(1)
s.Push(2)
v, _ := s.Pop()  // v = 2
```

---

## 类型约束

类型约束（constraint）定义了类型参数必须满足的条件：

### 内置约束

```go
any         // = interface{}，任何类型
comparable  // 可以用 == 和 != 比较的类型
```

### constraints 包

```go
import "golang.org/x/exp/constraints"

constraints.Ordered   // 支持 < > <= >= 的类型（整数、浮点、字符串）
constraints.Integer   // 所有整数类型
constraints.Float     // 所有浮点类型
constraints.Complex   // 所有复数类型
constraints.Signed    // 有符号整数
constraints.Unsigned  // 无符号整数
```

> **注意：** Go 1.21+ 在标准库 `cmp` 包中提供了 `cmp.Ordered`。

### 自定义约束

```go
// 接口约束
type Stringer interface {
    String() string
}

func PrintAll[T Stringer](items []T) {
    for _, item := range items {
        fmt.Println(item.String())
    }
}

// 类型集合约束（union）
type Number interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64 |
    ~float32 | ~float64
}

func Sum[T Number](nums []T) T {
    var total T
    for _, n := range nums {
        total += n
    }
    return total
}
```

### `~` 近似约束

```go
type MyInt int

// int 只匹配 int 类型
type ExactInt interface { int }

// ~int 匹配底层类型是 int 的所有类型（包括 MyInt）
type ApproxInt interface { ~int }

func Double[T ~int](v T) T {
    return v * 2
}

var x MyInt = 5
Double(x)  // ✅ MyInt 底层类型是 int
```

---

## 泛型函数 vs 泛型类型

### 泛型函数

```go
// Map: 将 []T 转换为 []U
func Map[T, U any](s []T, f func(T) U) []U {
    result := make([]U, len(s))
    for i, v := range s {
        result[i] = f(v)
    }
    return result
}

// Filter
func Filter[T any](s []T, f func(T) bool) []T {
    var result []T
    for _, v := range s {
        if f(v) {
            result = append(result, v)
        }
    }
    return result
}

// Reduce
func Reduce[T, U any](s []T, init U, f func(U, T) U) U {
    result := init
    for _, v := range s {
        result = f(result, v)
    }
    return result
}

// 使用
nums := []int{1, 2, 3, 4, 5}
strs := Map(nums, strconv.Itoa)            // ["1","2","3","4","5"]
evens := Filter(nums, func(n int) bool { return n%2 == 0 }) // [2,4]
sum := Reduce(nums, 0, func(a, b int) int { return a + b }) // 15
```

### 泛型类型

```go
// 泛型链表
type Node[T any] struct {
    Value T
    Next  *Node[T]
}

// 泛型结果类型
type Result[T any] struct {
    Value T
    Err   error
}

func (r Result[T]) Unwrap() (T, error) {
    return r.Value, r.Err
}

// 泛型 Set
type Set[T comparable] struct {
    m map[T]struct{}
}

func NewSet[T comparable]() Set[T] {
    return Set[T]{m: make(map[T]struct{})}
}

func (s Set[T]) Add(v T) {
    s.m[v] = struct{}{}
}

func (s Set[T]) Contains(v T) bool {
    _, ok := s.m[v]
    return ok
}
```

---

## 使用场景与限制

### 适合使用泛型的场景

1. **通用数据结构**：Stack, Queue, Set, LinkedList, Tree
2. **通用算法**：Map, Filter, Reduce, Sort, Contains
3. **类型安全的容器**：避免 `interface{}` 和类型断言

```go
// 使用泛型前
func Contains(s []interface{}, target interface{}) bool { ... }
v := s[0].(int)  // 需要类型断言，可能 panic

// 使用泛型后
func Contains[T comparable](s []T, target T) bool { ... }
// 编译期类型检查，无需断言
```

### 不适合使用泛型的场景

1. **只有一两种具体类型**：直接写具体类型更清晰
2. **不同类型行为不同**：用 interface 多态
3. **性能极端敏感**：泛型可能有少量额外开销

### 当前限制

```go
// 1. 方法不能有额外的类型参数
type Stack[T any] struct{ ... }
// func (s Stack[T]) Map[U any](f func(T) U) Stack[U]  // ❌ 不允许

// 只能用顶层函数
func MapStack[T, U any](s Stack[T], f func(T) U) Stack[U] { ... }  // ✅

// 2. 不支持特化（specialization）
// 不能为特定类型提供特殊实现

// 3. 不支持变长类型参数
// func Tuple[T...](args ...T)  // ❌

// 4. 类型推断有时失败，需要显式指定
result := Map[int, string](nums, strconv.Itoa)  // 有时需要显式指定
```

---

## 常见面试题

### 题目 1：any 和 interface{} 有什么关系？

<details>
<summary>答案</summary>

`any` 是 `interface{}` 的类型别名（Go 1.18+）：

```go
type any = interface{}
```

完全等价，可以互换使用。新代码推荐使用 `any`。

</details>

### 题目 2：comparable 约束包含哪些类型？

<details>
<summary>答案</summary>

`comparable` 包含所有支持 `==` 和 `!=` 操作的类型：

- 基本类型：bool, int, float, complex, string
- 指针、channel
- 元素可比较的 array
- 所有字段可比较的 struct
- interface（运行时比较，不可比较的值会 panic）

**不包含：** slice, map, function。

</details>

### 题目 3：`~int` 和 `int` 在约束中有什么区别？

<details>
<summary>答案</summary>

- `int`：只匹配 `int` 这一个类型
- `~int`：匹配底层类型（underlying type）是 `int` 的所有类型

```go
type MyInt int
type Age int

// interface{ int } → 只有 int 满足
// interface{ ~int } → int、MyInt、Age 都满足
```

</details>

### 题目 4：泛型会影响性能吗？

<details>
<summary>答案</summary>

Go 泛型使用**GC Shape Stenciling**实现：

- 具有相同 GC shape（内存布局）的类型共享同一份编译代码
- 所有指针类型共享一份代码
- 不同大小的值类型可能生成不同代码

性能影响：
- 对指针类型：几乎无额外开销
- 对值类型：可能有少量间接调用开销（通过字典传递类型信息）
- 整体来说，性能影响很小，远优于 `interface{}` 的类型断言开销

</details>
