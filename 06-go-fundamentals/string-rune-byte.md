# String / Rune / Byte

## 目录
- [String 底层结构](#string-底层结构)
- [String 不可变性](#string-不可变性)
- [String 与 []byte 转换](#string-与-byte-转换)
- [Rune 与 Unicode](#rune-与-unicode)
- [strings.Builder 性能](#stringsbuilder-性能)
- [常见面试题](#常见面试题)

---

## String 底层结构

```go
// reflect.StringHeader
type StringHeader struct {
    Data uintptr  // 指向底层字节数组
    Len  int      // 字节长度（不是字符数）
}
```

**内存布局（16 bytes on 64-bit）：**

```
string variable
┌──────────┬──────────┐
│   Data   │   Len    │
│ (8 bytes)│ (8 bytes)│
└────┬─────┴──────────┘
     │
     ▼
┌────┬────┬────┬────┬────┐
│ H  │ e  │ l  │ l  │ o  │  底层字节数组（UTF-8编码）
└────┴────┴────┴────┴────┘
```

```go
s := "Hello"
fmt.Println(len(s))           // 5（字节数）
fmt.Println(unsafe.Sizeof(s)) // 16（header大小）
```

---

## String 不可变性

Go 的 string 是**不可变的（immutable）**：

```go
s := "hello"
// s[0] = 'H'  // 编译错误：cannot assign to s[0]

// 要修改必须转换为 []byte 或 []rune
bs := []byte(s)
bs[0] = 'H'
s = string(bs)  // "Hello"
```

**不可变的好处：**
- 多个 string 可以安全共享底层数据
- 可以作为 map 的 key
- 并发安全（读）

**string 赋值只拷贝 header（16字节），不拷贝底层数据。**

---

## String 与 []byte 转换

### 常规转换（有拷贝）

```go
s := "hello"
b := []byte(s)   // 拷贝：分配新内存，复制数据
s2 := string(b)  // 拷贝：分配新内存，复制数据
```

### 编译器优化（零拷贝场景）

编译器在某些场景会优化掉拷贝：

```go
// 1. map 查找时的 string(b)
m := map[string]int{"hello": 1}
b := []byte("hello")
v := m[string(b)]  // 编译器优化，不实际分配 string

// 2. 字符串比较
if string(b) == "hello" {  // 不分配
}

// 3. 字符串拼接
s := "prefix" + string(b)  // 可能优化

// 4. for range string(b)
for i, r := range string(b) {  // 不分配
}
```

### unsafe 零拷贝（慎用）

```go
import "unsafe"

// []byte → string（零拷贝）
func bytesToString(b []byte) string {
    return unsafe.String(unsafe.SliceData(b), len(b))
}

// string → []byte（零拷贝，绝对不能修改返回值！）
func stringToBytes(s string) []byte {
    return unsafe.Slice(unsafe.StringData(s), len(s))
}
```

**风险：** 零拷贝转换后修改 `[]byte` 会破坏 string 的不可变性，导致未定义行为。

---

## Rune 与 Unicode

### 基本概念

```go
// byte = uint8  → 表示 ASCII 或 UTF-8 的一个字节
// rune = int32  → 表示一个 Unicode 码点
```

### UTF-8 编码

Go 的 string 使用 **UTF-8** 编码：

```
字符      Unicode码点   UTF-8编码       字节数
A         U+0041       0x41            1
é         U+00E9       0xC3 0xA9       2
中        U+4E2D       0xE4 0xB8 0xAD  3
😀        U+1F600      0xF0 0x9F 0x98 0x80  4
```

### len 和遍历的区别

```go
s := "Hello,世界"

// len 返回字节数
fmt.Println(len(s))  // 12（6 + 3 + 3）

// for range 遍历 rune（字符）
for i, r := range s {
    fmt.Printf("index=%d, rune=%c, bytes=%d\n", i, r, utf8.RuneLen(r))
}
// index=0, rune=H, bytes=1
// index=1, rune=e, bytes=1
// ...
// index=6, rune=世, bytes=3
// index=9, rune=界, bytes=3

// for i 遍历字节
for i := 0; i < len(s); i++ {
    fmt.Printf("%x ", s[i])  // 逐字节
}

// 获取字符数
fmt.Println(utf8.RuneCountInString(s))  // 8
fmt.Println(len([]rune(s)))             // 8
```

### 字符串截取

```go
s := "Hello,世界"

// 按字节截取（可能截断多字节字符）
fmt.Println(s[:7])   // "Hello,\xe4"  ← 乱码！

// 按 rune 截取
runes := []rune(s)
fmt.Println(string(runes[:7]))  // "Hello,世"
```

---

## strings.Builder 性能

### 字符串拼接方式对比

```go
// ❌ + 拼接：每次创建新 string，O(n²)
s := ""
for i := 0; i < 10000; i++ {
    s += "a"
}

// ❌ fmt.Sprintf：有反射开销
s := fmt.Sprintf("%s%s", a, b)

// ✅ strings.Builder：O(n)
var b strings.Builder
for i := 0; i < 10000; i++ {
    b.WriteString("a")
}
s := b.String()

// ✅ strings.Join：适合已有 slice
parts := []string{"a", "b", "c"}
s := strings.Join(parts, ",")

// ✅ bytes.Buffer：类似 Builder，但更通用
var buf bytes.Buffer
buf.WriteString("hello")
s := buf.String()
```

### strings.Builder 原理

```go
type Builder struct {
    addr *Builder  // 防拷贝检查
    buf  []byte    // 底层字节缓冲
}
```

- `String()` 方法使用 `unsafe` 零拷贝返回 string
- 预分配：`b.Grow(n)` 预分配 n 字节，减少扩容
- **不可拷贝**：拷贝后使用会 panic

```go
var b strings.Builder
b.Grow(1024)  // 预分配
for i := 0; i < 100; i++ {
    b.WriteString("hello")
}
result := b.String()
```

---

## 常见面试题

### 题目 1：string 可以修改吗？

<details>
<summary>答案</summary>

Go 的 string 是不可变的。不能通过索引修改字符。需要先转为 `[]byte` 或 `[]rune`，修改后再转回 `string`。

如果需要修改单个 ASCII 字符，转 `[]byte`；如果需要修改 Unicode 字符，转 `[]rune`。

</details>

### 题目 2：以下代码输出什么？

```go
s := "hello"
t := s
s = "world"
fmt.Println(t)
```

<details>
<summary>答案</summary>

输出 `hello`。

string 赋值拷贝的是 header（Data 指针 + Len），`s = "world"` 让 s 指向新的底层数据，不影响 t。

</details>

### 题目 3：如何高效地判断字符串是否包含中文？

<details>
<summary>答案</summary>

```go
func containsChinese(s string) bool {
    for _, r := range s {
        if unicode.Is(unicode.Han, r) {
            return true
        }
    }
    return false
}
```

`for range` 自动按 rune 遍历，每次得到一个完整的 Unicode 码点。

</details>

### 题目 4：`len("中文")` 返回什么？

<details>
<summary>答案</summary>

返回 `6`。

`len()` 返回字节数。每个中文字符在 UTF-8 中占 3 个字节，2 × 3 = 6。

要获取字符数，使用 `utf8.RuneCountInString("中文")` 返回 `2`。

</details>
