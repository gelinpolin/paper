# 发布流程与签名

本文档说明如何发布 Paper、各平台产物如何生成、如何配置可选的 macOS/Windows 代码签名与公证，以及验证方式。安装与本地构建见 [INSTALL.md](INSTALL.md)。

## 1. 触发方式与工作流

[.github/workflows/release.yml](../.github/workflows/release.yml) 在以下情况触发：

- 推送匹配 `v*` 的标签（例如 `git tag v0.1.0 && git push origin v0.1.0`）；
- 手动 `workflow_dispatch`，填写版本标签（如 `v0.1.0`）和是否预发布。

工作流包含以下 job：

| Job | Runner | 内容 |
|---|---|---|
| `meta` | ubuntu-latest | 解析版本标签（去掉前导 `v`），输出 `tag`/`version` |
| `verify` | ubuntu-latest | gofmt、`go mod tidy -diff`、build、vet、完整测试与 `-race` |
| `package-linux` | ubuntu-latest | 用 MyGo CLI 构建 Linux amd64/arm64 包并整理发布资产 |
| `package-macos` | macos-latest | 用 MyGo CLI 构建 universal `Paper.app` 与 `.dmg`，按 Secrets 签名/公证 |
| `package-windows` | windows-latest | 用 MyGo CLI 构建 amd64/arm64 NSIS 安装程序与便携版，按 Secrets 签名 |
| `publish` | ubuntu-latest | 下载全部资产，生成 `SHA256SUMS`，创建或更新 GitHub Release |

MyGo CLI 版本由工作流顶层环境变量 `MYGO_CLI: v1.0.0-beta.16` 固定，应与 `go.mod` 中的 `github.com/egoist/mygo` 版本保持一致；升级时同时修改 `go.mod`、`docs/INSTALL.md` 与工作流。所有打包任务都通过：

```sh
MYGO_LDFLAGS="-X main.version=<version>" \
  go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 build \
  -platform <targets> -version <version>
```

完成。版本号来自标签 `v<version>`，同时写入包文件名（`-version`）和 `paper --version`（`MYGO_LDFLAGS`）。

## 2. 发布资产

`publish` 上传到 GitHub Release 的资产（版本号以 `0.1.0` 为例）：

- **Linux**
  - `paper-0.1.0-linux-amd64.tar.gz`、`paper-0.1.0-linux-arm64.tar.gz`
  - `paper-0.1.0-linux-install.sh`（内容取自 amd64 构建；脚本按 `uname` 选择当前架构的归档）
  - `paper_0.1.0_amd64.deb`、`paper_0.1.0_arm64.deb`
  - `paper-0.1.0-1.x86_64.rpm`、`paper-0.1.0-1.aarch64.rpm`
  - `paper-0.1.0-linux-x86_64.AppImage`、`paper-0.1.0-linux-arm64.AppImage`
  - `paper-0.1.0-archlinux-amd64.tar.gz`、`paper-0.1.0-archlinux-arm64.tar.gz`（Arch 源码包：`PKGBUILD` + 应用归档 + 256/512 图标）
- **macOS**
  - `paper-0.1.0.dmg`（universal `Paper.app`）
- **Windows**
  - `paper-setup-0.1.0-amd64.exe`、`paper-setup-0.1.0-arm64.exe`
  - `paper-0.1.0-windows-amd64.exe`、`paper-0.1.0-windows-arm64.exe`（便携版，由 MyGo 生成的 `Paper.exe` 重命名）
- 预发布版本（例如 `0.1.0-rc.1`）在本地 MyGo 输出中 Debian/RPM 文件名会把版本号中的 `-` 规范化为 `~`（`paper_0.1.0~rc.1_amd64.deb`、`paper-0.1.0~rc.1-1.x86_64.rpm`）；工作流按通配符收集，并在发布前把文件名中的 `~` 规范化为 `-`（`paper_0.1.0-rc.1_amd64.deb`、`paper-0.1.0-rc.1-1.x86_64.rpm`），确保 `SHA256SUMS` 与 GitHub Release 资产名一致。
- **校验**
  - `SHA256SUMS`（对上述全部文件生成的 SHA-256，标准 `sha256sum` 格式）

本地校验：

