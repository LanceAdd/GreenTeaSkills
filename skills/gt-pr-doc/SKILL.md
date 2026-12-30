---
name: gt-pr-doc
description: >-
  How to write local PR docs (PR-<slug>.md) and follow-up TODO docs
  (TODO-PR-<slug>.md) that double as the GitHub PR description. MUST use when
  writing or revising a PR document or PR description: English conventional-commit
  title in a `## Title` code block, Chinese body, fixed sections
  背景/变更/兼容性/验证/影响/测试/改动文件/提交, one-row-per-scenario benchmark
  table, and only what was actually done.
---

# 怎么写 PR 文档

`PR-<slug>.md` 放仓库根目录，PR 描述直接用它（标题英文 commit 风格，正文中文）。待办用 `TODO-PR-<slug>.md`：任务清单 + 每项验收，完成后在开头写状态行。

## 结构

- 开头 `# PR`，`## Title` 下贴英文标题（`perf(scope): ...`）；有 PR 链接/分支就写一行，然后 `---`
- 固定章节（按需出现，顺序如下）：`## 背景` / `## 变更` / `## 兼容性` / `## 验证` / `## 影响` / `## 测试` / `## 改动文件` / `## 提交`
  - `## 背景`：现状和问题（现象、数据）
  - `## 变更`：实际改了什么；多项分小节
  - `## 兼容性`：导出的 API/行为/缓存语义变化，没有就写「行为不变：...」
  - `## 验证`：性能 PR 放基准对照表 + 复现命令
  - `## 影响`：调用方/语义结论
  - `## 测试`：跑了什么命令、结果；新增用例列要点
  - `## 改动文件`：文件列表
  - `## 提交`：`hash + subject` 列表
- 贴 GitHub PR 正文时去掉 `# PR` + `## Title` 块（含链接/分支行和 `---`），从 `## 背景`（或 `## 变更`）开始，不重复 PR 标题

## 基准对照表

性能型 PR 在 `## 验证` 下放一行一场景的箭头表；列标题带参数名和单位（耗时 ns/op、内存 B/op、分配 allocs/op），注明 `-benchtime`/`-count` 取中位与「allocs/op 稳定，ns/op 随机器波动」；不需要的参数列可省：

| 场景 | 耗时（ns/op，改前 → 改后） | 内存（B/op，改前 → 改后） | 分配（allocs/op，改前 → 改后） | 变化 |
|---|---|---|---|---|
| 场景名 | 73.0 → 37.6 | 56 → 24 | 3 → 1 | 耗时 -49%，内存 -57%，allocs -67% |

## 写作要求

- 只写实际做了什么，不写放弃的方案
- 不写本 PR 之外的其他 PR 对比
- 不出现本机内容：Docker、本机耗时、内嵌脚本、临时目录；基准/校验代码提交成仓库文件，文档只写通用命令
- 行文短，没废话；行为变化和边界条件写清楚
