# 安装、构建与发布

本文档说明如何安装 Paper、从源码构建、使用 MyGo 原生打包工具生成各平台安装包，以及本地验证与故障排查。发布流程、无付费签名策略、更新签名与产物清单见 [RELEASE.md](RELEASE.md)；用户操作见 [USER_MANUAL.md](USER_MANUAL.md)。

## 1. 环境要求

- **构建**：Go `1.27.3` 或更高版本（见 `go.mod`）。Paper 是纯 Go 程序，不需要 cgo、Node.js、Bun、WebKitGTK 或 WebView2 工具链。
- **运行时**：
  - Linux：GTK 4.14 或更高版本；有驱动时使用 Vulkan。
  - macOS：macOS 13 或更高版本。
  - Windows：Windows 10/11。
- **网络**：首次构建/测试需要下载 Go 模块和 MyGo CLI 依赖；AppImage 首次构建会下载固定校验和的 runtime；Windows 安装程序在 Windows 上由 MyGo 自动下载 NSIS。

## 2. 安装预编译包

从 [GitHub Releases](https://github.com/gelinpolin/paper/releases) 下载对应平台产物。每个 Release 附带 `SHA256SUMS`（标准 `sha256sum` 格式），资产按平台/发行版分组命名，只发布安装包、更新归档/Manifest 与 `SHA256SUMS`，不再附带 `install.sh`/`install.ps1` 安装脚本。

| 平台 | 架构 | 产物 |
|---|---|---|
| Linux | amd64 / arm64 | `paper-<version>-linux-deb-<arch>.deb`、`paper-<version>-linux-rpm-<rpm_arch>.rpm`、`paper-<version>-linux-appimage-<appimage_arch>.AppImage`、`paper-<version>-linux-tar-<arch>.tar.gz` |
| macOS | universal（Intel + Apple Silicon） | `paper-<version>-macos-universal.dmg`（内含 `Paper.app`） |
| Windows | amd64 / arm64 | `paper-<version>-windows-installer-<arch>.exe`（NSIS 安装程序） |

每个 Release 还包含各平台更新归档（`paper-<version>-linux-tar-<arch>.tar.gz`、`paper-<version>-macos-universal.tar.gz`、`paper-<version>-windows-update-<arch>.tar.gz`）、`update-<target>.json` 更新 Manifest 与 `SHA256SUMS`；完整列表见 [RELEASE.md](RELEASE.md)。

命名细节：

- Linux 的 `<arch>` 为 `amd64` 或 `arm64`；RPM 架构名为 `x86_64`（amd64）/ `aarch64`（arm64）；AppImage 架构名为 `x86_64`（amd64）/ `arm64`（arm64）。
- 发布资产由 `scripts/prepare-release-assets.py` 在 Draft Release 上把 MyGo 输出名统一改为按平台/发行版分组的名称（GitHub Release 按资产名排序，分组前缀让同平台同发行版排在一起），并同步改写 `update-<target>.json` 中指向本 Release 的 URL；Manifest 的 Ed25519 签名只覆盖归档/AppImage 的元数据与摘要，不覆盖 URL，因此签名保持有效。`install.sh`/`install.ps1` 在此阶段从 Release 删除，安装说明只写在仓库 README 与本文件中。
- 每个平台的更新归档与 Manifest 命名：Linux 为 `paper-<version>-linux-tar-<arch>.tar.gz` 与 `update-linux-<arch>.json`；macOS 为 `paper-<version>-macos-universal.tar.gz` 与 `update-darwin-universal.json`；Windows 为 `paper-<version>-windows-update-<arch>.tar.gz` 与 `update-windows-<arch>.json`。它们由 `mygo build` 签名，供应用内 Updater 使用；MyGo 在存在已发布基准版本时生成的增量更新命名为 `paper-<version>-<platform>-delta-<arch>-from-<from>.delta`。
- 预发布版本的本地 Debian/RPM 文件名会把版本号中的 `-` 规范化为 `~`（例如 `paper_0.1.0~rc.1_amd64.deb`），上传时 GitHub 显示为 `.`；`scripts/release-checksums.sh` 按本地文件计算校验和并映射为最终分组资产名，`publish` 以实际 Release 资产列表做集合校验。
- Arch 源码包（`PKGBUILD`）、Windows 便携版 `Paper.exe` 与 `install.sh`/`install.ps1` 不会被发布为 Release 资产；可在本地 `mygo build` 的 `build/` 目录找到并使用。

安装示例（以 `0.1.0` 为例，请替换为实际版本）：

```sh
# Debian / Ubuntu
sudo apt install ./paper-0.1.0-linux-deb-amd64.deb

# Fedora / RHEL
sudo dnf install ./paper-0.1.0-linux-rpm-x86_64.rpm

# AppImage（需要 FUSE；无 FUSE 可用 --appimage-extract-and-run 或改用 deb/rpm/tar.gz）
chmod +x paper-0.1.0-linux-appimage-x86_64.AppImage
./paper-0.1.0-linux-appimage-x86_64.AppImage

# tar.gz（解压后运行 ./paper）
mkdir paper-0.1.0 && tar -xzf paper-0.1.0-linux-tar-amd64.tar.gz -C paper-0.1.0
./paper-0.1.0/paper README.md

# macOS：打开 paper-0.1.0-macos-universal.dmg 将 Paper 拖入 Applications
# Windows：运行 paper-0.1.0-windows-installer-amd64.exe（当前用户安装）

# 校验下载
sha256sum -c SHA256SUMS                 # Linux / Git Bash
shasum -a 256 -c SHA256SUMS             # macOS
```

- **Linux 依赖与更新**：Debian/RPM 包声明 GTK 4.14+ 依赖（`libgtk-4-1 (>= 4.14)` / `gtk4>=1:4.14` 等；`linux.webview=false` 因此不依赖 WebKitGTK）；Debian 包推荐 `libsecret-1-0`。AppImage 与 tar.gz 需要系统已有 GTK 4.14+。桌面条目与图标会自动安装，并注册 `.md`/`.markdown` 文件关联；deb/rpm 还会在 `/usr/bin/paper` 安装 `paper` 命令链接。DEB/RPM 安装到 `/opt/paper`，由 APT/DNF 更新，应用内不自我更新；AppImage 使用应用内 Updater 更新；tar.gz 为手动解压运行，更新时替换为新版本文件。
- **macOS**：打开 `paper-<version>-macos-universal.dmg` 后将 `Paper` 拖入 `Applications`。产物使用 MyGo 默认 Ad-hoc 签名、未公证，Gatekeeper 可能提示，可在 Finder 中右键选择「打开」，或执行 `xattr -dr com.apple.quarantine /Applications/Paper.app`；之后通过 `File > Check for Updates…` 更新应用包。
- **Windows**：运行 `paper-<version>-windows-installer-<arch>.exe` 进行当前用户安装（默认安装到 `%LOCALAPPDATA%\Programs\Paper`，创建开始菜单快捷方式、卸载项并注册文件关联）；安装程序与可执行文件未签名，可能触发 SmartScreen 提示。完成后由应用内 Updater 更新。
- **卸载**：`sudo apt remove paper` / `sudo dnf remove paper`；AppImage 或 tar.gz 删除对应文件；macOS 将 `Paper` 从 `Applications` 移到废纸篓；Windows 在「设置 → 应用」或开始菜单卸载 `Paper`。卸载不删除用户设置与数据。
- **签名与完整性**：不购买付费代码签名证书：macOS 为 Ad-hoc/未公证，Windows 未签名，Linux 不做 GPG 软件包签名；用 `SHA256SUMS` 校验下载完整性。应用内更新使用 MyGo Updater 的 Ed25519 签名验证，详见 [RELEASE.md](RELEASE.md)。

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
- `updates`：`publicKey`（`mygo-update.pub` 内容，用于验证更新签名）与 `github: "gelinpolin/paper"`（更新源仓库，需为公开仓库；未写入任何私钥）。

### 构建命令

MyGo CLI 通过 `go.mod` 的 `tool github.com/egoist/mygo/cmd/mygo` 固定为 `v1.0.0-beta.16`，本地与 CI 统一使用 `go tool mygo`：

```sh
MYGO_UPDATER_PRIVATE_KEY="$(cat path/to/mygo-update.key)" \
  MYGO_LDFLAGS="-X main.version=0.1.0" \
  go tool mygo build \
  -platform linux/amd64,linux/arm64 \
  -version 0.1.0
```

- `-platform` 接受逗号分隔的 `GOOS/GOARCH` 列表，例如 `linux/amd64,linux/arm64,darwin/universal,windows/amd64,windows/arm64`。
- `-version` 覆盖 `mygo.json` 中的版本并决定包文件名；`MYGO_LDFLAGS` 用于注入 `main.version` 等额外链接参数。
- 提供 `MYGO_UPDATER_PRIVATE_KEY`（与 `updates.publicKey` 匹配的 Ed25519 私钥）时，同时生成并签名更新归档与 `update-<target>.json`；不提供时仍可构建应用与安装包，但不会写更新 Manifest。`-upload` 必须提供私钥，并需要 `GH_TOKEN` 与已存在的草稿 Release。
- 每个目标输出到 `build/<goos>-<arch>/`（macOS universal 为 `build/darwin-universal/`）。

### 各平台产物与工具要求

- **Linux**（可在 Linux 或任意支持的目标主机交叉构建）：`paper`、`paper.desktop`、`paper.png`、`paper-256x256.png`、`paper-512x512.png`、`.mygo-files`、`paper-<version>-linux-<arch>.tar.gz`、`paper_<version>_<arch>.deb`、`paper-<version>-1.<rpm_arch>.rpm`、`PKGBUILD`、`install.sh`、`paper-<version>-linux-<appimage_arch>.AppImage`（需要下载 AppImage runtime）以及 `update-linux-<arch>.json`。`install.sh` 仅保留在本地构建输出与 `build/` 中，不随 Release 发布。
- **macOS**：`Paper.app` 与 `paper-<version>.dmg` 只能在 macOS 上生成（使用 `codesign`、`hdiutil`、`ditto`）；MyGo 使用默认 Ad-hoc 签名，不配置 Developer ID 或公证；同时生成 `paper-<version>-darwin-universal.tar.gz` 与 `update-darwin-universal.json`。
- **Windows**：`Paper.exe` 与 NSIS 安装程序 `paper-setup-<version>-<arch>.exe`（不进行 Authenticode 签名）。在 Windows 上 MyGo 会自动下载 NSIS；在其他系统构建安装程序需要安装 `nsis`（`makensis`）；同时生成 `paper-<version>-windows-<arch>.tar.gz` 与 `update-windows-<arch>.json`。
- 更新私钥（`mygo-update.key`）、`.env`、生成的安装包与归档都已加入 `.gitignore`，不要提交到仓库；本项目不需要 macOS/Windows 代码签名证书。

### 本地验证示例

```sh
MYGO_UPDATER_PRIVATE_KEY="$(cat path/to/mygo-update.key)" \
  MYGO_LDFLAGS='-X main.version=0.1.0' \
  go tool mygo build \
  -platform linux/amd64 -version 0.1.0
build/linux-amd64/paper --version
# => paper 0.1.0
ls build/linux-amd64/update-linux-amd64.json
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

`prepare-release` 先确保 Tag、校验版本并准备草稿 Release，随后 `verify` 与三个打包 job 并行运行，`publish` 等待 `verify` 与全部打包成功：

1. `meta`：解析版本标签。
2. `prepare-release`：确保 Tag 存在，校验 `v${mygo.json.version}` 等于 Tag；创建或复用草稿 Release；若 Release 已发布则失败拒绝覆盖。
3. `verify`：checkout Release Tag，校验版本，运行 gofmt、`go mod tidy -diff`、构建、vet、`go test`（`-race` 保留在 PR CI 的 `ci.yml` 中，不在 Release 中重复运行）。
4. `package-linux`：Ubuntu runner 上 checkout Tag 后 `go tool mygo build -platform linux/amd64,linux/arm64 -upload`，上传 Linux 安装包、更新归档与 Manifest（`install.sh` 也会被 MyGo 上传，随后在 `publish` 中删除），并生成 checksum fragment。
5. `package-macos`：macOS runner 上 checkout Tag，以 Ad-hoc 签名构建 universal `.dmg`、更新归档与 Manifest 并上传，生成 checksum fragment。
6. `package-windows`：Ubuntu runner 上 checkout Tag 并安装 `nsis`，构建未签名 NSIS 安装程序、更新归档与 Manifest（`install.ps1` 随后在 `publish` 中删除）并上传，生成 checksum fragment。
7. `publish`：确认仍为 Draft 后调用 `scripts/prepare-release-assets.py` 删除 `install.sh`/`install.ps1`、按平台/发行版分组重命名资产、改写 `update-*.json` 中本 Release 的 URL 并生成 Manifest checksum fragment；再核对必需资产列表与"无安装脚本"，合并全部校验和片段并上传 `SHA256SUMS`，最后再次确认仍为 Draft 后发布为正式或预发布版本（不重新下载大型资产）。

三个打包 job 通过 `MYGO_UPDATER_PRIVATE_KEY: ${{ secrets.MYGO_UPDATER_PRIVATE_KEY }}` 读取更新私钥并用 `GH_TOKEN` 上传；不配置任何付费签名 Secrets。所有构建命令不再传 `-version`，直接使用已校验的 `mygo.json` 版本。更新签名、密钥管理与手动发布步骤见 [RELEASE.md](RELEASE.md)。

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
- **macOS 提示无法验证开发者**：按发布策略所有构建均为 Ad-hoc 签名且未公证。确认来源后右键选择「打开」，或执行 `xattr -dr com.apple.quarantine /Applications/Paper.app`。
- **Windows 提示未知发布者**：按发布策略 Windows 产物未签名，SmartScreen 会提示；确认来源后选择「仍要运行」。
- **Windows 双击后没有控制台输出 / 错误在哪里看日志**：GUI 构建隐藏控制台；Paper 把日志写入 `<userData>/logs/paper.log`（POSIX 通常为 `~/.config/Paper/logs/paper.log`，macOS 为 `~/Library/Application Support/Paper/logs/paper.log`，Windows 为 `%AppData%\Paper\logs\paper.log`），单文件上限 1 MiB，轮转保留 `paper.log.1`。应用内 **View > Open Log Folder** 与 **View > Copy Diagnostics** 可打开日志目录或复制版本/OS/架构/日志路径摘要；日志只保存在本机，无遥测/网络，不记录文档内容、剪贴板内容或密钥。
- **`paper --version` 显示 `dev`**：普通 `go build` 未注入 `main.version`；使用 `make build`、带 `-ldflags "-X main.version=..."` 的手动构建，或 MyGo 打包时的 `MYGO_LDFLAGS="-X main.version=..."`。
- **`go tool mygo` 报 `no such tool "mygo"`**：确认 `go.mod` 包含 `tool github.com/egoist/mygo/cmd/mygo` 且已运行 `go mod download`；不要改用未固定的 CLI 版本。
- **双击 `.md` 仍由其他程序打开**：普通 `go build` 可执行文件不注册系统文件关联；使用 MyGo 生成的安装包（deb/rpm/安装程序/dmg），或手动把 `.md` 关联到已安装的 `paper`。
- **Release 工作流失败但本地可构建**：检查 Go 版本（`go.mod` 要求 1.27.3+）、`go mod tidy -diff`、`go.mod` 固定的 MyGo 版本、`CHANGELOG.md` 是否包含对应版本的 `## <version>` 章节、`MYGO_UPDATER_PRIVATE_KEY` Secret 是否与 `mygo.json` 的 `updates.publicKey` 匹配，以及 `updates.github` 是否指向正确仓库（见 [RELEASE.md](RELEASE.md)）。
