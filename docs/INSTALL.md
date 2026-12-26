# 安装、构建与发布

本文档说明如何安装 Paper、从源码构建、使用 MyGo 原生打包工具生成各平台安装包，以及本地验证与故障排查。发布流程、签名 Secrets 与产物清单见 [RELEASE.md](RELEASE.md)；用户操作见 [USER_MANUAL.md](USER_MANUAL.md)。

## 1. 环境要求

- **构建**：Go `1.27.3` 或更高版本（见 `go.mod`）。Paper 是纯 Go 程序，不需要 cgo、Node.js、Bun、WebKitGTK 或 WebView2 工具链。
- **运行时**：
  - Linux：GTK 4.14 或更高版本；有驱动时使用 Vulkan。
  - macOS：macOS 13 或更高版本。
  - Windows：Windows 10/11。
- **网络**：首次构建/测试需要下载 Go 模块和 MyGo CLI 依赖；AppImage 首次构建会下载固定校验和的 runtime；Windows 安装程序在 Windows 上由 MyGo 自动下载 NSIS。

## 2. 安装预编译包

从 [GitHub Releases](https://github.com/gelinpolin/paper/releases) 下载对应平台产物。每个 Release 附带 `SHA256SUMS`（标准 `sha256sum` 格式）。

| 平台 | 架构 | 产物 |
|---|---|---|
| Linux | amd64 / arm64 | `paper_<version>_<arch>.deb`、`paper-<version>-1.<rpm_arch>.rpm`、`paper-<version>-linux-<appimage_arch>.AppImage`、`paper-<version>-linux-<arch>.tar.gz`、`paper-<version>-archlinux-<arch>.tar.gz`、`paper-<version>-linux-install.sh` |
| macOS | universal（Intel + Apple Silicon） | `paper-<version>.dmg`（内含 `Paper.app`） |
| Windows | amd64 / arm64 | `paper-setup-<version>-<arch>.exe`（NSIS 安装程序）、`paper-<version>-windows-<arch>.exe`（便携版） |

命名细节：

- Linux 的 `<arch>` 为 `amd64` 或 `arm64`；RPM 架构名为 `x86_64`（amd64）/ `aarch64`（arm64）；AppImage 架构名为 `x86_64`（amd64）/ `arm64`（arm64）。MyGo 生成的预发布 Debian/RPM 包会把版本号中的 `-` 规范化为 `~`（例如本地 `paper_0.1.0~rc.1_amd64.deb`）；发布工作流会把文件名中的 `~` 规范化为 `-`，因此 Release 资产为 `paper_0.1.0-rc.1_amd64.deb` 与 `paper-0.1.0-rc.1-1.x86_64.rpm`，与 `SHA256SUMS` 一致。
- `paper-<version>-archlinux-<arch>.tar.gz` 是 Arch 源码包，内含 `PKGBUILD`、对应架构的应用 `.tar.gz` 和 256/512 图标；解压后在该目录执行 `makepkg -si`。
- `paper-<version>-linux-install.sh` 是 MyGo 生成的非 root 安装脚本：把应用安装到 `~/.local/paper.app`，把 `paper` 命令链接到 `~/.local/bin`，并注册桌面条目与文件类型；可在同目录放应用 `.tar.gz` 后执行 `sh paper-<version>-linux-install.sh`，或显式传入归档路径。脚本会检查系统 GTK 4.14+，`--uninstall` 卸载应用但保留设置与数据。

安装示例（以 `0.1.0` 为例，请替换为实际版本）：

```sh
# Debian / Ubuntu
sudo apt install ./paper_0.1.0_amd64.deb

# Fedora / RHEL
sudo dnf install ./paper-0.1.0-1.x86_64.rpm

# AppImage（需要 FUSE；无 FUSE 可用 --appimage-extract-and-run 或改用 deb/rpm/tar.gz）
chmod +x paper-0.1.0-linux-x86_64.AppImage
./paper-0.1.0-linux-x86_64.AppImage

# tar.gz（解压后运行 ./paper）
tar -xzf paper-0.1.0-linux-amd64.tar.gz -C paper-0.1.0
./paper-0.1.0/paper README.md

# 或使用 install.sh（归档与脚本放在同一目录）
sh paper-0.1.0-linux-install.sh paper-0.1.0-linux-amd64.tar.gz

# Arch Linux 源码包
mkdir paper-arch && tar -xzf paper-0.1.0-archlinux-amd64.tar.gz -C paper-arch
(cd paper-arch && makepkg -si)

# 校验下载
sha256sum -c SHA256SUMS                 # Linux / Git Bash
shasum -a 256 -c SHA256SUMS             # macOS
```

- **Linux 依赖**：Debian/RPM 包和 PKGBUILD 声明 GTK 4.14+ 依赖（`libgtk-4-1 (>= 4.14)` / `gtk4>=1:4.14` 等；`linux.webview=false` 因此不依赖 WebKitGTK）；Debian 包推荐 `libsecret-1-0`。AppImage 与 tar.gz 需要系统已有 GTK 4.14+。桌面条目与图标会自动安装，并注册 `.md`/`.markdown` 文件关联；deb/rpm/PKGBUILD 还会在 `/usr/bin/paper` 安装 `paper` 命令链接。
- **macOS**：打开 `.dmg` 后将 `Paper` 拖入 `Applications`。配置了签名 Secrets 的构建会使用 Developer ID 签名并公证；未配置时为 ad-hoc 签名且未公证，Gatekeeper 可能提示，可在 Finder 中右键选择「打开」，或执行 `xattr -dr com.apple.quarantine /Applications/Paper.app`。
- **Windows**：运行 `paper-setup-<version>-<arch>.exe` 进行当前用户安装（默认安装到 `%LOCALAPPDATA%\Programs`，创建开始菜单快捷方式、卸载项并注册文件关联）；也可直接运行便携版 `paper-<version>-windows-<arch>.exe`（不注册系统关联）。配置签名 Secrets 时安装程序与可执行文件使用 Authenticode 签名；未配置时可能触发 SmartScreen 提示。
- **签名与完整性**：Linux 包默认未签名，通过 `SHA256SUMS` 校验；macOS/Windows 的签名条件与 Secrets 详见 [RELEASE.md](RELEASE.md)。

## 3. 从源码构建

```sh
go build -o paper .
./paper README.md
```

开发期直接运行：

```sh
go run . README.md
```

### 版本注入

`main.version` 供 `paper --version` 与窗口标题/诊断使用：

```sh
go build -trimpath \
  -ldflags "-s -w -X main.version=0.1.0 -X github.com/egoist/mygo.production=1" \
  -o paper .
```

`-X github.com/egoist/mygo.production=1` 与 MyGo 的生产构建行为一致（关闭开发期检查器功能）。Makefile 默认用 `git describe --tags --always --dirty` 生成版本并去掉开头的 `v`；可覆盖：`make build VERSION=0.1.0`。

### Makefile 目标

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

## 4. MyGo 原生打包

仓库根目录的 [`mygo.json`](../mygo.json) 声明应用元数据与打包格式：

- `name` / `slug` / `identifier` / `version` / `copyright` / `publisher` / `license`
- `icon`：`assets/icon.png`；`out`：`build`
- `fileAssociations`：`.md`/`.markdown` → `Markdown Document`（`text/markdown`）。macOS Info.plist、Windows 安装程序和 Linux 桌面条目/安装包会注册该关联；`main.go` 通过 `mygo.App.OnOpenFiles` 把一次打开事件的多个路径批量交给 workbench（保持顺序、重复路径聚焦现有标签、不可读文件跳过）。
- `linux`：`comment`、`categories`、`webview: false`（不依赖 WebKitGTK）、`command: "paper"`（安装 `/usr/bin/paper` 或 `~/.local/bin/paper` 命令链接）、`formats: ["deb","rpm","pkgbuild","appimage"]`
- `macos`：`formats: ["dmg"]`（universal DMG）
- 签名字段不写入仓库：CI 在运行时按 Secrets 临时修改 `mygo.json`（见 [RELEASE.md](RELEASE.md)）。

### 构建命令

使用与 `go.mod` 一致的 MyGo 版本（`v1.0.0-beta.16`）。本仓库不把 MyGo CLI 加进 `go.mod` 的 `tool` 指令，避免扩大构建依赖；CI 与本地通过 `go run ...@version` 调用：

```sh
MYGO_LDFLAGS="-X main.version=0.1.0" \
  go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 build \
  -platform linux/amd64,linux/arm64 \
  -version 0.1.0
```

- `-platform` 接受逗号分隔的 `GOOS/GOARCH` 列表，例如 `linux/amd64,linux/arm64,darwin/universal,windows/amd64,windows/arm64`。
- `-version` 覆盖 `mygo.json` 中的版本并决定包文件名；`MYGO_LDFLAGS` 用于同时注入 `main.version`。
- 每个目标输出到 `build/<goos>-<arch>/`（macOS universal 为 `build/darwin-universal/`）。

### 各平台产物与工具要求

- **Linux**（可在 Linux 或任意支持的目标主机交叉构建）：`paper`、`paper.desktop`、`paper.png`、`paper-256x256.png`、`paper-512x512.png`、`.mygo-files`、`paper-<version>-linux-<arch>.tar.gz`、`paper_<version>_<arch>.deb`、`paper-<version>-1.<rpm_arch>.rpm`、`PKGBUILD`、`install.sh`，以及 `paper-<version>-linux-<appimage_arch>.AppImage`（需要下载 AppImage runtime）。
- **macOS**：`Paper.app` 与 `paper-<version>.dmg` 只能在 macOS 上生成（使用 `codesign`、`hdiutil`、`ditto`）。未配置 `macos.signingIdentity` 时默认 ad-hoc 签名（`-`）；开发者签名与公证配置见 [RELEASE.md](RELEASE.md)。
- **Windows**：`Paper.exe` 与 NSIS 安装程序 `paper-setup-<version>-<arch>.exe`。在 Windows 上 MyGo 会自动下载 NSIS；在其他系统构建安装程序需要安装 `nsis`（`makensis`）。未配置签名时为未签名可执行文件。
- 代码签名证书（`.p12`/`.pfx`）、密钥、`.env`、生成的安装包与归档都已加入 `.gitignore`，不要提交到仓库。

### 本地验证示例

```sh
MYGO_LDFLAGS='-X main.version=0.1.0' \
  go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 build \
  -platform linux/amd64 -version 0.1.0
build/linux-amd64/paper --version
# => paper 0.1.0
```

Linux 目标不需要 `DISPLAY`/`WAYLAND_DISPLAY`。

## 5. 纯 Go 交叉构建回退

`scripts/build.sh` 保留为不依赖 MyGo CLI 的简单回退（POSIX shell，Linux/macOS 可用）：`CGO_ENABLED=0` 交叉编译 `linux/amd64`、`linux/arm64`、`darwin/amd64`、`darwin/arm64`、`windows/amd64`、`windows/arm64`，输出 `dist/paper-<version>-<goos>-<goarch>.tar.gz`（包含可执行文件、README、LICENSE、THIRD_PARTY_NOTICES）和 `dist/checksums.txt`。它不生成原生安装包、桌面条目或签名；默认发布工作流使用 MyGo 原生打包。

```sh
sh scripts/build.sh 0.1.0
# 或
make dist VERSION=0.1.0
```

## 6. 发布工作流

[.github/workflows/release.yml](../.github/workflows/release.yml) 在推送 `v*` 标签或手动 `workflow_dispatch`（输入版本标签与是否预发布）时触发：

1. `verify`：gofmt、`go mod tidy -diff`、构建、vet、完整测试与 race。
2. `package-linux`：Ubuntu runner 上构建 Linux amd64/arm64 的 deb、rpm、Arch 源码包、AppImage、tar.gz 与 install.sh。
3. `package-macos`：macOS runner 上构建 universal `.dmg`，按 Secrets 可选 Developer ID 签名与公证。
4. `package-windows`：Windows runner 上构建 amd64/arm64 NSIS 安装程序与便携版，按 Secrets 可选 Authenticode 签名。
5. `publish`：汇总全部产物，生成 `SHA256SUMS`，创建或更新 GitHub Release。

签名 Secrets、证书准备、回退行为和手动发布步骤见 [RELEASE.md](RELEASE.md)。

## 7. 命令行

```text
paper [--help] [--version] [file.md ...]
```

- 无参数：恢复上次会话仍存在的文件型标签；没有可用标签时打开 `Untitled` 空缓冲区（可通过 Save/Save As 保存）。
- 一个文件：打开该 Markdown 文件；不存在、是目录或不是 `.md`/`.markdown` 时退出并报错（退出码 1）。
- 多个文件：在同一窗口内为每个文件打开文档标签（按参数顺序）；再次打开同一文件（命令行、系统打开事件、菜单、链接或拖放）会聚焦现有标签。
- `-h` / `--help`、`-v` / `--version`：打印用法/版本。
- `--`：结束标志解析；未知标志以退出码 2 拒绝。

## 8. 测试

```sh
gofmt -l .
go mod tidy -diff
go build ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
```

无显示环境：

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...
```

CI 配置见 [.github/workflows/ci.yml](../.github/workflows/ci.yml)：Ubuntu job 运行 gofmt、`go mod tidy -diff`、构建、vet、全部包的测试与 race，以及有界性能基准/模糊测试烟测；macOS/Windows job 构建全部包并对除 `internal/shell` 外的纯 Go 包运行 vet 与测试。测试与人工验证矩阵见 [TESTING.md](TESTING.md)。

## 9. 常见问题

- **Linux 启动失败，提示缺少 GTK 4**：安装 GTK 4.14+ 运行时（例如 Fedora 的 `gtk4`，Debian/Ubuntu 24.04+ 的 `libgtk-4-1`，Arch 的 `gtk4`）。旧发行版可升级系统，或使用打包了运行环境的 AppImage（仍需系统 GTK 4.14+，MyGo 原生应用不内嵌 GTK）。
- **macOS 提示无法验证开发者**：只有配置了签名 Secrets 的构建才会 Developer ID 签名并公证；否则为 ad-hoc 签名、未公证。确认来源后右键打开，或 `xattr -dr com.apple.quarantine /Applications/Paper.app`。
- **Windows 提示未知发布者**：未配置代码签名证书时 SmartScreen 会提示；配置 Secrets 后重新发布即可签名。
- **Windows 双击后没有控制台输出 / 错误在哪里看日志**：GUI 构建隐藏控制台；Paper 把日志写入 `<userData>/logs/paper.log`（POSIX 通常为 `~/.config/Paper/logs/paper.log`，macOS 为 `~/Library/Application Support/Paper/logs/paper.log`，Windows 为 `%AppData%\Paper\logs\paper.log`），单文件上限 1 MiB，轮转保留 `paper.log.1`。应用内 **View > Open Log Folder** 与 **View > Copy Diagnostics** 可打开日志目录或复制版本/OS/架构/日志路径摘要；日志只保存在本机，无遥测/网络，不记录文档内容、剪贴板内容或密钥。
- **`paper --version` 显示 `dev`**：普通 `go build` 未注入 `main.version`；使用 `make build`、带 `-ldflags "-X main.version=..."` 的手动构建，或 MyGo 打包时的 `MYGO_LDFLAGS="-X main.version=..."`。
- **`go tool mygo` 报 `no such tool "mygo"`**：本模块没有添加 tool 指令；使用 `go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 ...` 或普通 `go build`。
- **双击 `.md` 仍由其他程序打开**：普通 `go build` 可执行文件不注册系统文件关联；使用 MyGo 生成的安装包（deb/rpm/安装程序/dmg），或手动把 `.md` 关联到已安装的 `paper`。
- **Release 工作流失败但本地可构建**：检查 Go 版本（`go.mod` 要求 1.27.3+）、`go mod tidy -diff`、工作流中的 MyGo CLI 版本（`MYGO_CLI`）是否与 `go.mod` 一致，以及签名 Secrets 是否成组配置（见 [RELEASE.md](RELEASE.md)）。
