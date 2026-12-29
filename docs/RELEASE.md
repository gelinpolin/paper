# 发布流程、更新签名与预发布验证

本文档说明 Paper 的无付费代码签名发布策略、MyGo Updater 签名更新流程、GitHub Actions 发布工作流以及验收方式。安装说明见 [INSTALL.md](INSTALL.md)。

## 1. 签名与发布策略

- 不申请 Apple Developer ID，不进行 Apple Notarization。
- 不购买 Windows Authenticode 代码签名证书。
- macOS 使用 MyGo 默认 Ad-hoc 签名，不配置 Apple 签名凭据。
- Windows 不进行 Authenticode 签名，用户可能看到 SmartScreen 提示。
- Linux 不要求 GPG 软件包签名。
- **保留 MyGo Updater 的 Ed25519 更新签名**：更新归档与每平台更新 Manifest 由 MyGo CLI 用更新私钥签名，应用内编译进公钥并在安装更新前验证。
- 发布资产使用 `SHA256SUMS` 做下载完整性校验；不通过付费证书签名。

当前仓库只需要一个 GitHub Actions Secret：

| Secret | 说明 |
|---|---|
| `MYGO_UPDATER_PRIVATE_KEY` | `mygo keygen` 生成的 `mygo-update.key` 文件内容（Ed25519 私钥，不是文件路径） |

私钥只保存在仓库 Secrets 和本地安全位置，不写入源码、`mygo.json` 或 Git；`mygo.json` 只保存对应的公钥。公钥来自本机 `mygo-update.pub`，当前配置为：

```json
"updates": {
  "publicKey": "pGiNg8PUJkhyv0ws0BzR5YAJFUmqxSzoxYq0bJ9iAxU=",
  "github": "gelinpolin/paper"
}
```

> `updates.github` 必须是**公开仓库**，已安装的应用才能匿名访问 `https://github.com/gelinpolin/paper/releases/...` 获取更新 Manifest 和归档。仓库保持私有时，应用内更新无法从 GitHub 下载；本地验收可使用测试更新源。

## 2. 应用内更新（MyGo Updater）

Paper 在 `main.go` 中使用官方 `github.com/egoist/mygo/plugins/updater` 插件：

```go
mygo.Use(updater.Plugin)
```

- 启动约 10 秒后在后台检查更新，之后每 24 小时检查一次。
- `File > Check for Updates…`（中文：`文件 > 检查更新…`）可手动立即检查。
- 更新窗口显示新版本号、Markdown 版本说明（来自 `CHANGELOG.md` 的 `## <version>` 章节）以及安装、稍后提醒、跳过此版本等按钮；支持下载进度、自动下载选项和安装后重启。
- 更新文件签名验证失败、大小不符、下载中断或解压/替换失败时，应用不会破坏现有安装：新文件先在应用目录旁的临时位置校验/解压，验证通过后才替换；失败时删除临时目录并保持旧版本可运行。
- `install.sh` 在脚本同目录存在 `paper-<version>-<target>.tar.gz` 时优先使用该本地归档；否则（仓库公开时）从最新 Release 的 Manifest 下载并用 OpenSSL 3.0+ 校验 Ed25519 签名后安装。
- 更新后的首次启动若在显示窗口前崩溃/退出，下次启动会自动回滚到之前的版本（MyGo Updater rollback 机制）。
- 更新偏好保存在用户数据目录的 `updater.json`（自动检查、自动下载、跳过版本等）。

### 应用在哪里支持自动更新

