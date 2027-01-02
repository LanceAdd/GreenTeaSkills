---
name: gt-pr-review-comment
description: >-
  How to write a GitHub PR review comment (issue comment, review body, follow-up, PATCH
  edit) and reply to review findings as the PR author. MUST use when reviewing or commenting
  on GitHub PRs, or replying to reviewers after addressing findings: ask once whether to
  draft a comment; never post or edit until the full draft is shown to the user and
  confirmed. Write public comments as two complete blocks — Simplified Chinese first, then
  English, blank-line separated, no language labels; paths, commands, identifiers and
  @mentions stay identical in both. A review comment opens with a one-sentence verdict
  (mergeable / mergeable with conditions / not mergeable), findings ordered by severity,
  each a short paragraph — what, where (file:line) with the key code snippet right after
  it, minimal fix only when clearly better. A reply names the commits that address the
  findings, groups changes by file, and lists the verification actually run. Write each
  fact once per language; merge minor items; keep normal comments to 200-600 characters
  per language; make the comment self-contained. This is an agent procedure, not a
  tutorial to explain to the user.
---

# 怎么写 PR 审察评论

用于发到 GitHub 的 PR 评论：审查评论（`gh pr comment`、`gh pr review`、补充审查、PATCH 修改），以及 PR 作者回复审阅意见。读者是维护者和贡献者，看不到你的对话上下文。

## 规则

1. 审完 PR 主动问一次是否要把评审写成 GitHub 评论；用户要写才起草。
2. 先审后发：把拟好的评论全文原样展示给用户审阅，确认内容并得到明确同意后再发布（`gh pr comment`、`gh pr review`、PATCH 修改同理）；用户没同意不发。
3. 公开评论写中英双语两段：先简体中文、后英文，中间空行分隔，不加 `[EN]`/`[ZH]` 等语言标签或分割线；两段各自完整表达同一内容，不一边详细一边摘要；文件路径、行号、命令、代码标识符和 `@mention` 两段保持原样。
4. 审查评论开头一句总述：可以合入、有条件合入或不可以合入，一句话理由，不铺垫；多条问题按严重程度排序。
5. 每个问题一段：是什么、在哪（`file:line`），下一行紧跟关键代码片段——只有行号不算证据。片段只留能证明结论的几行，不贴整文件、不用文字转述代码，不铺验证过程。
6. 修改建议按问题类型给：改法确定更优时给最小修改，能贴修改后的代码就贴；设计层问题或不确定最佳改法时只指出问题与后果（可给方向），不硬凑最小修改。
7. 没读到代码、没验证就直说，不写没验证的结论；不用「应该」「可能」掩盖，不编片段。
8. 同一信息只写一次（双语时每种语言内各自只写一次）：顶部摘要列过就不再逐条展开；链接不贴两遍；不复述 diff 和 PR 描述。
9. 小问题合并成一段，不单独编号；条数太多只留需要处理的，先删次要问题，不删证据片段。
10. 篇幅：文字一般 200~600 字（双语按单语言计），问题多的 PR 也尽量压到千字内；代码片段只留关键几行，发出前删一遍能删的句子。
11. 自包含：不引用对话里的前情（未发到 GitHub 的审察、本地过程）；本地验证写明是谁跑的（PR 作者本人跑的省略主语即可）。
12. 用词按 gt-output-style。

## 模板

### 审查评论

一句总述（可以合入 / 有条件合入 / 不可以合入）。

1. 问题是什么、会有什么后果（`file.go:123`），下一行贴关键代码片段；改法确定更优时写最小修改，否则省略。
2. ……

小项合并成一段一句话带过。

### 回复审阅意见（PR 作者侧）

没有 verdict 总述；按文件归组写改了什么，不复述原问题；未处理的条目单独列，不混进「已处理」。

```
@审阅者 感谢审阅，行内问题已全部处理（commit <hash>；他人或别的提交处理的写明）：

- <文件>：<改了什么>
- ……

验证：<实际跑过的检查>
```

## 常见过度写法

- 摘要列完所有问题，下面又逐条整段展开：同一信息写两遍。
- 每条都「问题 + 实测过程 + 建议」三段铺开：只贴能证明结论的几行片段，验证过程不铺。
- 清理项等小问题单独编号：合并成一段。
- 回复审阅意见时先复述 reviewer 原话再回「已改」：直接写改了什么。
