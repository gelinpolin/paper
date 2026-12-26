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
- 发布工作流的签名 Secrets 处理（macOS `.p12`/公证凭据、Windows `.pfx` 密码）以及临时 keychain 清理。

固定上游模块（`github.com/egoist/mygo`、`caelyreth/untie`、Pele/goja、`fpdf`、`golang.org/x/image` 等）中的问题也应报告给上游；如果影响 Paper 的威胁模型，请同时告知我们。

## 依赖与安全更新流程

- 运行时依赖固定在 `go.mod` / `go.sum`；MyGo 平台版本使用精确版本，升级时必须完成构建/vet/测试/race 验证，平台契约变化时记录 ADR。不要添加未固定的运行时依赖，也不要未经 ADR 与维护者批准 fork MyGo。
- MyGo CLI 用于打包和发布，版本固定在 `.github/workflows/release.yml` 的 `MYGO_CLI` 中（当前 `v1.0.0-beta.16`），应与 `go.mod` 中的 MyGo 版本保持一致；不要将其作为未固定的命令随意升级。
- 更新流程：
  1. 在 `go.mod` 中升级依赖；
  2. 运行 `go mod tidy`，一并提交 `go.mod`/`go.sum`；
  3. 运行 `gofmt -l .`、`env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`、`go vet ./...`、`go mod tidy -diff`、完整测试与 `-race`；
  4. 版本、许可证或内嵌字体变化时更新 `THIRD_PARTY_NOTICES.md`；
  5. 用户可见或兼容性变化记录到 `CHANGELOG.md`。
- 漏洞扫描是文档化的可选本地检查（需要访问 Go 漏洞数据库网络）：`go run golang.org/x/vuln/cmd/govulncheck@latest ./...`。它不是当前 CI 的必需 job；在更新依赖或准备发布时运行，并跟踪/修复发现项。`go mod verify` 可离线检查已下载模块的校验和。

## 发布产物与签名

- 发布工作流（`.github/workflows/release.yml`）使用 MyGo 原生打包生成 Linux 包、macOS universal DMG 和 Windows 安装程序/便携版，并发布 `SHA256SUMS` 供用户校验。
- Linux 包没有内置代码签名，依赖 `SHA256SUMS` 做完整性校验。
- macOS 与 Windows 包在配置了仓库 Secrets 时自动签名（macOS 额外公证）；未配置时为 ad-hoc 签名/未签名并带有警告，文档中明确说明。
- 证书、私钥、密码绝不提交到仓库（`.gitignore` 忽略 `*.p12`、`*.pfx`、`*.pem`、`*.key`、`.env*`、`certs/` 等）；CI 只在 runner 临时目录解码证书、在运行时临时修改 `mygo.json`（不提交），并在任务结束时删除临时 keychain。
- 发布流程与 Secrets 配置见 [docs/RELEASE.md](docs/RELEASE.md)。