| 安装方式 | 更新方式 |
|---|---|
| Linux AppImage | 应用内 MyGo Updater：替换运行中的 AppImage 文件，并校验 `appImage` 签名 |
| Linux `install.sh`（`~/.local/paper.app`） | 应用内 MyGo Updater：安装目录可写，更新后替换应用目录文件并刷新桌面条目 |
| Linux DEB / RPM（`/opt/paper`） | **由 APT/DNF 等系统包管理器更新**；包管理器安装的应用不可自我更新，`mygo.Updater.Enabled()` 为 false |
| macOS DMG 拖入可写的 `/Applications` 或 `~/Applications` | 应用内 MyGo Updater（替换应用包，退出后生效） |
| macOS `install.sh` | 下载并校验签名归档，安装到 `/Applications` 或可写时回退 `~/Applications`；之后由应用内 Updater 更新 |
| Windows NSIS 当前用户安装（`%LOCALAPPDATA%\Programs\Paper`） | 应用内 MyGo Updater（安装目录可写，退出/重启后生效并刷新卸载项） |
| Windows 便携可执行文件 | 需确保所在目录可写；否则无法自我更新 |

## 3. 发布工作流

[.github/workflows/release.yml](../.github/workflows/release.yml) 在推送 `v*` 标签或手动 `workflow_dispatch`（输入版本标签与是否预发布）时触发：

| Job | Runner | 内容 |
|---|---|---|
| `meta` | ubuntu-latest | 解析版本标签（去掉前导 `v`） |
| `prepare-release` | ubuntu-latest | 确保 Tag 存在、校验 `v${mygo.json.version}` 与 Tag 一致、创建或复用草稿 Release；已发布的 Release 直接失败拒绝覆盖 |
| `verify` | ubuntu-latest | checkout Release Tag；校验版本一致；gofmt、`go mod tidy -diff`、build、vet、`go test`（不再在 Release 中跑 `-race`；race 在 PR CI 的 `ci.yml` UI job 中执行） |
| `package-linux` | ubuntu-latest | checkout Release Tag；`go tool mygo build -platform linux/amd64,linux/arm64 -upload`；生成本 job 的 checksum fragment |
| `package-macos` | macos-latest | checkout Release Tag；`go tool mygo build -platform darwin/universal -upload`（Ad-hoc 签名）；生成 checksum fragment |
| `package-windows` | ubuntu-latest | checkout Release Tag；安装 `nsis` 后 `go tool mygo build -platform windows/amd64,windows/arm64 -upload`（无 Authenticode 签名）；生成 checksum fragment |
| `publish` | ubuntu-latest | 汇总 checksum fragments、通过 GitHub Asset 列表核对全部资产、合并并上传 `SHA256SUMS`，将草稿发布为正式/预发布 Release（发布前再次确认仍为 Draft） |

工作流关键点：

- 使用 `go.mod` 中的 `tool github.com/egoist/mygo/cmd/mygo`（`v1.0.0-beta.16`）调用 `go tool mygo`；Actions 使用当前稳定主版本（`checkout@v7`、`setup-go@v7`、`upload-artifact@v7`、`download-artifact@v8`）。
- `prepare-release` 在 `workflow_dispatch` 且远端没有 Tag 时按提交创建 Tag（已有 Tag 时以 Tag 指向的提交为准）；所有 `verify`/打包/发布 job 都显式 `checkout` `${{ needs.meta.outputs.tag }}`，不依赖手动触发时选择的分支。
- 版本一致性：`v$(jq -r .version mygo.json)` 必须等于 Release Tag；构建命令不再传 `-version`，直接使用 `mygo.json` 中的版本，避免参数掩盖配置错误。
- 打包步骤通过 `MYGO_UPDATER_PRIVATE_KEY: ${{ secrets.MYGO_UPDATER_PRIVATE_KEY }}` 读取更新私钥，并使用 `GH_TOKEN` 将资产上传到草稿 Release。
- 打包 job 与 `verify` 在 `prepare-release` 之后并行执行；`publish` 等待 `verify` 与全部平台成功，任一失败都不会发布。
- 每个打包 job 在上传后运行 `scripts/release-checksums.sh` 计算本平台上传产物的 SHA-256（含更新 Manifest 与安装脚本，GitHub 将 `~` 规范化为 `.`），作为小型 artifact 上传；`publish` 只用 `gh release view --json assets` 获取资产名，运行 `scripts/merge-release-checksums.sh` 校验“Release 全部资产（`SHA256SUMS` 除外）与校验和条目完全一致、无重复/遗漏”，上传合并后的 `SHA256SUMS`。不再在 publish 中重新下载大型资产。
- `prepare-release` 与 `publish` 都会检查 Release 状态：如果 Release 已正式发布则拒绝继续/覆盖；`workflow_dispatch` 的草稿可复用，失败重跑不会覆盖已发布 Release。
- 版本号包含 `-`（预发布）或手动输入 `prerelease=true` 时，Release 标记为 prerelease。

