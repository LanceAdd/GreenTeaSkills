---
name: gt-pr-review-comment
description: >-
  How to write a GitHub PR review comment (issue comment, review body, follow-up, PATCH
  edit) and reply to review findings as the PR author. MUST use when reviewing or commenting
  on GitHub PRs, or replying to reviewers after addressing findings: start a review with a
  short user-facing digest of the problem and the solution; ask once whether to draft a
  comment; never post or edit until the full draft is shown to the user and confirmed.
  Write public comments as two complete blocks — Simplified Chinese first, then
  English, blank-line separated, no language labels; paths, commands, identifiers and
  @mentions stay identical in both. A review comment opens with a one-sentence verdict
  (mergeable / mergeable with conditions / not mergeable), findings ordered by severity,
  each a short paragraph — what, where (file:line) with the key code snippet right after
  it, minimal fix only when clearly better. A reply names the commits that address the
  findings, groups changes by file, and lists the verification actually run. Ask before
  submitting an approval for a mergeable verdict and before resolving addressed review
  threads after a reply. Write each fact once per language; merge minor items; keep
  normal comments to 200-600 characters per language; make the comment self-contained.
  This is an agent procedure, not a tutorial to explain to the user.
---

# 怎么写 PR 审察评论

用于发到 GitHub 的 PR 评论：审查评论（`gh pr comment`、`gh pr review`、补充审查、PATCH 修改），以及 PR 作者回复审阅意见。读者是维护者和贡献者，看不到你的对话上下文。

## 规则

1. 审查 PR 时先给用户一份「问题-方案速览」（给用户的中文回复，不贴进 GitHub 评论）：一句话说清要解决什么问题、怎么解决；问题来源（issue/描述/commit）并在 base 代码上核实是否成立（file:line）；方案机制一两句 + 关键 file:line 和短片段，区分核心改动与顺带重构；作者验证了什么、描述与 diff 的落差和未覆盖点——这些直接作为 review 重点。
2. 审完 PR 主动问一次是否要把评审写成 GitHub 评论；用户要写才起草。
3. 先审后发：把拟好的评论全文原样展示给用户审阅，确认内容并得到明确同意后再发布（`gh pr comment`、`gh pr review`、PATCH 修改同理）；用户没同意不发。
4. 审查结论为「可以合入」时，确认草稿时顺带问一次：发普通评论，还是以 Approve 审查提交；选 Approve 就按「发布与收尾」的命令用同一份已确认文本提交。「有条件合入」「不可以合入」只发评论，不 Approve；不 Approve 时也不给 PR 贴 `bot-approved` 之类的通过标签（那是自动审察 bot 的）。
5. 回复审阅意见发布后，主动问一次是否把本轮已处理的 review thread 标为 resolved；确认后只对本轮实际处理过的条目（路径/行号能对上）按「发布与收尾」的命令逐条 resolve，未处理或部分处理的不动；resolved 只是收尾，不等于通过，仍需审阅者重新 review；权限不足被 GitHub 拒绝时如实报告，不绕过。
6. 公开评论写中英双语两段：先简体中文、后英文，中间空行分隔，不加 `[EN]`/`[ZH]` 等语言标签或分割线；两段各自完整表达同一内容，不一边详细一边摘要；文件路径、行号、命令、代码标识符和 `@mention` 两段保持原样。
7. 审查评论开头一句总述：可以合入、有条件合入或不可以合入，一句话理由，不铺垫；多条问题按严重程度排序。
8. 每个问题一段：是什么、在哪（`file:line`），下一行紧跟关键代码片段——只有行号不算证据。片段只留能证明结论的几行，不贴整文件、不用文字转述代码，不铺验证过程。
9. 修改建议按问题类型给：改法确定更优时给最小修改，能贴修改后的代码就贴；设计层问题或不确定最佳改法时只指出问题与后果（可给方向），不硬凑最小修改。
10. 没读到代码、没验证就直说，不写没验证的结论；不用「应该」「可能」掩盖，不编片段。
11. 同一信息只写一次（双语时每种语言内各自只写一次）：顶部摘要列过就不再逐条展开；链接不贴两遍；不复述 diff 和 PR 描述。
12. 小问题合并成一段，不单独编号；条数太多只留需要处理的，先删次要问题，不删证据片段。
13. 篇幅：文字一般 200~600 字（双语按单语言计），问题多的 PR 也尽量压到千字内；代码片段只留关键几行，发出前删一遍能删的句子。
14. 自包含：不引用对话里的前情（未发到 GitHub 的审察、本地过程）；本地验证写明是谁跑的（PR 作者本人跑的省略主语即可）。
15. 用词按 gt-output-style。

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

## 发布与收尾

- 通过并获准 Approve：`gh pr review <n> --approve --body-file <已确认的评论文件>`，正文就是确认过的那份评论。
- 回复审阅意见并获准 resolve thread：先列出 thread，再根据获准的条目 id 逐条 resolve。

```bash
gh api graphql -f query='query { repository(owner: "OWNER", name: "REPO") { pullRequest(number: N) { reviewThreads(first: 100) { nodes { id isResolved path comments(first: 1) { nodes { author { login } } } } } } } }'
gh api graphql -f query='mutation { resolveReviewThread(input: {threadId: "THREAD_ID"}) { thread { isResolved } } }'
```

## 常见过度写法

- 摘要列完所有问题，下面又逐条整段展开：同一信息写两遍。
- 每条都「问题 + 实测过程 + 建议」三段铺开：只贴能证明结论的几行片段，验证过程不铺。
- 清理项等小问题单独编号：合并成一段。
- 回复审阅意见时先复述 reviewer 原话再回「已改」：直接写改了什么。
