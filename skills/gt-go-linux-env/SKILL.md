---
name: gt-go-linux-env
description: >-
  How to run Go builds, tests, race detection, benchmarks, and coverage in a
  Linux container when the host is Windows or macOS, or when the host toolchain
  cannot race-build. MUST use whenever Go verification needs Linux semantics,
  -race, CI parity, or reproducible benchmarks, even when the user never
  mentions Docker. Do this: detect the host toolchain and module cache first
  and keep fast build/vet/gofmt checks on the host; mount the working tree and
  the host module cache into an official golang image with the project's TZ and
  GOPROXY=off; disable MSYS path conversion in Git Bash; treat CRLF gofmt
  output, bind-mount inotify failures, permission and case-sensitivity
  differences as environment issues; and re-run the unchanged baseline before
  blaming a change.
---

# 怎么在 Linux 容器里验证 Go 工程

目标：宿主是 Windows/macOS 或工具链不完整时，用官方 `golang` 镜像获得 Linux 语义的编译、测试、-race、基准和覆盖率。命令保持通用，不绑定某个仓库。

1. **先探测，再决定用哪条路。** `go version`、`go env GOMODCACHE`、`cc --version`。`-race` 需要 64 位 C 工具链；16/32 位 gcc（如 strawberryperl）会报 `unimplemented: 64-bit mode not compiled in`，此时 -race 必须进容器。本机能做的先本机做：`go build`、`go vet`、gofmt 便宜且快，省拉镜像和挂载开销。
2. **进容器的场景**：-race；Linux 独有语义（inotify、权限、符号链接、大小写敏感、进程与信号）；与 CI 对齐；需要固定核数的基准；宿主依赖包不可用。镜像 tag 取项目 `go.mod` 的 go 指令或 CI 矩阵，不写死。
3. **标准一次性模板**：
   ```bash
   MSYS_NO_PATHCONV=1 docker run --rm \
     -v "$PWD:/app" -w /app \
     -e TZ=Asia/Shanghai \
     -v "$(go env GOMODCACHE | sed 's|\\|/|g'):/go/pkg/mod" \
     -v go-build-cache:/root/.cache/go-build \
     -e GOFLAGS=-mod=mod -e GOPROXY=off \
     golang:1.25 go test ./...
   ```
   - Git Bash 必须 `MSYS_NO_PATHCONV=1`，否则 `-w /app` 被转成 Windows 路径。
   - 挂宿主模块缓存 + `GOPROXY=off`：离线复用已下载模块；缺依赖时去掉 `GOPROXY=off`（或换成代理），避免每次在容器里全量下载。
   - 构建缓存用命名卷，重复验证快一个量级。
   - TZ 跟随宿主或项目要求；依赖本地时区的用例没有它会失败。
4. **长跑、基准、覆盖率**：
   - 长跑用 `docker run -d` + 日志写到挂载目录；前台命令有工具超时，超时会带走容器。
   - 基准固定 `--cpus`/`GOMAXPROCS`，`-count` 取中位数；A/B 用同一镜像交错跑。
   - 覆盖率用 `go test -covermode=atomic -coverprofile=...`，profile 写到挂载目录再取回。
5. **通用环境坑：先假设是环境，不是回归。**
   - 容器默认 UTC，时区相关断言失败先加 TZ。
   - Windows 工作区 CRLF（core.autocrlf=true）会让 gofmt 把整包文件列为未格式化：`tr -d '\r'` 生成 LF 副本再判，或 `git ls-files --eol` 看真实行尾；git 提交会归一化，diff 无噪声。
   - Docker Desktop 的 Windows/macOS 绑定挂载：inotify/fsnotify 事件不可靠，watch 类测试在基线上也失败。
   - 权限、可执行位、符号链接、大小写敏感差异（Linux 敏感，Windows/macOS 默认不敏感）。
   - Linux 宿主上容器 root 写绑定目录会留下 root 属主文件；需要时加 `--user "$(id -u):$(id -g)"`。
6. **失败归属判定。** 先在未改动的基线（干净 worktree/commit）上跑同一命令：基线同样失败 = 环境问题，记为已知基线失败，不归因本次改动。基线通过、改动后失败才是回归；再区分 flaky（单跑/串行/重跑可复现性）与稳定失败。慢包默认超时表现为 `FAIL ... 600.011s`，是超时不是死锁，给 `-timeout`。汇报时把环境失败和代码失败分开列。
7. **边界。** 容器命令、本机耗时、镜像细节不写进项目的 PR/说明文档；不在容器里跑需要宿主 GUI、特权设备或大规模网络的用例，除非明确需要；不为一次验证搭 compose/脚本工程，命令模板够用。
