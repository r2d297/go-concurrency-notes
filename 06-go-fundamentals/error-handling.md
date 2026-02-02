# 错误处理模式

## 目录
- [Error 接口](#error-接口)
- [自定义 Error](#自定义-error)
- [errors.Is 与 errors.As](#errorsis-与-errorsas)
- [Error Wrapping](#error-wrapping)
- [Sentinel Errors](#sentinel-errors)
- [错误处理最佳实践](#错误处理最佳实践)
- [常见面试题](#常见面试题)

---

## Error 接口

Go 的 error 是一个简单的接口：

```go
type error interface {
    Error() string
}
```

任何实现了 `Error() string` 方法的类型都是 error。

```go
// 最简单的错误创建方式
err1 := errors.New("something went wrong")
err2 := fmt.Errorf("user %d not found", id)
```

---

## 自定义 Error

### 基本自定义错误

```go
type NotFoundError struct {
    Name string
}

func (e *NotFoundError) Error() string {
    return fmt.Sprintf("%s not found", e.Name)
}

func findUser(name string) (*User, error) {
    // ...
    return nil, &NotFoundError{Name: name}
}
```

### 携带更多信息

```go
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Message)
}

type APIError struct {
    StatusCode int
    Message    string
    RequestID  string
}

func (e *APIError) Error() string {
    return fmt.Sprintf("API error %d: %s (request_id: %s)",
        e.StatusCode, e.Message, e.RequestID)
}
```

---

## errors.Is 与 errors.As

### errors.Is：判断错误链中是否包含特定错误值

```go
import "errors"

var ErrNotFound = errors.New("not found")

err := fmt.Errorf("query failed: %w", ErrNotFound)

// 直接比较（不推荐，无法匹配包装的错误）
fmt.Println(err == ErrNotFound)          // false

// errors.Is（推荐，会沿错误链查找）
fmt.Println(errors.Is(err, ErrNotFound)) // true
```

**自定义 Is 方法：**

```go
type MyError struct {
    Code int
}

func (e *MyError) Is(target error) bool {
    t, ok := target.(*MyError)
    if !ok {
        return false
    }
    return e.Code == t.Code
}
```

### errors.As：从错误链中提取特定类型的错误

```go
var notFound *NotFoundError
if errors.As(err, &notFound) {
    fmt.Println("Resource:", notFound.Name)
}

var apiErr *APIError
if errors.As(err, &apiErr) {
    fmt.Println("Status:", apiErr.StatusCode)
}
```

### 错误链

```
fmt.Errorf("step3: %w",
    fmt.Errorf("step2: %w",
        ErrNotFound))

错误链: step3 → step2 → ErrNotFound

errors.Is(err, ErrNotFound) → true（沿链查找）
```

---

## Error Wrapping

### fmt.Errorf %w（Go 1.13+）

```go
func readConfig(path string) (Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return Config{}, fmt.Errorf("read config %s: %w", path, err)
    }
    // ...
}

// 调用者可以检查底层错误
_, err := readConfig("/etc/app.conf")
if errors.Is(err, os.ErrNotExist) {
    // 文件不存在
}
```

### %w vs %v

```go
// %w：包装错误，保留错误链（可以 Is/As）
err := fmt.Errorf("failed: %w", originalErr)
errors.Is(err, originalErr)  // true

// %v：只格式化错误信息，不保留错误链
err := fmt.Errorf("failed: %v", originalErr)
errors.Is(err, originalErr)  // false
```

### 多错误包装（Go 1.20+）

```go
err := fmt.Errorf("multiple errors: %w, %w", err1, err2)
errors.Is(err, err1)  // true
errors.Is(err, err2)  // true

// 或使用 errors.Join
err := errors.Join(err1, err2, err3)
```

---

## Sentinel Errors

预定义的错误值，作为哨兵：

```go
// 标准库中的 sentinel errors
var (
    io.EOF
    io.ErrUnexpectedEOF
    os.ErrNotExist
    os.ErrPermission
    sql.ErrNoRows
    context.Canceled
    context.DeadlineExceeded
)

// 自定义 sentinel errors
var (
    ErrNotFound     = errors.New("not found")
    ErrUnauthorized = errors.New("unauthorized")
    ErrForbidden    = errors.New("forbidden")
)
```

**使用规则：**
- 用 `errors.Is` 判断，不要用 `==`
- sentinel errors 应该是包级变量
- 命名以 `Err` 开头（`ErrXxx`）
- error type 命名以 `Error` 结尾（`XxxError`）

---

## 错误处理最佳实践

### 1. 添加上下文再返回

```go
// ❌ 直接返回，丢失上下文
func processOrder(id int) error {
    err := validateOrder(id)
    if err != nil {
        return err
    }
    return nil
}

// ✅ 添加上下文
func processOrder(id int) error {
    err := validateOrder(id)
    if err != nil {
        return fmt.Errorf("process order %d: %w", id, err)
    }
    return nil
}
```

### 2. 错误只处理一次

```go
// ❌ 又 log 又 return → 同一个错误被记录两次
func foo() error {
    err := bar()
    if err != nil {
        log.Printf("bar failed: %v", err)
        return err
    }
    return nil
}

// ✅ 只在最顶层处理（log 或 return，选一个）
func foo() error {
    err := bar()
    if err != nil {
        return fmt.Errorf("foo: %w", err)
    }
    return nil
}
```

### 3. 在系统边界处理错误

```go
// HTTP handler 是系统边界
func handler(w http.ResponseWriter, r *http.Request) {
    result, err := service.Process(r.Context())
    if err != nil {
        var notFound *NotFoundError
        if errors.As(err, &notFound) {
            http.Error(w, "Not Found", 404)
            return
        }
        log.Printf("unexpected error: %v", err)
        http.Error(w, "Internal Error", 500)
        return
    }
    json.NewEncoder(w).Encode(result)
}
```

### 4. 不要忽略错误

```go
// ❌ 忽略错误
data, _ := json.Marshal(v)

// ✅ 至少处理
data, err := json.Marshal(v)
if err != nil {
    // ...
}
```

---

## 常见面试题

### 题目 1：error 和 panic 该怎么选择？

<details>
<summary>答案</summary>

- **error**：预期内的错误（文件不存在、网络超时、输入无效等），调用者可以处理
- **panic**：不可恢复的错误（程序 bug、不应到达的代码路径），程序无法继续

原则：
- 公开 API 不应该 panic，应该返回 error
- 只在真正不可恢复的情况下 panic
- 如果 panic 了，在 goroutine 入口 recover

</details>

### 题目 2：errors.Is 和 errors.As 有什么区别？

<details>
<summary>答案</summary>

- `errors.Is(err, target)`：沿错误链查找**值相等**的错误。用于判断 sentinel error。
- `errors.As(err, &target)`：沿错误链查找**类型匹配**的错误，并赋值给 target。用于提取自定义错误类型的信息。

```go
// Is: 判断是不是某个特定错误
if errors.Is(err, sql.ErrNoRows) { ... }

// As: 提取某种类型的错误
var pe *os.PathError
if errors.As(err, &pe) {
    fmt.Println(pe.Path)
}
```

</details>

### 题目 3：以下代码有什么问题？

```go
type MyError struct{ Msg string }
func (e *MyError) Error() string { return e.Msg }

func doWork() error {
    var err *MyError
    // ... 某些逻辑，err 可能被赋值
    return err
}

func main() {
    if err := doWork(); err != nil {
        fmt.Println("error:", err)
    }
}
```

<details>
<summary>答案</summary>

**接口的 nil 陷阱。** 即使 `err` 是 `(*MyError)(nil)`，返回的 `error` 接口值不为 nil（因为包含了类型信息）。所以 `err != nil` 总是 true。

修复：

```go
func doWork() error {
    var err *MyError
    // ...
    if err == nil {
        return nil  // 显式返回 nil
    }
    return err
}
```

</details>