```sh
sha256sum -c SHA256SUMS        # Linux / Git Bash
shasum -a 256 -c SHA256SUMS    # macOS
```

## 3. 代码签名与公证

所有签名都是**可选的**：未配置对应 Secrets 时工作流仍会完成打包并发布，但产生未签名/未公证的包。

### 3.1 macOS（Developer ID + 公证）

需要的 GitHub Secrets：

| Secret | 说明 |
|---|---|
| `MACOS_CERTIFICATE` | Apple Developer ID Application 证书的 `.p12` 文件，base64 编码 |
| `MACOS_CERTIFICATE_PASSWORD` | 导出 `.p12` 时设置的密码 |
| `MACOS_SIGNING_IDENTITY` | 完整签名身份名，例如 `Developer ID Application: Your Name (TEAMID)`（用 `security find-identity -v -p codesigning` 查看） |
| `APPLE_ID` | 用于公证的 Apple ID（可选，需与下面两项同时配置） |
| `APPLE_TEAM_ID` | Apple Developer Team ID |
| `APPLE_APP_PASSWORD` | Apple ID 的 app-specific password |

行为：

1. 若 `MACOS_CERTIFICATE`、`MACOS_CERTIFICATE_PASSWORD`、`MACOS_SIGNING_IDENTITY` 都存在，工作流创建临时 keychain，导入 `.p12`，配置 `security set-key-partition-list`，并把该 keychain 加入用户搜索列表。
2. 若 `APPLE_ID`、`APPLE_TEAM_ID`、`APPLE_APP_PASSWORD` 也都存在，调用 `xcrun notarytool store-credentials "paper-notary" --keychain <临时 keychain>` 保存公证凭据。
3. 工作流在 runner 上临时修改工作区 `mygo.json`（**不会提交**）：设置 `macos.signingIdentity`；配置了公证凭据时再设置 `macos.notarize = {"keychainProfile": "paper-notary", "keychain": "<临时 keychain>"}`。
4. MyGo 使用 `codesign`（Developer ID、hardened runtime、安全时间戳）签名 `Paper.app`；若配置了 `notarize`，依次公证 app 与 DMG 并把票据 staple 到两者。
5. 构建后验证：已签名时执行 `codesign --verify --deep --strict --verbose=2`；已公证时用 `xcrun stapler validate` 校验 app 与 DMG。
6. 无论成功与否，收尾步骤删除临时 keychain。

回退行为：

- **没有签名 Secrets**：MyGo 使用默认的 ad-hoc 签名（`signingIdentity: "-"`），DMG 未公证；工作流发出 warning。
- **有签名 Secrets、没有公证凭据**：生成 Developer ID 签名但未公证的 DMG；工作流发出 warning。
- **只有公证凭据、没有签名 Secrets**：不进行公证（公证必须配合 Developer ID 身份）；工作流按未签名回退。

本地准备 `.p12`：

1. 在 Keychain Access 中找到 `Developer ID Application` 证书，导出为 `.p12` 并设置密码。
2. 编码后写入 GitHub Secret：`base64 -i DeveloperID.p12 | pbcopy`（macOS）。
3. 将身份名（`security find-identity -v -p codesigning` 的输出）写入 `MACOS_SIGNING_IDENTITY`；不要包含多余引号或换行。
4. 公证密码是 Apple ID 的 app-specific password，不是 Apple ID 登录密码。

本地手动签名/公证（可选）：把证书导入登录 keychain，执行 `xcrun notarytool store-credentials <profile> ...`，然后在本地 `mygo.json`（不要提交）中设置 `macos.signingIdentity` 与 `macos.notarize`，再执行 `mygo build -platform darwin/universal`。也可以用 `mygo build -sign "Developer ID Application: ..."` 临时指定身份。

### 3.2 Windows（Authenticode）

需要的 GitHub Secrets：

| Secret | 说明 |
|---|---|
| `WINDOWS_CERTIFICATE` | 代码签名证书 `.pfx` 文件，base64 编码 |
| `WINDOWS_CERTIFICATE_PASSWORD` | `.pfx` 密码（MyGo 通过 `MYGO_WINDOWS_CERTIFICATE_PASSWORD` 读取） |

行为：

