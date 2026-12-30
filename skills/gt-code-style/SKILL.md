---
name: gt-code-style
description: >-
  Go code style defaults: complete expressive names, no anonymous structs, no
  redundant import aliases (alias identical to the package name), no func
  parameters or callback-style helpers (use explicit structs plus standalone
  functions or methods), no func variables, fields, or stored closures, no
  unnecessary fallbacks or default-on-error branches (fail fast, keep
  semantic protections), and configuration read only from config files with
  no environment-variable overrides. MUST use when writing, reviewing, or
  proposing Go code changes that name variables or fields, write imports or
  import aliases, define or use struct types, add helpers or func-typed
  variables/fields or closures, add error handling, fallback, or default
  branches, or read configuration. Thin wrappers and comments are governed by
  gt-code-shape and gt-comment-cleanup.
---

# Go 代码风格默认值

1. 命名表意完整：持有特定职责的字段/变量用能独立说明职责的完整名称（如 `userDataPusher`），不用 `latest`、`trend`、`pusher` 这类过短名称；缩写限于项目通用前缀；同类字段保持同一命名模式。
2. 不加与包名相同的多余 import 别名：包名本身就是 `v1` 时写 `"xxx/api/x/v1"`，不写 `v1 "xxx/api/x/v1"`；别名只在包名与导入路径末段不同或确有消歧需要时才用。
3. 不把 func 作为参数传入：不写回调式 helper、取值函数或标志函数 API；改为显式数据结构 + 独立函数或结构体方法，按字段组装数据由调用方显式循环。
4. 不给 func 变量或字段持有：不定义 func 类型的包级变量、局部变量或结构体字段来存逻辑，行为差异用显式数据结构 + 命名函数/方法表达；闭包只在调用点原地使用（`defer`、`gcmd.Command.Func`、`ghttp` 中间件、`sort.Slice` 等标准库/框架回调签名），不赋值留存、不跨函数传递。
5. 一律不写匿名结构体：`struct{...}{...}` 字面量、匿名结构体切片/字段/测试表都不允许，先定义命名类型（`type Xxx struct{...}`）再使用。
6. 删除没必要的边界兜底：不为「配置缺省、解析失败、对象找不到」堆防御分支——配置直接读取、错误直接暴露（fail fast），非法配置在启动时校验报错，不造「找不到就拼半成品对象」的分支；保留承担语义的保护（不阻塞生产者的丢弃、心跳/重连、原子替换）。
7. 配置只读配置文件：只从配置文件读取，不用环境变量覆盖配置值；部署差异通过不同配置文件表达。
8. 薄封装与注释分别按 gt-code-shape（单行转发/无语义间接层直接内联）和 gt-comment-cleanup（不写注释）执行，这里不重复规则。
