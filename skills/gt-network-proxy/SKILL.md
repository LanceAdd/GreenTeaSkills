---
name: gt-network-proxy
description: >-
  How to get network commands working on a host whose outbound HTTPS goes
  through a local proxy, without hard-coding one machine's setup. MUST use when
  git clone/fetch/push, curl, gh, WebFetch, or a package download fails with
  connection reset, timeout, TLS/schannel handshake errors, or dial failures,
  even when the user never mentions a proxy. Do this: identify which transport
  is failing first; probe the proxy with one request; set HTTP_PROXY/HTTPS_PROXY
  only for the failing command; prefer SSH for git remotes when it works; use
  GOPROXY or an offline module cache inside containers; verify and retry once
  before switching strategy; keep credentials and proxy addresses out of
  repositories and persistent config.
---

# 怎么让网络命令在代理环境下跑通

目标：宿主机外网 HTTPS 必须走本地代理时，让 git / gh / curl / 下载类命令稳定跑通；不把某台机器的代理地址固化成唯一方案。

1. **先判定是哪条传输在失败。** `Connection was reset` / `Timeout` 多为 HTTPS 出不去；`schannel: failed to receive handshake` 是 Windows TLS 经代理握手失败（重试常可）；`dial tcp: lookup ...` 是 DNS/网络；SSH 层则是 host key 或 connection closed。先分 HTTPS 还是 SSH：GitHub 的 `git@github.com` SSH 往往可直连，HTTPS 才需要代理。
2. **先探针，再动命令。** `curl -x http://127.0.0.1:7890 -sI https://github.com --max-time 10` 返回 `HTTP/1.1 200 Connection established` 说明代理可用。代理地址从环境变量或用户配置里取，`127.0.0.1:7890` 只是默认示例，不要假定。
3. **只给失败的那条命令加代理。**
   ```bash
   HTTPS_PROXY=http://127.0.0.1:7890 HTTP_PROXY=http://127.0.0.1:7890 git fetch upstream master
   ```
   PowerShell 用 `$env:HTTPS_PROXY="http://127.0.0.1:7890"`。不要全局持久化，本地/内网访问用 `NO_PROXY` 排除。
4. **Git 的替代路径，按优先级选。** 远端能用 SSH 就换（`git@github.com:...` 直连，或临时 `git push git@github.com:owner/repo.git HEAD`）；必须走 HTTPS 时用环境变量，或单命令 `git -c http.proxy=http://127.0.0.1:7890 fetch ...`，不要写进全局 git config。`gh` CLI 走自己的 HTTPS API，同样受代理影响，失败先跑第 2 步探针。
5. **容器和 Go 模块下载不走 HTTP_PROXY，走 GOPROXY。** `GOPROXY=https://goproxy.cn,direct`；CI/离线验证优先挂宿主模块缓存 + `GOPROXY=off`（见 gt-go-linux-env）。Docker pull 用 Docker Desktop 自己的代理设置；容器内设置的 HTTP_PROXY 只影响容器内进程。
6. **失败处置顺序。** 探针确认代理可用 → 单命令加代理重试一次 → 仍失败就换路径（HTTPS→SSH、镜像源、离线缓存）→ 记录实际生效的路径。不要反复重试同一条失败命令；区分"代理没开"（探针失败）和"远端拒绝/握手抖动"（重试或换路）。
7. **边界。** 不在仓库、脚本或 commit 里写死代理地址与凭据；不把代理配置全局持久化，除非用户明确要求；诊断输出里的 URL 不带凭据。
