# Defer / Panic / Recover 机制

## 目录
- [Defer 执行顺序](#defer-执行顺序)
- [Defer 与闭包](#defer-与闭包)
- [Defer 与命名返回值](#defer-与命名返回值)
- [Panic 触发流程](#panic-触发流程)
- [Recover 使用规则](#recover-使用规则)
- [Defer 在循环中的问题](#defer-在循环中的问题)
- [常见面试题](#常见面试题)

---

## Defer 执行顺序

Defer 遵循 **LIFO**（后进先出）顺序：

```go
func main() {
    defer fmt.Println("first")
    defer fmt.Println("second")
    defer fmt.Println("third")
}
// Output:
// third
// second
// first
```

**底层实现：** 每个 goroutine 维护一个 defer 链表（栈结构），新的 defer 插入链表头部，执行时从头部开始。

### Defer 的执行时机

```
函数执行流程:
1. 函数体执行
2. return 表达式求值，赋值给返回值
3. 执行 defer 函数（LIFO）
4. 函数返回
```

**关键理解：** `return xxx` 不是原子操作，而是分两步：
1. 将 xxx 赋值给返回值
2. 执行 RET 指令返回

defer 在步骤 1 和 2 之间执行。

---

## Defer 与闭包

### 参数求值时机

```go
func main() {
    x := 0

    // 参数在 defer 注册时求值
    defer fmt.Println("value:", x)  // x=0，注册时就确定了

    // 闭包捕获变量引用，执行时求值
    defer func() {
        fmt.Println("closure:", x)  // x=1，执行时才读取
    }()

    x = 1
}
// Output:
// closure: 1
// value: 0
```

**规则：**
- defer 的**参数**在注册时求值
- defer 的**闭包**在执行时求值（捕获的是变量引用）

### 循环变量陷阱

```go
for i := 0; i < 3; i++ {
    defer func() {
        fmt.Println(i)  // 全部输出 3！闭包捕获的是 i 的引用
    }()
}
// Output: 3, 3, 3

// 修复方案1: 参数传递
for i := 0; i < 3; i++ {
    defer func(n int) {
        fmt.Println(n)
    }(i)  // 注册时 i 的值作为参数传入
}
// Output: 2, 1, 0 (LIFO)

// 修复方案2: 局部变量
for i := 0; i < 3; i++ {
    i := i  // 新的局部变量
    defer func() {
        fmt.Println(i)
    }()
}
```

> **注意：** Go 1.22+ 中 `for` 循环变量语义已改变，每次迭代创建新变量，上述陷阱不再存在。

---

## Defer 与命名返回值

Defer 可以修改命名返回值：

```go
func f() (result int) {
    defer func() {
        result++   // 修改命名返回值
    }()
    return 0       // result = 0 → defer: result++ → 返回 1
}
// 返回 1

func g() (result int) {
    t := 5
    defer func() {
        t = t + 5  // 修改的是 t，不是 result
    }()
    return t       // result = 5 → defer: t=10（但不影响result） → 返回 5
}
// 返回 5

func h() (result int) {
    defer func(r int) {
        r = r + 5  // 参数是值拷贝，不影响 result
    }(result)
    return 1       // result = 1 → defer: r=6（但不影响result） → 返回 1
}
// 返回 1
```

**实际用途：** 在 defer 中修改 error 返回值：

```go
func doSomething() (err error) {
    tx, err := db.Begin()
    if err != nil {
        return err
    }
    defer func() {
        if p := recover(); p != nil {
            tx.Rollback()
            err = fmt.Errorf("panic: %v", p)
        } else if err != nil {
            tx.Rollback()
        } else {
            err = tx.Commit()
        }
    }()
    // ... 业务逻辑
    return nil
}
```

---

## Panic 触发流程

```
panic 发生
    │
    ▼
停止当前函数执行
    │
    ▼
执行当前函数的 defer（LIFO）
    │
    ▼
返回调用者，执行调用者的 defer
    │
    ▼
沿调用栈向上冒泡...
    │
    ▼
到达 goroutine 栈顶
    │
    ▼
程序崩溃，打印堆栈信息
```

**哪些情况会 panic：**

```go
// 1. 数组/slice 越界
a := []int{1, 2}
_ = a[5]

// 2. 空指针解引用
var p *int
*p = 1

// 3. 向已关闭的 channel 发送
ch := make(chan int)
close(ch)
ch <- 1

// 4. 类型断言失败（单返回值形式）
var i interface{} = "hello"
_ = i.(int)

// 5. 并发写 map（fatal，不可 recover）
// 6. 栈溢出（fatal，不可 recover）
```

---

## Recover 使用规则

### 基本用法

```go
func safeDivide(a, b int) (result int, err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("recovered: %v", r)
        }
    }()
    return a / b, nil
}
```

### Recover 的限制

1. **只能在 defer 中直接调用**

```go
// ✅ 正确
defer func() {
    recover()
}()

// ❌ 无效：不在 defer 中
recover()

// ❌ 无效：不是直接调用
defer recover()  // 这其实可以，但不推荐，因为无法处理 panic 值

// ❌ 无效：嵌套调用
defer func() {
    func() {
        recover()  // 在嵌套函数中，无法 recover 外层 panic
    }()
}()
```

2. **只能恢复当前 goroutine 的 panic**

```go
func main() {
    defer func() {
        recover()  // 无法恢复子 goroutine 的 panic
    }()

    go func() {
        panic("crash")  // 这个 panic 无法被 main 的 recover 捕获
    }()

    time.Sleep(time.Second)
}
```

3. **某些 panic 不可恢复**
   - `runtime.throw`（如并发写 map）
   - 栈溢出
   - 内存分配失败

---

## Defer 在循环中的问题

```go
// ❌ 问题：defer 在函数结束才执行，循环中会积累资源
func processFiles(files []string) error {
    for _, f := range files {
        file, err := os.Open(f)
        if err != nil {
            return err
        }
        defer file.Close()  // 所有文件在函数返回时才关闭！
        // 处理文件...
    }
    return nil
}

// ✅ 方案1: 提取为函数
func processFiles(files []string) error {
    for _, f := range files {
        if err := processOneFile(f); err != nil {
            return err
        }
    }
    return nil
}

func processOneFile(name string) error {
    file, err := os.Open(name)
    if err != nil {
        return err
    }
    defer file.Close()
    // 处理文件...
    return nil
}

// ✅ 方案2: 匿名函数
func processFiles(files []string) error {
    for _, f := range files {
        err := func() error {
            file, err := os.Open(f)
            if err != nil {
                return err
            }
            defer file.Close()
            // 处理文件...
            return nil
        }()
        if err != nil {
            return err
        }
    }
    return nil
}
```

---

## 常见面试题

### 题目 1：以下代码输出什么？

```go
func main() {
    fmt.Println(f())
}

func f() int {
    x := 5
    defer func() {
        x++
    }()
    return x
}
```

<details>
<summary>答案</summary>

输出 `5`。

**解析：** 返回值是匿名的。`return x` 将 x 的值（5）赋给返回值，defer 修改的是局部变量 x，不影响已经赋值的返回值。

</details>

### 题目 2：以下代码输出什么？

```go
func main() {
    fmt.Println(g())
}

func g() (x int) {
    defer func() {
        x++
    }()
    return 5
}
```

<details>
<summary>答案</summary>

输出 `6`。

**解析：** `return 5` 先将 x 设为 5，然后 defer 执行 `x++`，x 变为 6。因为 x 是命名返回值，defer 直接修改返回值。

</details>

### 题目 3：以下代码输出什么？

```go
func main() {
    for i := 0; i < 5; i++ {
        defer fmt.Printf("%d ", i)
    }
}
```

<details>
<summary>答案</summary>

输出 `4 3 2 1 0`。

**解析：** defer 参数在注册时求值，所以 i 的值被立即捕获（0,1,2,3,4）。执行时 LIFO 顺序。

</details>

### 题目 4：panic 后 defer 还能执行吗？

<details>
<summary>答案</summary>

**可以。** 当前函数已注册的 defer 会在 panic 展开过程中执行。这也是 recover 能工作的基础。

```go
func main() {
    defer fmt.Println("defer 1")  // 会执行
    defer fmt.Println("defer 2")  // 会执行
    panic("boom")
    defer fmt.Println("defer 3")  // 不会执行（panic 后的代码不会运行）
}
// Output:
// defer 2
// defer 1
// panic: boom
```

</details>
