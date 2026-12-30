---
name: gt-goframe-project
description: >-
  GoFrame business project conventions: project skeleton and startup wiring,
  controller/service/logic layering with the gf gen workflow, api/v1
  request/response entities, gdb dao/do/entity access, SQL table design,
  gredis usage, and business error codes. MUST use when designing, writing,
  editing, or reviewing code, or answering GoFrame framework behavior
  questions, in a GoFrame business project. Not for developing the GoFrame
  framework itself.
---

# GoFrame 业务项目开发规范

## 框架源码

- 涉及 GoFrame 框架行为时以源码为准，不凭记忆猜；源码位置先用记忆或项目文档里已登记的，未登记就主动问开发者，得到位置后记入项目记忆。
- 源码的获取、留存和引用格式按 gt-reference-sources。

## 分层

- 新项目骨架由 `gf init` 生成基线（`api/`、`internal/{cmd,consts,controller,dao,model,service}`、`hack/`、`manifest/`、`resource/`）；本规范的 logic 分层、`internal/database/generate`、`internal/boot` 在其上替换/扩展。
- controller 只做一行转发 `service.X().Method(ctx, req)`，不写业务、不碰 dao/entity。
- service 是生成接口（`gf gen service`），实现在 logic 的 `sXxx`，由 `init()` 中 `service.RegisterXxx(&sXxx{})` 注册；logic 是唯一业务层，单表操作直接链式使用生成的 dao。
- 手写数据访问层 `database/daos` + `database/rows` 是通用设计：查询出现联表/聚合或需要跨模块复用时引入——`daos` 放 ctx 为第一参数的包级函数，返回 rows/entity 与 error（错误由调用方映射业务码），返回 slice 时 nil 归一化为空切片；`rows` 放联表/聚合投影的行类型，可带 json tag 直接充当 API 响应项。不要在 logic 里堆复杂查询，也不要另起 repository 层。示例见 `examples/daos.md`。

- 后台长驻模块（推送、调度、接收等）放 `internal/modules/<name>/`，暴露 `Start(ctx)`，由 `internal/boot` 的 `init()` 启动。

服务目录组织：

```
<service>/
  main.go
  config.yaml                  # 配置只读配置文件，不用环境变量覆盖
  api/<模块>/{<模块>.go, v1/}   # 聚合接口生成；v1 手写 Req/Res
  internal/
    boot/                      # init 副作用：驱动空导入、LogDuplicates、启动 modules
    cmd/                       # gcmd.Main、路由分组、中间件、Swagger
    consts/                    # 常量（cache 前缀、ctx key、tag 等）
    controller/<模块>/          # gf gen ctrl
    service/                   # gf gen service
    logic/<模块>/              # sXxx 业务实现与 init 注册
    exception/                 # apiError 错误码注册
    enums/                     # 服务专用枚举
    database/
      generate/                # gf gen dao 输出（hack/config.yaml 的 path），含 dao/、dao/internal/、model/do/、model/entity/，勿手改
      daos/                    # 手写数据访问函数（ctx 第一参数，联表/聚合/跨模块复用）
      rows/                    # 手写投影行类型（联表/聚合结果，可带 json tag 充当 API 响应项）
    modules/<name>/            # 后台长驻模块（推送/调度/接收等）：暴露 Start(ctx)
  hack/config.yaml             # gf CLI 生成/构建参数
  sql/                         # 建表/变更 SQL
  resource/                    # 静态资源
```

多服务共享模块（go.work）：

```
<repo>/
  go.work
  <shared-module>/   # 跨服务共享：enums/、payload/、helper/resp/、models/ 等
  <service>/ <service>/ ...
```

服务专用枚举放 `internal/enums/`，跨服务共用的放共享模块。

## 代码生成

- `api/<模块>/<模块>.go`、`internal/controller`、`internal/service`、`internal/database/generate`（路径由 hack/config.yaml 的 path 指定）由 gf CLI 生成勿手改；新增接口 = 手写 `api/*/v1` → `gf gen ctrl` → controller 填转发 → 实现 logic → `gf gen service`；表变更后 `gf gen dao`。`api/*/v1`、`internal/logic`、`internal/cmd`、`internal/boot` 手写。
- gf 命令在服务模块根目录（hack/config.yaml 所在目录）执行；controller 生成布局为 `internal/controller/<模块>/{<模块>.go, <模块>_new.go, <模块>_v1_<method>.go}`，方法体是 `gerror.NewCode(gcode.CodeNotImplemented)` 骨架，手工填成一行 `return service.<模块>.<方法>(ctx, req)`，重新生成不覆盖已填的方法。
- 生成与构建参数配 `hack/config.yaml`：`gfcli.gen.dao`（`link`、`path: ./internal/database/generate`、`stdTime/withTime/clear/noModelComment`）、`gfcli.build`（产物名/平台/path），示例见 `examples/hack-config.md`。
- `internal/logic` 中 import 服务内 `api/*/v1` 统一无别名（`"<module>/api/x/v1"`，不写 `v1 "<module>/api/x/v1"`）：`gf gen service` 按 logic 文件的原始 import 字符串收集去重，同一 logic 包混用两种写法会把两条同路径 import 都写进生成的 service 文件，直接重复 import 编译失败。

