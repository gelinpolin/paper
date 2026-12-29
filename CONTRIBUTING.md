# Contributing to Paper

感谢你愿意改进 Paper！无论是 bug 报告、文档修正、测试补充还是新功能 PR 都很欢迎。提交前请先搜索现有 Issues/PR，避免重复工作。

Paper 是一个原生、源码优先的 Markdown 编辑器：Go + [MyGo Native UI](https://github.com/egoist/mygo)，编辑体验采用 Live Preview。**Markdown 源缓冲区是唯一权威文档**；解析树、投影、装饰、布局缓存和渲染控件都是可丢弃的派生状态。

## 开始之前

- 阅读 [README.md](README.md)、[AGENTS.md](AGENTS.md)、[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)、[docs/PROJECT_STATE.md](docs/PROJECT_STATE.md)、[docs/ROADMAP.md](docs/ROADMAP.md) 和相关的 [ADR](docs/decisions/)。
- 用户可见行为见 [docs/USER_MANUAL.md](docs/USER_MANUAL.md)；安装/打包见 [docs/INSTALL.md](docs/INSTALL.md) 与 [docs/RELEASE.md](docs/RELEASE.md)；测试见 [docs/TESTING.md](docs/TESTING.md)。
- 使用 AI 编程代理时，请遵循 [docs/SESSION_PROTOCOL.md](docs/SESSION_PROTOCOL.md) 与 [docs/WORK_LOCK.md](docs/WORK_LOCK.md)：每个写入者使用独立的 Git worktree/分支，不要并发修改同一工作区；不要未经授权推送分支、合并 PR、打标签或关闭 Issue。

## 源码优先约束

- 不要引入独立的权威富文本文档模型。
- 渲染或保存时绝不静默改写/规范化 Markdown；保留行尾、分隔符、空白和源拼写。
- 格式化与结构命令必须修改源缓冲区；AST/投影/控件是派生状态。
- Markdown 解析保持独立于 MyGo UI 类型，遵守 `internal/boundary` 边界。
- 源码范围使用 UTF-8 字节偏移；不要隐式混用字节、rune、grapheme 与 UTF-16 偏移；涉及 Unicode/CJK 的行为变化请补充测试。
- 编辑器表面只使用原生 UI：不引入 WebView、HTML 或 JavaScript 作为主编辑器实现。
- 不要在没有 ADR 和充分理由的情况下 fork MyGo。

## 开发环境与常用命令

需要 Go `1.27.3` 或更高版本（`go.mod`）；Linux 运行时需要 GTK 4.14+。不需要 cgo、Node.js、Bun 或 WebView 工具链。

```sh
gofmt -l .                                             # 必须无输出
go mod tidy -diff                                      # 必须无差异
env -u DISPLAY -u WAYLAND_DISPLAY go build ./...
env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...
env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...
```

有桌面的环境可以省略 `env -u DISPLAY -u WAYLAND_DISPLAY`。常用 Makefile 目标：`make build`、`make test`、`make race`、`make vet`、`make fmt-check`、`make tidy-check`、`make bench-smoke`、`make fuzz-smoke`、`make dist`。

有界探索性检查（与 CI smoke job 一致）：

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -run '^$' -bench . -benchtime=1x -benchmem ./...
env -u DISPLAY -u WAYLAND_DISPLAY go test ./internal/markdown -run '^$' -fuzz FuzzParse -fuzztime=10s
env -u DISPLAY -u WAYLAND_DISPLAY go test ./internal/projection -run '^$' -fuzz FuzzProjection -fuzztime=10s
```

### 验证原生打包

安装/打包说明见 [docs/INSTALL.md](docs/INSTALL.md)，更新签名与发布流程见 [docs/RELEASE.md](docs/RELEASE.md)。MyGo CLI 由 `go.mod` 的 `tool github.com/egoist/mygo/cmd/mygo` 固定为 `v1.0.0-beta.16`，本地与 CI 统一用 `go tool mygo`。Linux 上最小的本地冒烟检查（普通构建不需要更新私钥）：

```sh
MYGO_LDFLAGS='-X main.version=0.1.0' \
  go tool mygo build -platform linux/amd64 -version 0.1.0
build/linux-amd64/paper --version       # => paper 0.1.0

# 需要验证签名更新包时再提供私钥（不要写入仓库）：
MYGO_UPDATER_PRIVATE_KEY="$(cat path/to/mygo-update.key)" \
  MYGO_LDFLAGS='-X main.version=0.1.0' \
  go tool mygo build -platform linux/amd64 -version 0.1.0
```

升级 MyGo 时同步更新 `go.mod` 的依赖版本与 `tool` 指令版本。

### 更新 README 截图

README 截图由无头测试生成（`PAPER_SCREENSHOT=1` 时写文件）：

```sh
PAPER_SCREENSHOT=1 env -u DISPLAY -u WAYLAND_DISPLAY \
  go test -count=1 . -run TestReadmeScreenshots -v -timeout 120s
```

输出 `docs/images/readme-editor.png`、`readme-workspace.png`、`readme-settings.png`、`readme-dark.png`。功能截图（表格、代码、数学、Mermaid、HTML、大纲等）在 `internal/shell` 的对应截图测试中刷新，命令见 [docs/TESTING.md](docs/TESTING.md)。

## CI

- [.github/workflows/ci.yml](.github/workflows/ci.yml)：Linux job 运行 gofmt、`go mod tidy -diff`、构建、vet、完整测试与 race、基准/模糊烟测；macOS/Windows job 构建全部包并运行纯 Go 包的 vet 与测试（动态列出包，新增包不会遗漏）。
- [.github/workflows/release.yml](.github/workflows/release.yml)：`v*` 标签或手动触发时运行验证，用 `go tool mygo build ... -upload` 构建并上传 Linux amd64/arm64、macOS universal、Windows amd64/arm64 原生包与签名更新归档/Manifest，`publish` 重新生成完整 `SHA256SUMS` 并发布 GitHub Release；不配置付费代码签名 Secrets，仅使用 `MYGO_UPDATER_PRIVATE_KEY` 进行更新签名。

## 测试与文档

- 每个 bug 修复都要包含回归测试；每个新语法特性都要有 Markdown fixture，并在适用时覆盖 `all-features.md`。
- 测试应保持确定性并适合无头运行；无法在 CI 运行的真实窗口检查写入 [docs/TESTING.md](docs/TESTING.md) 的人工矩阵。
- 渲染改动要证明源码字节未被改写；保留 LF/CRLF/CR、缺失末尾换行、CJK/emoji 与 IME 行为。
- 代码是权威。行为变化时在同一变更中更新受影响的文档：`README.md`、`README.en.md`、`docs/USER_MANUAL.md`、`all-features.md`、`docs/TESTING.md`、`docs/INSTALL.md`、`docs/RELEASE.md`、`docs/ARCHITECTURE.md`、`docs/PRODUCT.md`，以及 ADR 或修订条目。不要留下相互矛盾的旧描述；不要声称未验证的行为。
- 架构或契约变化需要新增编号 ADR（或对现有 ADR 加修订说明），并更新用户手册中的 ADR 索引。
- 保留现有未提交改动；不要 reset/clean/覆盖他人的工作。

## Issue、提交与 Pull Request

- 先搜索现有 Issues/PR；不要编造标签、里程碑、指派人或 Issue 编号，先查看仓库实际配置。
- 变更保持小而聚焦；不要混入无关重构或修改其他写入者的文件。
- 提交信息清晰（如 `fix: ...`、`feat: ...`、`docs: ...`、`ci: ...`），必要时将文档/CI 提交分开。
- 填写 [.github/PULL_REQUEST_TEMPLATE.md](.github/PULL_REQUEST_TEMPLATE.md)，列出执行的验证命令及实际结果；诚实报告限制，未执行的测试不要声称通过。
- 离开时保持工作区状态清晰（提交或明确说明未提交改动）。

## 依赖与许可

避免不必要的依赖。运行时依赖固定在 `go.mod` / `go.sum`；不要添加未固定的运行时依赖，也不要未经 ADR 与维护者批准 fork MyGo。依赖/安全更新流程见 [SECURITY.md](SECURITY.md)；许可证或内嵌字体变化时更新 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
