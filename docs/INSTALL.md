# 安装、构建与分发

本文档补充 [README](../README.md)，说明各平台构建/运行、Makefile 目标、交叉编译与发布归档、可选的 MyGo 原生打包、文件关联以及常见问题。

## 1. 环境要求

- **Go**：`go.mod` 要求 `go 1.27.3`。使用 Go 1.27.3 或更高版本。
- **不需要**：cgo、Bun、Node.js、WebKitGTK、WebView2 或其他 Web 工具链。
- **运行时**（MyGo Native UI）：
  - Linux：GTK 4；有驱动时使用 Vulkan。
  - macOS：macOS 13 或更高版本。
  - Windows：Windows 10/11。
- **网络**：首次构建/测试需要下载或读取 `go.mod` 中的模块；之后可离线构建。

## 2. 本地构建与运行

在仓库根目录执行：

```sh
go build -o paper .
./paper README.md
```

开发期直接运行：

```sh
go run . README.md
```

### 版本注入

构建脚本和 Makefile 通过链接器设置版本字符串：

```sh
go build -trimpath \
  -ldflags "-s -w -X main.version=0.1.0 -X github.com/egoist/mygo.production=1" \
  -o paper .
```

- `-X main.version=...` 供 `paper --version` 使用。
- `-X github.com/egoist/mygo.production=1` 与 MyGo 的生产构建行为一致（关闭开发期检查器功能）。
- Makefile 默认用 `git describe --tags --always --dirty` 生成版本，并去掉开头的 `v`；可覆盖：`make build VERSION=0.1.0`。

## 3. Makefile 目标

```sh
make build        # CGO_ENABLED=0 构建 ./paper，注入版本
make test         # go test -count=1 ./...
make race         # go test -race -count=1 ./...
make vet          # go vet ./...
make fmt          # go fmt ./...
make fmt-check    # gofmt -l . 必须为空
make tidy-check   # go mod tidy -diff 必须无差异
make bench-smoke  # 每个基准固定运行 1 次（-benchtime=1x）
make fuzz-smoke   # FuzzParse/FuzzProjection 各运行 10 秒
make install      # 安装到 $(DESTDIR)$(PREFIX)/bin（默认 /usr/local/bin）
make uninstall    # 删除已安装的 paper
make dist         # 交叉构建全部目标归档和 dist/checksums.txt
make clean        # 删除 ./paper 和 dist/
```

示例：

```sh
make build VERSION=0.1.0
make install PREFIX="$HOME/.local"
make dist VERSION=0.1.0
```

## 4. 交叉编译与发布归档

`scripts/build.sh` 是 POSIX shell 脚本（`/bin/sh`），在 Linux 和 macOS 上可用。默认构建六个目标：

- `linux/amd64`、`linux/arm64`
- `darwin/amd64`、`darwin/arm64`
- `windows/amd64`、`windows/arm64`

用法：

```sh
sh scripts/build.sh 0.1.0
# 或指定目标/输出目录：
TARGETS="linux/amd64 windows/amd64" OUT_DIR=dist sh scripts/build.sh v0.1.0
# 或通过 make：
make dist VERSION=0.1.0
```

脚本行为：

1. 设置 `CGO_ENABLED=0`、`GOOS`、`GOARCH`，执行 `go build -trimpath`。
2. 注入 `-X main.version=<version>` 和 `-X github.com/egoist/mygo.production=1`；Windows 目标额外加 `-H=windowsgui`（不弹出控制台窗口）。
3. 生成 `dist/paper-<version>-<goos>-<goarch>.tar.gz`，归档内包含：
   - `paper`（Windows 为 `paper.exe`）
   - `README.md`、`LICENSE`、`THIRD_PARTY_NOTICES.md`
4. 生成 `dist/checksums.txt`（SHA-256，标准 `sha256sum` 格式）。

校验归档：

```sh
cd dist
sha256sum -c checksums.txt        # Linux
shasum -a 256 -c checksums.txt    # macOS
```

### 发布工作流

[`.github/workflows/release.yml`](../.github/workflows/release.yml) 在以下情况触发：

- 推送匹配 `v*` 的标签（例如 `git tag v0.1.0 && git push origin v0.1.0`）；
- 手动 `workflow_dispatch`，填写版本标签（例如 `v0.1.0`）和是否预发布。

工作流在 Ubuntu 上运行 gofmt、`go mod tidy -diff`、构建、vet、完整测试与 race，调用 `scripts/build.sh` 构建全部六个目标，上传工作流 artifact，并创建/更新对应的 GitHub Release，附上归档和 `checksums.txt`。

**当前发布产物是未签名的普通可执行文件归档：**

- 不生成 macOS `.app` 应用包或 `.dmg`，不签名、不公证；macOS 可能显示 Gatekeeper 提示。
- 不生成 Windows NSIS 安装程序，纯 Go 构建不嵌入应用图标、版本资源和清单（`-H=windowsgui` 只隐藏控制台）。
- 不生成 Linux `.deb`/`.rpm`/`.pkg.tar.zst`、`.desktop` 条目、图标安装或 `install.sh`。
- 归档不包含 `assets/icon.png` 作为安装图标；需要桌面集成时请使用下面的 MyGo 打包或自行创建桌面条目。

## 5. 可选：MyGo 原生打包

仓库根目录提供了 [`mygo.json`](../mygo.json)，字段已对照 MyGo `v1.0.0-beta.16` 的配置结构（`cmd/mygo` 的 `Config`/`FileAssociation` 与 `docs-zh/configuration.md`）核实；beta.16 为 `FileAssociation` 新增了可选 `platforms` 字段，本仓库未使用：