### 版本说明要求

`mygo.json` 配置了 `updates` 后，MyGo 构建会从 `CHANGELOG.md` 读取 `## <version>` 章节作为更新 Manifest 的发布说明；缺少对应章节会导致构建失败。例如发布 `v0.1.0` 需要 `CHANGELOG.md` 中存在：

```markdown
## [0.1.0] - 2026-12-29
...
```

## 4. 发布资产

`mygo build -upload` 上传的资产由 MyGo 的更新清单和安装脚本引用，名称应保持稳定：

- **公共**
  - `SHA256SUMS`（各打包 job 计算本平台产物的 SHA-256 片段，`publish` 合并、校验覆盖全部 Release 资产并上传，不含 `SHA256SUMS` 自身）
  - `install.sh`（Linux 用户目录安装/macOS 安装脚本；下载最新 Manifest 并校验 Ed25519 签名）
  - `install.ps1`（Windows 安装脚本；校验安装程序 SHA-256）
- **Linux**
  - `paper_<version>_<arch>.deb`、`paper-<version>-1.<rpm_arch>.rpm`
  - `paper-<version>-linux-<appimage_arch>.AppImage`（同时登记在 Manifest 的 `appImage`）
  - `paper-<version>-linux-<arch>.tar.gz`（应用更新归档，也是 `install.sh` 安装源）
  - `update-linux-amd64.json`、`update-linux-arm64.json`
- **macOS**
  - `paper-<version>.dmg`（Ad-hoc 签名，未公证）
  - `paper-<version>-darwin-universal.tar.gz`（应用更新归档）
  - `update-darwin-universal.json`
- **Windows**
  - `paper-setup-<version>-<arch>.exe`（NSIS 安装程序，未签名）
  - `paper-<version>-windows-<arch>.tar.gz`（应用更新归档）
  - `update-windows-amd64.json`、`update-windows-arm64.json`
- **增量更新**（后续版本且已有已发布 Manifest 时）：`paper-<from>-to-<to>-<target>.delta`，并在 Manifest 的 `deltas`/`previous` 中登记。

说明：

- MyGo `-upload` 不把便携版 `Paper.exe`、Arch PKGBUILD 源码包和图标作为独立资产上传；这些仍可在本地 `mygo build` 的 `build/` 目录找到。Windows 用户请使用 NSIS 安装程序；Arch 用户可使用 `paper-<version>-linux-<arch>.tar.gz` 或本地生成的 `PKGBUILD`。
- 预发布版本的 Debian/RPM 包在本地 MyGo 输出中会把版本号里的 `-` 规范化为 `~`；GitHub 上传资产时可能将 `~` 显示为点号。`scripts/release-checksums.sh` 按 GitHub 资产名（`~`→`.`）计算校验和，`publish` 以实际 `gh release view` 资产名做集合校验。
- 此前按平台/发行版把资产重命名为分组名称的发布后处理已移除：这些名称会被 `update-<target>.json` 的 URL、`install.sh`/`install.ps1` 与 Updater 直接引用，重命名会导致下载、签名校验或 `install.sh` 找不到归档；因此资产保持 MyGo 固定名称，GitHub Release 按名称排序。

## 5. 密钥生成与配置

首次搭建更新密钥（本仓库已生成，`mygo.json` 已配置公钥）：

