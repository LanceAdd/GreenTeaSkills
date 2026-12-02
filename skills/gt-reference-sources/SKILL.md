---
name: gt-reference-sources
description: >-
  How to reuse local reference source code instead of re-fetching libraries when
  a task needs to compare with or learn from another implementation. MUST use
  when a design borrow, behavior comparison, adapter, protocol question, or "how
  does X do it" task needs an external library or framework, even when the user
  never mentions reference sources. Do this: check project memory or CLAUDE.md
  for a registered local checkout first; if none is known, ask the user once for
  a local clone before searching the web or cloning; when a clone is unavoidable,
  shallow-clone into a references directory outside the project and record path,
  version, and commit; cite file:line from the local source; never vendor the
  reference into the project repository.
---

# 怎么优先使用本地参考源码

目标：需要借鉴或对照外部实现时，先用本地已有源码，避免重复联网、代理问题和版本漂移；没有本地源码时先问，再决定怎么获取。

1. **先查已登记的本地参考。** 项目记忆、CLAUDE.md 或 AGENTS.md 里通常记录了已知的本地克隆位置（如项目外的 references/ 目录）。命中就直接读，不要重新 clone 或先去搜网页。
2. **没有登记就先问一次。** 问用户：这个库/框架有没有本地源码或克隆可参考、路径在哪。用户给出路径就用；明确没有再进行第 3 步。不要未经询问就 clone 或改用网页搜索。
3. **必须拉源码时放在仓库外。** 浅克隆到项目外的参考目录（如与项目平级的 references/<name>-<version>），保留 tag 和 .git，固定到指定版本或 commit；不要 clone 进项目目录，不要把参考源码提交进仓库。
4. **用完登记回记忆。** 把路径、版本/commit、这次用到的关键文件记进项目记忆（reference 类）；下次同类任务直接命中，不再重复询问。
5. **引用方式。** 结论里用 file:line 指向本地源码；说明参考版本与项目依赖版本的差异，不凭记忆描述实现。
6. **边界。** 参考不等于复制：不把第三方代码整段搬进项目（许可证/版权），只提炼做法并按项目风格实现；项目依赖版本与本地参考不一致时，以项目实际版本为准重新核对。