1. 若两个 Secret 都存在，工作流把 `.pfx` 解码到 `RUNNER_TEMP`，临时修改 `mygo.json` 添加 `windows.certificate` 绝对路径（**不会提交**）。
2. 构建步骤把密码通过 `MYGO_WINDOWS_CERTIFICATE_PASSWORD` 传给 MyGo；在 Windows runner 上 MyGo 使用 `signtool` 对 `Paper.exe`、NSIS 安装程序及其卸载程序签名（时间戳服务器默认 `http://timestamp.digicert.com`，可通过 `windows.timestampUrl` 配置）。
3. 构建后用 `Get-AuthenticodeSignature` 检查安装程序与便携版的状态必须为 `Valid`。

回退行为：未配置两个 Secret 时，`mygo.json` 不添加签名配置，产物为未签名可执行文件/安装程序；工作流发出 warning。

本地准备 `.pfx`：从证书颁发机构或 Windows 证书管理器导出代码签名证书（含私钥）为 `.pfx`，设置密码，base64 编码后写入 `WINDOWS_CERTIFICATE`。在非 Windows 系统上本地签名需要 `osslsigncode`（MyGo 会自动调用）；Windows 上使用 Windows SDK 的 `signtool`。

### 3.3 Linux

MyGo 的 Linux 包格式没有内置代码签名步骤；当前发布流程对 Linux 产物提供 `SHA256SUMS` 做完整性校验。发行版仓库签名（如 GPG 签名 deb/rpm）不在当前范围内。

### 3.4 安全注意事项

- 绝不把证书、私钥、密码或 `.p12`/`.pfx` 提交到仓库；`.gitignore` 已忽略这些文件。
- GitHub Actions 会屏蔽 Secrets 的日志输出；临时 keychain 与 `.p12`/`.pfx` 只存在于 runner 临时目录，工作流结束时清理 keychain。
- `mygo.json` 中的签名配置是 CI 运行时注入的；不要为了本地测试把真实证书路径写入仓库文件。
- 建议只在受保护的分支/标签上允许发布，并限制有权限写入仓库 Secrets 的成员范围。

## 4. 本地构建每个平台

```sh
# Linux amd64 + arm64（任意支持 Go 的主机可交叉构建）
MYGO_LDFLAGS="-X main.version=0.1.0" \
  go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 build \
  -platform linux/amd64,linux/arm64 -version 0.1.0

# macOS universal（必须在 macOS 上生成 DMG 与签名）
MYGO_LDFLAGS="-X main.version=0.1.0" \
  go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 build \
  -platform darwin/universal -version 0.1.0

# Windows amd64 + arm64（NSIS 安装程序在 Windows 上自动下载；其他系统需安装 nsis）
MYGO_LDFLAGS="-X main.version=0.1.0" \
  go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 build \
  -platform windows/amd64,windows/arm64 -version 0.1.0
```

产物在 `build/<goos>-<arch>/`。完整字段与产物说明见 [INSTALL.md](INSTALL.md)。

## 5. 发布前检查清单

- [ ] `gofmt -l .` 无输出；`go mod tidy -diff` 无差异。
- [ ] 本地全量 `go test -count=1 ./...` 与 `go test -race -count=1 ./...` 通过（无显示环境加 `env -u DISPLAY -u WAYLAND_DISPLAY`）。
- [ ] `CHANGELOG.md`、必要的文档与 `mygo.json` 版本/元数据已更新。
- [ ] 若需要签名：对应 Secrets 已配置并通过一次 dry-run/预发布验证。
- [ ] 标签符合 `v<version>` 格式；确认发布说明与预发布标记。
- [ ] 发布后从一个干净环境下载各平台包，校验 `SHA256SUMS`，并验证安装、卸载与文件关联。

## 6. 已知边界

- 本仓库当前没有配置真实签名证书；签名/公证的 GitHub Actions 路径需要在配置 Secrets 后首次运行时验证。未配置 Secrets 的未签名/ad-hoc 回退路径与 Linux 打包路径已在本地验证（见 [TESTING.md](TESTING.md) 和 [PROJECT_STATE.md](PROJECT_STATE.md)）。
- GitHub Release 发布只在 tag 或手动触发时发生；本地不执行 `gh release create/upload`。
- MyGo CLI 版本升级可能改变包文件名/签名行为；升级时请对照 MyGo 文档并重新验证各平台工作流。
