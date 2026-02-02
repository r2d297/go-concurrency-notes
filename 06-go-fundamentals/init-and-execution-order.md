# init 函数与执行顺序

## 目录
- [init 函数特性](#init-函数特性)
- [多个 init 的执行顺序](#多个-init-的执行顺序)
- [包的初始化顺序](#包的初始化顺序)
- [main 函数与 init](#main-函数与-init)
- [常见面试题](#常见面试题)

---

## init 函数特性

```go
func init() {
    // 初始化代码
}
```

**特性：**

| 特性 | 说明 |
|------|------|
| 无参数无返回值 | `func init()` 是唯一签名 |
| 自动调用 | 不能手动调用 `init()` |
| 不可引用 | 不能赋值给变量或作为参数传递 |
| 可以有多个 | 同一文件、同一包都可以有多个 init |
| 执行时机 | 包变量初始化之后，main 之前 |
| 只执行一次 | 即使包被多次 import，init 只执行一次 |

```go
package main

var x = initVar()  // 1. 先初始化包变量

func initVar() int {
    fmt.Println("var init")
    return 42
}

func init() {
    fmt.Println("init 1")  // 2. 再执行 init
}

func init() {
    fmt.Println("init 2")  // 3. 多个 init 按顺序执行
}

func main() {
    fmt.Println("main")    // 4. 最后执行 main
}

// Output:
// var init
// init 1
// init 2
// main
```

---

## 多个 init 的执行顺序

### 同一文件内

按**源码顺序**（从上到下）执行：

```go
func init() { fmt.Println("first") }
func init() { fmt.Println("second") }
func init() { fmt.Println("third") }
// Output: first, second, third
```

### 同一包的不同文件

按**文件名的字典序**执行各文件的 init：

```
mypackage/
├── a.go  → init() { fmt.Println("a") }
├── b.go  → init() { fmt.Println("b") }
└── c.go  → init() { fmt.Println("c") }
// Output: a, b, c
```

> **注意：** Go spec 没有明确定义同一包不同文件的 init 顺序，实际按文件名排序是当前实现行为，不应依赖此顺序。

---

## 包的初始化顺序

### 依赖驱动

包的初始化顺序由**依赖关系**决定：被依赖的包先初始化。

```
main
├── import A
│   └── import C
└── import B
    └── import C

初始化顺序: C → A → B → main
（C 只初始化一次）
```

### 完整的初始化流程

```
1. 按依赖关系确定包初始化顺序
   │
   ▼ 对每个包：
2. 初始化包级变量（按依赖关系和声明顺序）
   │
   ▼
3. 执行该包所有 init 函数
   │
   ▼
4. 下一个包...
   │
   ▼
5. 所有包初始化完成
   │
   ▼
6. 执行 main.main()
```

### 包级变量初始化顺序

```go
// 按依赖关系决定，不完全按声明顺序
var (
    a = b + 1  // 依赖 b，后初始化
    b = 1      // 先初始化
    c = a + b  // 依赖 a 和 b，最后初始化
)
```

---

## main 函数与 init

```go
package main

import (
    "fmt"
    _ "mypackage"  // 匿名导入：只执行 init，不使用包的导出内容
)

func init() {
    fmt.Println("main init")
}

func main() {
    fmt.Println("main")
}
```

### 匿名导入的典型用途

```go
// 注册数据库驱动
import _ "github.com/go-sql-driver/mysql"
// mysql 包的 init 中调用 sql.Register("mysql", &MySQLDriver{})

// 注册图片格式解码器
import _ "image/png"
import _ "image/jpeg"

// 注册 pprof
import _ "net/http/pprof"
```

---

## 常见面试题

### 题目 1：init 函数可以有多个吗？可以手动调用吗？

<details>
<summary>答案</summary>

- 可以有多个。同一个文件、同一个包都可以定义多个 init 函数。
- 不能手动调用。`init()` 会编译错误。init 由 runtime 自动调用，且只执行一次。

</details>

### 题目 2：以下代码的输出顺序？

```go
package main

import "fmt"

var x = func() int {
    fmt.Println("var")
    return 0
}()

func init() {
    fmt.Println("init")
}

func main() {
    fmt.Println("main")
}
```

<details>
<summary>答案</summary>

```
var
init
main
```

顺序：包变量初始化 → init → main。

</details>

### 题目 3：init 函数中可以使用 goroutine 吗？

<details>
<summary>答案</summary>

可以启动 goroutine，但要注意：

1. init 执行期间是单线程的（按顺序执行）
2. goroutine 不会阻止 init 返回
3. 启动的 goroutine 可能在 main 执行后才运行

```go
func init() {
    go func() {
        // 这个 goroutine 可能在 main 执行后才运行
        fmt.Println("goroutine in init")
    }()
}
```

一般不建议在 init 中启动 goroutine，容易造成初始化时序问题。

</details>

### 题目 4：如何控制 init 的执行顺序？

<details>
<summary>答案</summary>

不应该依赖 init 的执行顺序。如果需要确定的初始化顺序：

1. 将初始化逻辑放在显式函数中，在 main 中按顺序调用
2. 使用 `sync.Once` 保证只执行一次
3. 将有依赖的初始化放在同一个 init 中

```go
// 推荐：显式初始化
func main() {
    initDatabase()
    initCache()
    initServer()
    // ...
}
```

</details>
