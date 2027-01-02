# GreenTeaSkills

通用技能。目录名和 `SKILL.md` 的 `name` 使用 `gt-` 前缀，安装到一起时不会和同名技能冲突。

- `skills/gt-framework-design` — 设计、实现、审阅或修改给调用方的框架、库、SDK、DSL、CLI 或共享 API，以及在这些路径上新增或修改默认值、兜底、静默替换、校验分支：先定用法契约，按误用后果和失败时机决定校验，缺必需输入就失败关闭，不为违约加补偿。
- `skills/gt-change-hygiene` — 提出、设计或编辑已有代码的改动、回应 review，或碰到另一层也会解释的值、标记、解析、序列化、校验：先查发布线，每个改动开始时向用户确认一次兼容策略，改完审查 diff，源码只留最终设计，规则单点、取值正交。
- `skills/gt-test-isolation` — 编写、修改或评审测试时保证隔离性、独立性和局部可读性；不因重复代码牺牲测试隔离。
- `skills/gt-code-shape` — 写、改、审代码、分析改进方案或检查项目/代码组织时保持形状精简：去掉无语义间接层，按职责拆合文件，只为共享语义抽 helper；注释和常量分别交给 gt-comment-cleanup 和 gt-constant-extraction；GoFrame 专属目录布局归 gt-goframe-project。
- `skills/gt-constant-extraction` — 编写、修改或审阅时，改动碰到字符串或数字字面量（含改动行上原有的）：先盘点，再判断是否提取为常量，以及放在哪、怎么命名。
- `skills/gt-comment-cleanup` — 清理或审查注释（审代码/diff 时、每次改动后涉及到的）：代码足够清晰就不写注释；删复述、历史、过时内容，只留代码看不出来的约束和原因。
- `skills/gt-output-style` — 统一回复写法：先给结论，位置紧跟关键代码片段，不写过程废话；PR 审查先给总结论，问题按严重程度排序。
- `skills/gt-pr-review-comment` — GitHub PR 评审评论与作者回复的写法：审查前先给用户中文「问题-方案速览」（来源核实、关键改动、落差存疑）；审完 PR 主动问是否生成评论，先展示全文给用户确认再发布；公开评论中英双语两段（先中文后英文、空行分隔、无语言标签、各自完整）；审查评论一句总述、每条一段（是什么/在哪/怎么改）、同一信息只写一次、小项合并、200~600 字、自包含不引用对话前情；回复审阅意见按文件归组、标明 commit、写验证段；通过时先问是否以 Approve 提交，回复后问是否 resolve 已处理 thread。
- `skills/gt-pr-doc` — 写本机 PR 文档（`PR-<slug>.md`，兼作 PR 描述）和待办（`TODO-PR-<slug>.md`）：`## Title` 代码块放英文 commit 风格标题、正文中文；固定章节背景/变更/兼容性/验证/影响/测试/改动文件/提交；性能基准用一行一场景的箭头表；贴 GitHub 正文去掉标题块；只写实际做了什么，不写本机内容和放弃的方案。
- `skills/gt-go-linux-env` — 宿主是 Windows/macOS 或工具链不完整时，在 Linux 容器里跑 Go 编译、测试、-race、基准、覆盖率：先探测宿主能力，快检查留本机、容器只做本机做不了的；挂模块缓存 + TZ + MSYS_NO_PATHCONV，环境类失败先在基线复跑再归因。
- `skills/gt-network-proxy` — 外网 HTTPS 需本地代理或大陆线路差（含限流）时的排障流程：网络不畅先问用户一次是否走代理，探针确认后只给失败命令加 HTTP(S)_PROXY（cargo/pip 等同样适用），不认环境变量的包管理器用自身配置或镜像源，git 优先 SSH 或单命令 -c http.proxy，Go 用 GOPROXY/离线缓存；不写死地址和凭据。
- `skills/gt-reference-sources` — 需要借鉴或对照外部实现时优先用本地源码：记忆里已登记的直接命中；没有先问用户，确需拉取就在仓库外浅克隆并登记路径/版本；引用带 file:line，不把参考源码放进项目。
- `skills/gt-goframe-project` — 设计、开发或审阅基于 GoFrame 的业务项目时的规范：gf init 骨架与启动装配、controller/service/logic 分层与 gf gen 流程、api/v1 Req/Res 实体、gdb dao/do/entity 用法、SQL 表设计、gredis 用法、业务错误码；框架行为以源码为准，源码位置未登记先问开发者并记入项目记忆；不适用于 GoFrame 框架本身。
- `skills/gt-code-style` — Go 代码风格默认值：命名表意完整、禁用匿名结构体、不把 func 作为参数传入、不给 func 变量/字段持有（闭包只在调用点原地使用）、删除没必要的边界兜底（fail fast）、配置只读配置文件不用环境变量覆盖；薄封装与注释分别交给 gt-code-shape 和 gt-comment-cleanup。

## 场景路由

| 场景 | Skill |
| --- | --- |
| 设计、实现、审阅或修改给调用方的框架、库、SDK、DSL、CLI 或共享 API；在这些路径上新增或修改默认值、兜底、静默替换、校验分支 | `gt-framework-design` |
| 提出、设计或编辑已有代码的改动、回应 review，或碰到另一层也会解释的值、标记、解析、序列化、校验 | `gt-change-hygiene` |
| 编写、修改或评审测试 | `gt-test-isolation` |
| 写、改、审代码或分析改进方案时的 helper、文件拆合，检查项目/代码组织（GoFrame 专属目录布局归 gt-goframe-project） | `gt-code-shape` |
| 清理或审查注释，含审代码/diff 和每次改动后涉及的注释 | `gt-comment-cleanup` |
| 编写、修改或审阅时改动碰到字符串或数字字面量，含改动行上原有的 | `gt-constant-extraction` |
| 所有用户可见回复，含 PR 审查输出 | `gt-output-style` |
| 审 GitHub PR，给 GitHub PR 发或改审察评论（含补充审查、PATCH 修改），或作为 PR 作者回复审阅意见 | `gt-pr-review-comment` |
| 写或修改 PR 文档（PR-<slug>.md）、PR 描述或 TODO-PR-<slug>.md | `gt-pr-doc` |
| Go 验证需要 Linux 语义、-race、CI 对齐或可复现基准 | `gt-go-linux-env` |
| git/gh/curl/下载命令或语言包管理器（cargo/pip/npm/Go/Maven…）因网络代理失败、限流或网络不畅 | `gt-network-proxy` |
| 需要借鉴或对照外部库、框架、协议实现 | `gt-reference-sources` |
| 设计、编写、修改或审阅 GoFrame 业务项目的 controller/service/logic、api/v1、dao/do/entity、SQL 表设计、redis、错误码，或判断 GoFrame 框架行为 | `gt-goframe-project` |
| 编写、审阅或提议 Go 代码改动时的命名、结构体定义、helper 形态、func 变量/闭包、错误兜底/默认分支、配置读取 | `gt-code-style` |

多个场景可以同时适用。项目专属 skill 安装后补进项目自己的 CLAUDE.md 路由。

