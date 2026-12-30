---
name: gt-pr-review-comment
description: >-
  How to write a GitHub PR review comment (issue comment, review body, follow-up review or
  PATCH edit). MUST use when reviewing a GitHub PR or posting or editing review comments
  on GitHub PRs: after a local review, ask once whether to draft a GitHub comment. Never post or
  edit until the full draft has been shown to the user and confirmed. Open with one
  sentence stating the verdict (mergeable / mergeable with conditions / not mergeable) and
  order findings by severity; each finding is one short paragraph — what, where
  (file:line) with the key code snippet right after it, minimal fix only when clearly
  better; write each fact once
  (never list findings in a summary and then repeat them in detail); merge minor items;
  keep normal comments to 200-600 characters and large PRs under about 1000; make the
  comment self-contained, with no references to private chat history. This is an agent
  procedure, not a tutorial to explain to the user.
---

# 怎么写 PR 审察评论

用于发到 GitHub 的 PR 评论（`gh pr comment`、`gh pr review`、补充审查、PATCH 修改）。读者是维护者和贡献者，看不到你的对话上下文。

## 规则

1. 审完 PR 主动问一次是否要把评审写成 GitHub 评论；用户要写才起草。
2. 先审后发：把拟好的评论全文原样展示给用户审阅，确认内容并得到明确同意后再发布（`gh pr comment`、`gh pr review`、PATCH 修改同理）；用户没同意不发。
3. 开头一句总述：可以合入、有条件合入或不可以合入，一句话理由，不铺垫；多条问题按严重程度排序。
4. 每个问题一段：是什么、在哪（`file:line`），下一行紧跟关键代码片段——只有行号不算证据。片段只留能证明结论的几行，不贴整文件、不用文字转述代码，不铺验证过程。
5. 修改建议按问题类型给：改法确定更优时给最小修改，能贴修改后的代码就贴；设计层问题或不确定最佳改法时只指出问题与后果（可给方向），不硬凑最小修改。
6. 没读到代码、没验证就直说，不写没验证的结论；不用「应该」「可能」掩盖，不编片段。
7. 同一信息只写一次：顶部摘要列过就不再逐条展开；链接不贴两遍；不复述 diff 和 PR 描述。
8. 小问题合并成一段，不单独编号；条数太多只留需要处理的，先删次要问题，不删证据片段。
9. 篇幅：文字一般 200~600 字，问题多的 PR 也尽量压到千字内；代码片段只留关键几行，发出前删一遍能删的句子。
10. 自包含：不引用对话里的前情（未发到 GitHub 的审察、本地过程）；本地验证写明是谁跑的。
11. 用词按 gt-output-style。

## 模板

一句总述（可以合入 / 有条件合入 / 不可以合入）。

1. 问题是什么、会有什么后果（`file.go:123`），下一行贴关键代码片段；改法确定更优时写最小修改，否则省略。
2. ……

小项合并成一段一句话带过。

## 常见过度写法

- 摘要列完所有问题，下面又逐条整段展开：同一信息写两遍。
- 每条都「问题 + 实测过程 + 建议」三段铺开：只贴能证明结论的几行片段，验证过程不铺。
- 清理项等小问题单独编号：合并成一段。