## 启动装配

- `main.go` 空导入 `internal/logic`（由 `gf gen service` 自动维护）后 `cmd.Main.Run(gctx.GetInitCtx())`。
- `internal/cmd` 空导入 `internal/boot`、`group.Bind` 各 controller 的 `NewV1()`、挂 `ghttp.MiddlewareHandlerResponse`。
- `internal/boot` 的 `init()` 做启动副作用（驱动空导入、`exception.LogDuplicates(ctx)`、后台任务启动）。
- 骨架见 `examples/boot.md`。

## api/v1 实体

- 一文件一对 Req/Res，结构体 `操作+Req/Res`；Req 嵌 `g.Meta` 声明 path/method/tags/summary，需鉴权加 `login:"true"`；字段带 `json`（camelCase）/`dc`/`v` 标签。
- 对象响应结构体嵌 `g.Meta` 声明 `mime:"application/json"`。
- 列表响应用切片别名（`type XxxRes = []*XxxItem`），不包 list 字段；分页/范围列表复用泛型响应体 `PageDataRes[T]`/`RangeDataRes[T]`/`CounterRes`（见 `examples/resp.md`）。
- 状态/类型用枚举（写法见 `examples/enums.md`），业务数据用强类型结构，不用裸 string/int。

## gdb / dao

- 带 `deleted_at` 的表依赖 ORM 自动软删除过滤，查询不手写 `deleted_at` 条件；需要物理删除用 `Unscoped().Delete()`。
- 读 entity、写 do，do 不放进 API 响应；do 字段为 `any`，无编译期类型校验，赋值类型须匹配列类型；统一 `Data(&do.Xxx{...}).OmitNil()` 局部更新（不用 OmitEmpty）；`created_at/updated_at/deleted_at` 由 gdb 自动维护不赋值；显式置 NULL 用 `g.Map{"col": nil}` 或 `gdb.Raw("NULL")`；状态/类型赋枚举 `.Code()` 字符串。
- 批量插入用 `[]*do.Xxx`；do 的 `g.Meta orm:"table:...,do:true"` 自带表名，无需 `.Table()`。

## SQL 表设计

- 字符串列默认 `VARCHAR(255)`，不按内容预估缩短为 `VARCHAR(16)` 之类，除非明确指定其他长度。
- 单字段唯一索引写成列上的行内 `UNIQUE`，复合唯一才用表级 `UNIQUE KEY`。

## gredis

- Redis 只存字节；struct/map/slice 参数会被自动 JSON 序列化（`[]byte` 原样），已是 JSON 字符串的不要再序列化一次。
- 命令按数据形状选：单值 `Set/Get`；哈希 `HSet/HGet`，未知字段集合 `HGetAll`，已知字段 `HMGet`（按位置、无字段名）；用 `HSet` 不用已废弃的 `HMSet`。
- 读取用 gvar：缺失键返回 nil gvar，先 `IsNil()`；JSON 对象/数组字符串可 `Scan/Struct/Structs`；`HGetAll` 的 map 形态不能整体映射为实体切片，需取字段值逐条映射；嵌套字段用 gjson 取；数值转字段名读写两侧统一 `gconv.String`。
- 单 key `Set` 天然原子；多命令原子用 pipeline/MULTI/Lua，不做手工临时 key 补偿；能一次取回（MGet/HMGet/HGetAll）不循环单取。
- 底层错误记日志不透传客户端；注意对 key 用错命令的 WRONGTYPE；key 集中常量化、统一前缀，临时数据设 TTL，只增不减的结构要有清理策略。

## 错误码

- 每个服务 `internal/exception` 用 `apiError(code, msg)` 注册业务码，boot 启动时调 `exception.LogDuplicates(ctx)` 查重，实现见 `examples/exception.md`；业务码不用 HTTP 风格，各服务独占号段、跨服务不撞码。
- logic 中先 `g.Log().Errorf` 记底层错误，再 `gerror.NewCode(exception.Xxx)` 返回；禁止把 `gerror.Wrap` 直接返回给 API（会变成通用 code 50 且泄露内部错误文本）。
- 用户可见消息写在码定义里，调用处不覆盖；具体业务校验拆专属码，失去引用的通用码即删。

## 示例

- `examples/boot.md` — main / cmd / boot 启动装配骨架
- `examples/daos.md` — daos 联表聚合函数与 rows 投影行类型
- `examples/enums.md` — 枚举类型标准形态（Code/Desc/Check/EnumItems）
- `examples/exception.md` — 错误码注册与启动查重实现
- `examples/hack-config.md` — hack/config.yaml 的 build 与 gen.dao 配置
- `examples/resp.md` — 分页/范围/计数泛型响应体
