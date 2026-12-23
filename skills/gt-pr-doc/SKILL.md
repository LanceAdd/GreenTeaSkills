---
name: gt-pr-doc
description: >-
  How to write local PR docs (PR-<slug>.md) and follow-up TODO docs
  (TODO-PR-<slug>.md) that double as the GitHub PR description. MUST use when
  writing or revising a PR document or PR description: title in English
  conventional-commit style, body in Chinese, with sections 背景/改动/兼容性/
  测试/改动文件/提交 and only what was actually done.
---

# 怎么写 PR 文档

`PR-<slug>.md` 放仓库根目录，PR 描述直接用它（标题英文 commit 风格，正文中文）。待办用 `TODO-PR-<slug>.md`：任务清单 + 每项验收，完成后在开头写状态行。

## 结构

- 开头 `# PR`，`## Title` 下贴英文标题（`fix(scope): ...`）；有 PR 链接/分支就写一行，然后 `---`
- `## 背景`：现状和问题（现象、数据），一段到几条要点
- `## 改动`：实际改了什么；多项分小节
- `## 兼容性`：导出的 API/行为/缓存语义变化，没有就写「无签名变更/不改行为」
- `## 测试`：跑了什么命令、结果；新增用例列要点
- `## 结果`（有基准时）：改动前后对比表 + 基准文件位置
- `## 改动文件` / `## 提交`（可选）：文件列表、`hash + subject` 列表

## 写作要求

- 只写实际做了什么，不写放弃的方案
- 不出现本机内容：Docker、本机耗时、内嵌脚本；复现脚本提交成仓库文件再引用
- 行文短，没废话；行为变化和边界条件写清楚
