---
name: gt-code-shape
description: >-
  How to keep code shape explicit and minimal: remove indirection that adds no
  semantics, keep file names aligned with their responsibilities, and share
  helpers only for a stated contract. MUST use when writing, editing, reviewing,
  or proposing code changes, or when asked to inspect project or code
  organization, even when the user never mentions structure. Do this: before
  adding a helper, wrapper, or file split, state the semantics it adds; if you
  cannot, inline it. After every code edit, route the comments the change
  touches to
  gt-comment-cleanup and the literals to gt-constant-extraction.
---

# 怎么保持代码形状

每加一层间接或共享，先说明它增加了什么语义；说不出来就不加。

1. 不保留没有语义的间接层：一层转发、只为少写一行的 helper，直接内联。调用方要识别错误时，用可比较的错误值或错误类型。
2. 文件名与内容一致，按职责拆合；拆分或合并先做纯移动，再改行为。
3. helper 只在共享同一语义时提取；独立实现的内部细节不为了去重共享。
4. 每次改动代码后，按 gt-comment-cleanup 审查这次改动涉及的注释；这里不重复规则。
5. 常量判断使用 gt-constant-extraction；这里不重复规则。
6. 收尾再对一遍 diff：一层转发直接内联；注释按第 4 条复查。