```sh
go tool mygo keygen
# 默认将 mygo-update.key / mygo-update.pub 写入用户配置目录的 mygo/update-keys
```

GitHub Actions Secrets 配置：

```sh
gh secret set MYGO_UPDATER_PRIVATE_KEY --repo gelinpolin/paper < path/to/mygo-update.key
```

安全要求：

- 私钥不要提交到 Git；`.gitignore` 已忽略常见证书/密钥文件。
- 丢失私钥会导致已安装应用无法验证后续更新；泄露私钥则他人可以发布被现有应用接受的更新，必须妥善备份并限制访问。
- 更新签名密钥与 macOS/Windows 代码签名证书无关；本项目不使用付费代码签名证书。

## 6. 本地构建与更新验证

```sh
MYGO_UPDATER_PRIVATE_KEY="$(cat path/to/mygo-update.key)" \
  MYGO_LDFLAGS="-X main.version=0.1.0" \
  go tool mygo build -platform linux/amd64 -version 0.1.0
```

- 构建输出含 `update-linux-amd64.json`、`paper-0.1.0-linux-amd64.tar.gz` 和 `SHA256SUMS`；私钥必须与 `updates.publicKey` 匹配，否则构建失败。
- 不带私钥时可以构建应用和 Linux 安装包，但不会写更新 Manifest（非 Linux 目标也不会生成更新归档）。
- 上传需要 `-upload`、`GH_TOKEN` 和 `MYGO_UPDATER_PRIVATE_KEY`；先创建草稿 Release。
- 本地更新验收可使用环回 HTTP 测试源：MyGo 的更新器允许 `127.0.0.1` HTTP（生产源要求 HTTPS），可用 `MYGO_LDFLAGS` 覆盖 `github.com/egoist/mygo.packageUpdateFeed`，验证签名通过/被篡改拒绝/失败不破坏安装/重启生效与回滚。

## 7. 发布前检查清单

- [ ] `mygo.json` 的 `version` 与发布 Tag 一致（`v${mygo.json.version} == Tag`），且 `CHANGELOG.md` 存在对应版本的 `## <version>` 章节。
- [ ] `mygo.json` 的 `updates.publicKey` 与 `MYGO_UPDATER_PRIVATE_KEY` 对应的私钥匹配，且 `updates.github` 指向公开仓库（或在正式发布前将仓库设为公开）。
- [ ] 本地 `gofmt -l .`、`go mod tidy -diff`、完整测试与 `-race` 通过。
- [ ] 不配置任何付费签名 Secrets；macOS 为 Ad-hoc/未公证，Windows 与 Linux 未签名。
- [ ] 发布后从干净环境下载各平台包，核对 `SHA256SUMS`，并验证安装、卸载、文件关联。
- [ ] 按 [TESTING.md](TESTING.md) 完成对应平台的安装与更新验收（DEB/RPM 安装卸载、Windows 安装器快捷方式/卸载、macOS DMG 与 `install.sh` 安装/卸载/重装、三平台更新签名验证/下载/安装/重启、失败不破坏现有安装、包管理器与自更新的区分）。

## 8. 已知边界

- 仓库当前为私有；在仓库改为公开前，GitHub 发布源上的应用内更新无法匿名下载。CI 发布和本地测试源不依赖仓库公开。
- macOS 产物为 Ad-hoc 签名且未公证，首次打开可能触发 Gatekeeper 提示；Windows 未签名，可能触发 SmartScreen 提示；Linux 包无 GPG 签名。
- DEB/RPM 安装由系统包管理器持有，应用内不自我更新；应用更新只覆盖 AppImage、`install.sh` 用户目录安装、可写的 macOS 应用包与 Windows 当前用户安装。
- 真实三平台发布/更新验收结果记录在 [TESTING.md](TESTING.md) 与 [PROJECT_STATE.md](PROJECT_STATE.md)；未执行的验证不能视为通过。
