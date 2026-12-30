---
name: gt-comment-cleanup
description: >-
  How to clean up comments: code that is clear needs no comment, and a comment earns
  its place only by stating what the code cannot show. MUST use when asked to clean up,
  audit, or delete comments, when reviewing code or a diff that touches comments, or
  after every code edit while reviewing the comments the change touches — including one
  already next to the edited lines — even when the user never mentions comments. Do this:
  read each comment against what the code does now;
  delete restatements of the code or its names, change history, task references, and
  commented-out code; keep only a non-obvious constraint, ordering, platform or
  implementation difference, security boundary, or the reason behind a surprising
  implementation; when a comment compensates for unclear naming or structure, clarify
  the code first, then re-judge the comment. Never delete a documentation comment that
  is the public API contract. This is an agent procedure, not a tutorial to explain to
  the user.
---

# 怎么清理注释

代码能自证的地方不写注释；注释只装代码装不下的信息。

1. 逐条读注释，对照它解释的代码现在做什么。注释与代码不一致时，先查清注释是否记录了代码应当满足的约束：只是过时的描述就删或改写；约束仍有效，保留并单独报告，不静默删掉。
2. 删：复述代码、复述函数名或参数名、把下一行换种说法、变更历史（「改为」「修复」）、任务或工单引用、注释掉的代码、过时的说明。
3. 留：代码看不出来的非显然约束、顺序、并发与锁的规则、平台或实现差异、安全边界、外部系统行为、奇怪写法的原因（workaround 及其原因）。
4. 注释在弥补命名或结构问题时，先把代码改清楚，再判断注释是否还需要；命名清楚后能删就删。
5. 需要的注释只写代码看不出来的：约束、原因、坑、约定。写 why，不写 what；能写成一行就不写两行。
6. 公开 API 的文档注释是对调用方的契约，不按内部注释处理；代码清晰不代表契约可以省略。
7. 不动生成代码、第三方代码、工具指令（构建标签、lint 抑制）、许可证头，以及注释里明确标出的保留区；不为了删注释改变代码行为。
8. 收尾：跑测试和静态检查；审 diff，确认没有删掉唯一记录某条约束的注释。

## 判定

- 想问「这行要不要留」时：删掉它，只读代码还懂吗？懂就删。
- 注释在解释代码为什么这样写：留；在解释代码是什么：删。
- 注释提醒一个隐蔽 bug：先修代码或补测试，再删。
- 拿不准时，代码优先；注释是负债。

## 例子

- 删：`// 增加计数`、复述函数名、`// 修改为使用新接口`、注释掉的旧实现。
- 留：锁必须在读配置之前拿到；这个分支是 Windows 路径分隔符。
