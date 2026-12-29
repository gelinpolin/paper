# Security Policy

Paper 是一个用 Go 与 MyGo Native UI 编写的本地原生 Markdown 编辑器。本文档说明如何报告安全漏洞、支持版本，以及依赖与发布产物的安全更新流程。

## 支持的版本

Paper 目前处于 pre-1.0 阶段，安全修复在 `main` 分支开发。发布标签出现后，会在此列出维护中的版本线；在此之前请以最新 `main` 为准。

## 报告漏洞

**不要为疑似漏洞创建公开 Issue。**

请使用本仓库的 GitHub 私密漏洞报告（Private Vulnerability Reporting）：

1. 打开 <https://github.com/gelinpolin/paper/security>，选择 **Report a vulnerability**。
2. 尽可能包含：
   - 受影响的提交、分支或发布版本；
   - 平台与运行时（Linux/macOS/Windows、Go 版本、GTK/运行时说明）；
   - 复现步骤或最小 PoC；
   - 影响范围和建议的缓解方式。

请不要附带真实文档、凭据、访问令牌或个人信息。如果私密报告不可用，可先创建一个不含漏洞细节的最小公开 Issue，请求维护者提供私密渠道，在建立私密沟通前不要公开利用细节。

维护者会确认报告、调查并协调修复与披露；请给修复留出合理时间，再公开细节。

## 安全相关范围

以下方面在报告或修复漏洞时值得重点检查：

- 文档加载/保存（UTF-8 校验、原子替换、文件权限）；
- 用户数据目录下的恢复副本（recovery sidecar）；
- HTML/CSS 解析与独立 HTML 导出中的转义及危险 URL 过滤；
- 内嵌渲染器与脚本（MyGo Markdown 解析器、Untie 数学、Pele/goja Mermaid）的资源限制与超时；
- 本地文件链接、工作区文件树的路径包含与删除守卫；
- 图片剪贴板/拖放导入校验与 `assets/` 写入；
- 依赖固定与发布产物完整性；
- 更新签名密钥的处理（`MYGO_UPDATER_PRIVATE_KEY` 仅存于 GitHub Actions Secrets 与本地安全位置）、更新 Manifest/归档的 Ed25519 签名验证，以及应用内更新替换/回滚逻辑。

固定上游模块（`github.com/egoist/mygo`、`caelyreth/untie`、Pele/goja、`fpdf`、`golang.org/x/image` 等）中的问题也应报告给上游；如果影响 Paper 的威胁模型，请同时告知我们。

## 依赖与安全更新流程

- 运行时依赖固定在 `go.mod` / `go.sum`；MyGo 平台版本使用精确版本，升级时必须完成构建/vet/测试/race 验证，平台契约变化时记录 ADR。不要添加未固定的运行时依赖，也不要未经 ADR 与维护者批准 fork MyGo。
- MyGo CLI 用于打包和发布，版本通过 `go.mod` 的 `tool github.com/egoist/mygo/cmd/mygo` 固定（当前 `v1.0.0-beta.16`），与运行时依赖的 MyGo 版本保持一致；CI 与本地统一使用 `go tool mygo`，不要随意升级或改用未固定版本。
- 更新流程：
  1. 在 `go.mod` 中升级依赖；
  2. 运行 `go mod tidy`，一并提交 `go.mod`/`go.sum`；
  3. 运行 `gofmt -l .`、`env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`、`go vet ./...`、`go mod tidy -diff`、完整测试与 `-race`；
  4. 版本、许可证或内嵌字体变化时更新 `THIRD_PARTY_NOTICES.md`；
  5. 用户可见或兼容性变化记录到 `CHANGELOG.md`。
- 漏洞扫描是文档化的可选本地检查（需要访问 Go 漏洞数据库网络）：`go run golang.org/x/vuln/cmd/govulncheck@latest ./...`。它不是当前 CI 的必需 job；在更新依赖或准备发布时运行，并跟踪/修复发现项。`go mod verify` 可离线检查已下载模块的校验和。

## 发布产物与签名

- 发布采用无付费代码签名证书策略：不申请 Apple Developer ID、不做 Apple Notarization、不购买 Windows Authenticode 证书；macOS 使用 MyGo 默认 Ad-hoc 签名且未公证，Windows 未签名，Linux 不做 GPG 软件包签名。用户可能看到 Gatekeeper/SmartScreen 提示，下载完整性依赖 `SHA256SUMS`。
- 发布工作流（`.github/workflows/release.yml`）使用 MyGo 原生打包并通过 `go tool mygo build ... -upload` 生成 Linux 包、macOS universal DMG、Windows 安装程序、各平台签名更新归档与 `update-<target>.json` 更新 Manifest；`publish` 在 Draft Release 上删除 `install.sh`/`install.ps1`，按平台/发行版分组重命名资产并同步改写 Manifest 中指向本 Release 的 URL（不修改签名），再生成 `SHA256SUMS` 并发布。安装说明写在 README 与 `docs/INSTALL.md`。
- **保留 MyGo Updater 的 Ed25519 更新签名**：应用内更新在下载后验证 Manifest 与归档的 Ed25519 签名；`mygo.json` 只保存公钥，私钥仅通过 GitHub Secrets 的 `MYGO_UPDATER_PRIVATE_KEY` 提供，不写入源码、配置或 Git。
- 更新私钥、`.env*`、证书和生成的安装包/归档已由 `.gitignore` 忽略，绝不提交到仓库。CI 发布使用 `MYGO_UPDATER_PRIVATE_KEY` Secret 与 `GH_TOKEN`，不配置任何付费签名 Secrets。
- 发布流程、密钥管理与更新源要求见 [docs/RELEASE.md](docs/RELEASE.md)。
