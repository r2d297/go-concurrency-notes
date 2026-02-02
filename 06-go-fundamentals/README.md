# Go 语言基础面试知识点

本目录涵盖 Go 语言面试高频知识点（非并发部分），包括底层原理、常见陷阱和面试真题。

## 目录索引

| 文件 | 主题 | 核心知识点 |
|------|------|-----------|
| [slice-internals.md](slice-internals.md) | Slice 底层原理 | header结构、扩容策略、底层数组共享 |
| [map-internals.md](map-internals.md) | Map 底层原理 | hmap/bmap、渐进式rehash、sync.Map |
| [interface-internals.md](interface-internals.md) | Interface 底层原理 | eface/iface、类型断言、nil陷阱 |
| [defer-panic-recover.md](defer-panic-recover.md) | Defer/Panic/Recover | 执行顺序、闭包、命名返回值 |
| [gc-and-memory.md](gc-and-memory.md) | GC 与内存管理 | 三色标记、逃逸分析、内存分配 |
| [struct-and-method.md](struct-and-method.md) | Struct 与方法 | 内存对齐、方法集、值/指针接收者 |
| [string-rune-byte.md](string-rune-byte.md) | String/Rune/Byte | 底层结构、不可变性、零拷贝 |
| [error-handling.md](error-handling.md) | 错误处理 | error接口、wrapping、Is/As |
| [init-and-execution-order.md](init-and-execution-order.md) | init 与执行顺序 | init特性、包初始化顺序 |
| [generics.md](generics.md) | 泛型 (Go 1.18+) | 类型参数、约束、使用场景 |
| [common-interview-qa.md](common-interview-qa.md) | 综合面试题精选 | make vs new、值传递、GMP等 |

## 学习建议

1. **先理解底层结构**：slice、map、interface 的底层实现是面试重点
2. **动手验证**：每个知识点都有代码示例，建议本地运行
3. **关注陷阱**：Go 的很多面试题考察的是"坑"
4. **结合并发**：部分知识点（如 map 并发安全）和并发编程关联密切

## 面试高频 Top 5

1. Slice 扩容机制与底层数组共享
2. Map 底层实现与并发安全
3. Interface 的 nil 陷阱
4. Defer 执行顺序与闭包
5. GC 三色标记与逃逸分析
