---
name: gt-network-proxy
description: >-
  How to get outbound network commands working when host egress is unreliable —
  behind a local proxy or on a slow mainland route — without hard-coding one
  machine's setup. MUST use when any network command or tool (git, curl, gh,
  ssh, any language package manager, container pull, WebFetch) fails with
  connection reset, timeout, TLS/schannel handshake errors, DNS or dial
  failures, proxy errors such as 407 or connection refused, or throttling
  (429 or rate-limit responses) — even when the user never mentions a proxy;
  also when the user asks to route a command through the local proxy, and
  whenever network access is noticeably slow or stalls, to ask once whether to
  use a proxy. Not for other remote-side failures (HTTP 4xx/5xx, auth, missing
  repository): those are not transport problems. Do this: separate transport
  failures from remote ones; ask the user once for a proxy when none is
  configured; probe it once; add HTTP(S)_PROXY only to the failing command;
  tools that ignore env vars use their own proxy config, slow registries use a
  mirror; verify, retry once, then switch route; keep proxy addresses and
  credentials out of repositories and persistent config.
---

# 怎么让网络命令在代理环境下跑通

目标：宿主机出网不可靠（本地代理或大陆线路）时，让任意网络命令和包管理器跑通；不把某台机器的代理地址固化成唯一方案。

1. **先分传输层和远端。** 只有传输层失败归这里：`Connection was reset` / `Timeout` → HTTPS 出不去；`schannel: failed to receive handshake` → Windows TLS 经代理握手失败（重试常可）；`dial tcp: lookup ...` → DNS（经代理的命令由代理解析目标域名，可绕过本地 DNS）；SSH 层则是 host key 或 connection closed。远端 4xx/5xx、认证失败、仓库不存在不加代理，不是本技能要修的问题；例外是 429 或 rate-limit 响应——先原样重试一次，仍限流就换路：代理换出口 IP，或换镜像源。
2. **拿到地址，探针一次，再动命令。** 地址先从环境变量或用户配置取，`127.0.0.1:7890` 只是示例，不要假定；网络反复不通或明显变慢、又找不到代理配置时，主动问用户一次：有没有本地代理、这次用不用。`curl -x http://127.0.0.1:7890 -sI https://github.com --max-time 10` 返回 `HTTP/1.1 200 Connection established` 即代理可用；只支持 socks 时用 `-x socks5://...`。
3. **按工具类别处置，每步验证后再进下一步。**
   - 认标准代理环境变量的（git、curl、wget、gh、cargo、pip、bundler…）→ 只给失败的那条命令前置 `HTTPS_PROXY`/`HTTP_PROXY`；curl 只认小写 `http_proxy`，大小写都设最稳；内网用 `NO_PROXY` 排除；不全局持久化。
   - 不认的（Maven 的 `settings.xml`、Gradle 的 `gradle.properties`、Docker 守护进程、部分 npm 版本）→ 在各自配置里写代理。
   - registry 慢或不可达 → 镜像源与代理并列：Go `GOPROXY=https://goproxy.cn,direct`，cargo `[source.crates-io] replace-with` 配稀疏索引镜像，pip `index-url`，npm `registry`，Maven/Gradle 用 mirror。
   - git 远端能用 SSH 就换（`git@github.com` 通常直连）；必须走 HTTPS 时用单命令 `git -c http.proxy=...`，不写全局 git config。
4. **容器和离线。** 容器内设的 `HTTP_PROXY` 只影响容器内进程；模块下载优先挂宿主模块缓存 + `GOPROXY=off`（见 gt-go-linux-env）；Docker pull 用 Docker Desktop 的代理设置。
5. **处置纪律。** 同一命令加代理最多重试一次，再换路径；区分"代理没开"（探针失败）与"远端拒绝/抖动"（重试或换路）；记录实际生效的路径。WebFetch 这类 harness 工具不在命令层修：探针确认网络层后，换可执行路径或替代数据源。
6. **边界。** 不在仓库、脚本或 commit 里写死代理地址与凭据；不全局持久化代理配置，除非用户明确要求；诊断输出里的 URL 不带凭据。