- `name` / `slug` / `identifier` / `version` / `copyright` / `publisher` / `license`
- `icon`：`assets/icon.png`（1024×1024 正方形 PNG）
- `out`：`build`
- `fileAssociations`：扩展名 `md` / `markdown`，名称 `Markdown Document`，MIME 类型 `text/markdown`（默认 Editor 角色）。MyGo 通过配置中的 `fileAssociations` 在 macOS `Info.plist`、Windows 安装程序和 Linux 桌面条目/安装包中注册文件关联；`main.go` 注册了 `mygo.App.OnOpenFiles`，会把同一打开事件的路径批量交给 workbench：单次窗口更新内按顺序打开/聚焦对应文档标签，重复路径不新建标签，无法读取的文件跳过且不阻断后续路径。普通 `go build` 不会注册系统关联，但若由系统/命令行把文件交给进程，仍可正常打开。

MyGo CLI 的 `mygo build` 可以生成 macOS `.app`/`.dmg`、Windows 安装程序、Linux 可执行文件 + `.desktop`/图标/归档/`.deb`/`.rpm`/PKGBUILD 等平台原生包。但是：

- 本模块的 `go.mod` **没有**把 MyGo CLI 固定为 `go tool`（缺少 `tool github.com/egoist/mygo/cmd/mygo` 指令以及其 CLI 依赖的 `go.sum` 条目）。因此默认不能运行 `go tool mygo`。
- 不添加该指令是为了不扩大主应用的依赖/`go.sum`，并避免离线构建失败。
- 如本机可联网并愿意使用 MyGo 文档中的方式，可运行：

```sh
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 build \
  -platform linux/amd64,darwin/universal,windows/amd64
```

（`go run pkg@version` 会下载并解析 MyGo CLI 自身的依赖；本仓库的离线环境未验证该命令。`mygo build` 的签名、公证、安装程序与平台工具要求见 MyGo 的 `docs-zh/distribution.md`。）

- 使用 `mygo build` 时，应用版本来自 `mygo.json` 或 `-version`；如需同时注入 `main.version`，可使用 MyGo 文档中的 `MYGO_LDFLAGS` 环境变量：

```sh
MYGO_LDFLAGS="-X main.version=0.1.0" \
  go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 build
```

- MyGo 原生打包需要平台工具（例如 macOS 签名/公证需要 macOS 与证书，Windows 安装程序需要 NSIS）；这些不在当前 CI/release 工作流中。

## 6. 命令行

```text
paper [--help] [--version] [file.md ...]
```

- 无参数：打开无路径的 `Untitled` 空缓冲区；可通过 File > Save / Save As 用原生对话框保存。
- 一个文件：打开该 Markdown 文件；不存在、是目录或不是 `.md`/`.markdown` 时退出并报错（退出码 1）。
- 多个文件：在同一窗口内为每个文件打开文档标签；再次打开同一文件（命令行、系统打开事件、菜单、链接或拖放）会聚焦现有标签。
- `-h` / `--help`、`-v` / `--version`：打印用法/版本。
- `--`：结束标志解析；未知标志以退出码 2 拒绝。

## 7. 测试

```sh
gofmt -l .
go build ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
```

Linux 无显示环境：

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...
```

CI 配置见 [`.github/workflows/ci.yml`](../.github/workflows/ci.yml)：Ubuntu job 运行 gofmt、`go mod tidy -diff`、构建、vet、全部 18 个包的测试和 race，以及有界性能基准与模糊测试烟测（`-benchtime=1x` / `-fuzztime=10s`）；macOS/Windows job 构建全部包并运行除 `internal/shell` 外的纯 Go 包 vet 与测试（动态获取包列表，新增包不会遗漏）。

## 8. 常见问题

- **Linux 启动失败，提示缺少 GTK 4**：安装系统 GTK 4 运行时（例如 Fedora 的 `gtk4`，Debian/Ubuntu 的 `libgtk-4-1`）。
- **macOS 提示无法验证开发者**：当前归档未签名/未公证；可右键打开，或在确认来源后移除隔离属性（`xattr -d com.apple.quarantine paper`）。
- **Windows 双击后没有控制台输出 / 出错在哪里看日志**：发布构建使用 `-H=windowsgui`，stderr 不显示在控制台；这是 GUI 应用的预期行为。Paper 会把标准日志同时写入 `<userData>/logs/paper.log`（MyGo 用户数据目录下，POSIX 通常为 `~/.config/Paper/logs/paper.log`，macOS 为 `~/Library/Application Support/Paper/logs/paper.log`，Windows 为 `%AppData%\Paper\logs\paper.log`），单文件上限 1 MiB，轮转保留 `paper.log.1`。可在应用内选择 **View > Open Log Folder** 用系统文件管理器打开日志目录，或 **View > Copy Diagnostics** 复制版本/OS/架构/日志路径摘要（均无快捷键）。日志只保存在本机（无遥测/网络），不记录文档内容、剪贴板内容或密钥；目录/文件不可写时应用会回退为仅 stderr 并继续启动。
- **`paper --version` 显示 `dev` 或空**：使用 `make build` 或 `scripts/build.sh`，或手动传入 `-ldflags "-X main.version=..."`。
- **`go tool mygo` 报 `no such tool "mygo"`**：本模块没有添加 tool 指令；使用普通 `go build`，或按第 5 节用 `go run ...@version`。
- **双击 `.md` 仍由其他程序打开**：普通 `go build` 不会注册系统文件关联；需要系统集成时使用 MyGo 原生打包，或在系统中手动把 `.md` 关联到已安装的 `paper`。
