# Paper

**A native, source-first Markdown editor** · Go + [MyGo Native UI](https://github.com/egoist/mygo) · range-revealing Live Preview

[![CI](https://github.com/gelinpolin/paper/actions/workflows/ci.yml/badge.svg)](https://github.com/gelinpolin/paper/actions/workflows/ci.yml)
[![Release](https://github.com/gelinpolin/paper/actions/workflows/release.yml/badge.svg)](https://github.com/gelinpolin/paper/actions/workflows/release.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

<img src="docs/images/readme-editor.png" alt="Paper editing Markdown in a native window with live preview" width="100%">

Paper is a desktop Markdown editor written in Go with MyGo Native UI. It is not an Electron or WebView wrapper: the editor surface, tables, images, math, Mermaid diagrams, file tree and every control are drawn by the native UI toolkit. There is no browser, Node.js or JavaScript editor core.

The editing experience uses a source-first Live Preview: headings, emphasis, links, code, math, diagrams and tables render as formatted preview while the caret is away, and reveal the exact Markdown source when the caret enters the range. **Markdown source is the single source of truth**: the syntax tree, nodes, projections, decorations, layout caches and rendered widgets are derived state that can be discarded and rebuilt at any time. Rendering never silently rewrites your file; saving preserves line endings, whitespace and source spelling line by line.

[中文](README.md) · [Install & build](docs/INSTALL.md) · [User manual](docs/USER_MANUAL.md) · [Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md)

## Why Paper

- **Truly native, no browser attached**: pure Go + MyGo Native UI; no cgo, Bun, Node.js, WebKitGTK or WebView2. No Chromium/WebView runtime is loaded, and the Mermaid/math rendering engines unload after 5 seconds idle to release memory.
- **Source-first by design**: every formatting or structure command edits the source buffer; undo/redo operate on source; LF/CRLF/CR, a missing final newline, indentation and syntax spelling are preserved.
- **Accurate Live Preview**: markers are revealed by UTF-8 source ranges, with CJK, emoji and IME support; copying can produce rendered text or raw source.
- **Complete Markdown toolbox**: tables, syntax-highlighted code fences, math, Mermaid, a native HTML/CSS subset, footnotes, GitHub alerts, front matter and `[TOC]` are built in — no external LaTeX or browser required.
- **A real desktop workflow**: single-window tabs, a workspace file tree with directory watching, Quick Open, find/replace, outline, native open/save dialogs, session restore, crash-recovery sidecars, standalone HTML export, A4 PDF export and print preview.
- **English and Simplified Chinese UI**: follows the system locale or switches live without touching document source, selection or undo history.
- **Auditable engineering**: source-first architecture docs and ADRs, headless UI tests, race detector, fuzz/property tests and benchmark smoke jobs; CI covers Linux, macOS and Windows.
- **Native multi-platform packaging and in-app updates**: MyGo builds Linux `.deb`/`.rpm`/AppImage/tar.gz, macOS universal `.dmg` and Windows NSIS installers, publishing platform/distribution-grouped assets with signed update archives, update manifests and `SHA256SUMS`. The app embeds MyGo Updater (`File > Check for Updates…`) and verifies downloads and installs with its Ed25519 update signature. No paid code-signing certificates are purchased: macOS is ad-hoc and unnotarized, Windows is unsigned, and Linux packages have no GPG package signature.

## Screenshots

| Workspace and file tree | Dark theme |
|---|---|
| ![Workspace](docs/images/readme-workspace.png) | ![Dark theme](docs/images/readme-dark.png) |

| Settings dialog | Table editing |
|---|---|
| ![Settings](docs/images/readme-settings.png) | ![Table](docs/images/table-interaction.png) |

| Syntax highlighting | Math |
|---|---|
| ![Syntax highlighting](docs/images/code-syntax-highlighting.png) | ![Math](docs/images/math-rendering.png) |

| Mermaid diagram | Native HTML/CSS |
|---|---|
| ![Mermaid](docs/images/m5-mermaid-block.png) | ![HTML/CSS](docs/images/k2b-html.png) |

More screenshots (outline, images, table interactions, Mermaid zoom/full-screen, Source Code Mode and more) are in [`docs/images/`](docs/images/).

## Features

### Writing and rendering

- **Live Preview**: headings, bold/italic/strikethrough/underline, inline code, links, quotes, lists, tasks, tables, fenced code, images, HTML/CSS, math and Mermaid render in place; entering the source range reveals exact Markdown, leaving restores the preview.
- **Markdown extensions**: footnotes (`[^label]` references and definitions with indented continuation and CJK labels, HTML footnote list/backlinks and end-of-document PDF footnotes), GitHub alerts (`> [!NOTE|TIP|IMPORTANT|WARNING|CAUTION]`), YAML/TOML front matter at the start of the document (metadata card with export title fallback), standalone `[TOC]`/`[toc]`; source bytes are always preserved.
- **Syntax highlighting**: fenced code is highlighted through MyGo's pure-Go tokenizers.
- **Math**: inline and display formulas are typeset with Untie and the embedded STIX Two Math font, in pure Go with no external LaTeX.
- **Mermaid**: embedded goja runs Pele to render SVG; supports zoom, pan, full-screen viewing and in-place source editing. The full-screen viewer splits editable fenced source on the left with a live preview on the right; it never touches browser DOM or network.
- **Native HTML/CSS subset**: supported raw HTML blocks and paired inline tags draw basic CSS natively (color, font size, weight/style, text decoration, background, size, margin/padding, borders, radius, a flex subset and more); `<style>` rules affect display only and never run scripts or load external resources.
- **Images**: local PNG/JPEG/GIF/WebP/SVG loaded asynchronously; block, inline, inactive table-cell and raw HTML `<img>` images (including GitHub-style right-floated layout) plus a viewer with zoom, pan and Fit. The native image picker, PNG clipboard paste and file drop insert ordinary Markdown image syntax and copy files into `assets/` beside the document when needed.
- **Interactive tables**: direct cell editing, toolbar/context commands, row/column insertion and deletion, drag reorder, column resizing, multi-line `<br>` and CJK soft wrapping, rectangular multi-cell selection with TSV copy/cut/paste, expand/collapse and keyboard grid selection.
- **Find, replace and outline**: find/replace, go to line, outline sidebar, local links and `#heading` anchor jumps.

### Editing and navigation

- **Document tabs**: single-window tabs with independent source buffers and undo history; drag reorder, horizontal scrolling, an `All Tabs` menu, close/reopen and session restore for file-backed tabs.
- **Quick Open**: `Ctrl/Cmd+P` filters open tabs and workspace Markdown files.
- **Source Code Mode**: `Ctrl/Cmd+/` toggles between rendered view and full Markdown source editing.
- **Focus Mode (`F8`) and Typewriter Mode (`F9`)**: dim non-active editor text or keep the caret row centered; both are view-only and persisted in `settings.json`.
- **Practical shortcuts**: headings, quotes, lists, code fences, math blocks, tables, links, images and inline formatting all have shortcuts.
- **Settings dialog**: appearance (system/light/dark), body font size, zoom, sidebar and interface language; the Outline/Files sidebar is also mouse-resizable.

### Files, workspace and export

- **Native file workflow**: native open/save dialogs, recent files, explicit save only (no background autosave), Save/Discard/Cancel prompts on close or quit, external-change/deleted/read-only notices, and crash-recovery sidecars for file-backed tabs and untitled drafts.
- **Workspace**: the Workspace menu and file tree open folders, create files/folders, rename, move, move to system Trash and refresh; a directory watcher refreshes the tree, with in-tree drag moves and context menus.
- **Standalone HTML export**: `File > Export to HTML…` writes self-contained offline HTML with embedded CSS, no JavaScript, static SVG math and Mermaid, and highlighted code.
- **PDF export**: `File > Export to PDF…` writes a multi-page A4 PDF with an embedded font fallback stack (CJK, emoji, rare symbols), highlighted code, vector math, Mermaid, native HTML/CSS layout, paginated tables, heading bookmarks and clickable internal `#anchor` links; rendering runs in the background.
- **Print preview**: `File > Print (PDF Preview)…` renders a temporary A4 PDF and opens it in the system PDF viewer for printing (not an OS-native print dialog).
- **Local diagnostics**: logs go to `logs/paper.log` under the user data directory (1 MiB rotation, local only, no telemetry or network); `View > Open Log Folder` and `Copy Diagnostics` help diagnose issues.

## Installation

### Prebuilt packages

Download the assets for your platform from [GitHub Releases](https://github.com/gelinpolin/paper/releases) (each release includes `SHA256SUMS`):

| Platform | Architectures | Artifacts |
|---|---|---|
| Linux | amd64 / arm64 | `paper-<version>-linux-deb-<arch>.deb`, `paper-<version>-linux-rpm-<rpm_arch>.rpm`, `paper-<version>-linux-appimage-<appimage_arch>.AppImage`, `paper-<version>-linux-tar-<arch>.tar.gz` |
| macOS | universal (Intel + Apple Silicon) | `paper-<version>-macos-universal.dmg` (contains `Paper.app`) |
| Windows | amd64 / arm64 | `paper-<version>-windows-installer-<arch>.exe` (NSIS installer) |

Each release also contains per-platform update archives (`paper-<version>-linux-tar-<arch>.tar.gz`, `paper-<version>-macos-universal.tar.gz`, `paper-<version>-windows-update-<arch>.tar.gz`), `update-<target>.json` manifests and `SHA256SUMS`; see [docs/RELEASE.md](docs/RELEASE.md) for the full list. Release assets are grouped by platform/distribution and no longer include `install.sh`/`install.ps1` scripts; install directly as shown below.

Examples (using `0.1.0`; replace with the version you downloaded):

```sh
# Linux: Debian / Ubuntu
sudo apt install ./paper-0.1.0-linux-deb-amd64.deb
# Linux: Fedora / RHEL
sudo dnf install ./paper-0.1.0-linux-rpm-x86_64.rpm
# Linux: AppImage (needs FUSE; use --appimage-extract-and-run without FUSE)
chmod +x paper-0.1.0-linux-appimage-x86_64.AppImage && ./paper-0.1.0-linux-appimage-x86_64.AppImage
# Linux: tar.gz (extract and run ./paper)
mkdir paper-0.1.0 && tar -xzf paper-0.1.0-linux-tar-amd64.tar.gz -C paper-0.1.0 && ./paper-0.1.0/paper README.md

# macOS: open paper-0.1.0-macos-universal.dmg and drag Paper into Applications
# Windows: run paper-0.1.0-windows-installer-amd64.exe (per-user install)

# Verify downloads
sha256sum -c SHA256SUMS
```

Uninstall: `sudo apt remove paper` / `sudo dnf remove paper`; delete the AppImage or tar.gz files; move `Paper` from `Applications` to the Trash on macOS; uninstall `Paper` from Settings > Apps or the Start menu on Windows. DEB/RPM installs update through APT/DNF; AppImage, macOS app bundles and Windows per-user installs can check for updates in the app.

Requirements: Linux needs GTK 4.14 or newer at runtime (deb/rpm declare it; AppImage and tar.gz need system GTK 4.14+), macOS 13+, or Windows 10/11.

> **Signing and update notes**: This project does not buy paid code-signing certificates. macOS artifacts are ad-hoc signed by MyGo and not notarized, so Gatekeeper may warn on first launch (right-click > Open, or run `xattr -dr com.apple.quarantine /Applications/Paper.app`); Windows artifacts are unsigned and may trigger SmartScreen; Linux packages have no GPG package signature and should be verified with `SHA256SUMS`. In-app updates use MyGo Updater's Ed25519 signatures: AppImage, writable macOS app bundles and Windows per-user installs can check, download, install and relaunch from `File > Check for Updates…`; DEB/RPM installs are updated by APT/DNF, not in place. See [docs/RELEASE.md](docs/RELEASE.md) and [docs/INSTALL.md](docs/INSTALL.md).

### Build from source

Requires Go `1.27.3` or newer (see `go.mod`). No cgo, Node.js, Bun or WebView toolchain is needed. Linux runtime requires GTK 4.14+.

```sh
git clone https://github.com/gelinpolin/paper.git
cd paper

go build -o paper .
./paper README.md

# Inject a version string (used by --version)
go build -trimpath -ldflags "-s -w -X main.version=0.1.0" -o paper .

# Or use the Makefile (version from git describe)
make build
```

### Native packaging with MyGo

[mygo.json](mygo.json) declares the app identity, icon, file associations (`.md`/`.markdown`) and per-platform formats. Build native packages with the MyGo CLI:

```sh
MYGO_UPDATER_PRIVATE_KEY="$(cat path/to/mygo-update.key)" \
  MYGO_LDFLAGS="-X main.version=0.1.0" \
  go tool mygo build -platform linux/amd64,linux/arm64 -version 0.1.0
```

The MyGo CLI version is pinned by `tool github.com/egoist/mygo/cmd/mygo` in `go.mod` (`v1.0.0-beta.16`). Artifacts are written to `build/<goos>-<arch>/`; with the update private key set, MyGo also writes signed update archives and `update-<target>.json`. macOS DMGs require a macOS host; Windows installers require NSIS (downloaded automatically on Windows by MyGo). See [docs/INSTALL.md](docs/INSTALL.md) and [docs/RELEASE.md](docs/RELEASE.md) for the full matrix, update signing and release process.

## Shortcuts (selected)

| Action | Shortcut |
|---|---|
| Quick Open | `Ctrl/Cmd+P` |
| New / Open / Save / Save As | `Ctrl/Cmd+N` / `Ctrl/Cmd+O` / `Ctrl/Cmd+S` / `Ctrl/Cmd+Shift+S` |
| Next / previous tab | `Ctrl+Tab` / `Ctrl+Shift+Tab` |
| Reopen closed tab | `Ctrl/Cmd+Shift+T` |
| Find / replace | `Ctrl/Cmd+F` / `Ctrl+H` (macOS `Cmd+H`) |
| Source Code Mode | `Ctrl/Cmd+/` |
| Focus Mode / Typewriter Mode | `F8` / `F9` |
| Settings | `Ctrl/Cmd+,` |
| Print preview (renders a PDF and opens the system viewer) | `Ctrl/Cmd+Shift+P` |
| Toggle Outline / Files sidebar | `Ctrl/Cmd+Shift+L` / `Ctrl/Cmd+Shift+E` |
| Zoom In / Out / Actual Size | `Ctrl/Cmd+Shift+=` / `-` / `0` |

The full shortcut and menu reference is in the [user manual, section 14](docs/USER_MANUAL.md#14-右键菜单工具栏与快捷键总表) (Chinese).

## Development

The Go module is `github.com/gelinpolin/paper`. The core invariant is **Markdown source first**: parsing, projection, layout and rendering are derived state. Before changing code, read [AGENTS.md](AGENTS.md), [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) and the relevant ADRs in `docs/decisions/`.

```text
internal/document    source buffer and document lifecycle
internal/markdown    Markdown parsing and syntax tree (independent of MyGo UI)
internal/projection  Markdown syntax → visual replacements, blocks and decorations
internal/editing     editing commands (all commands edit the source buffer)
internal/shell       the only package importing MyGo ui/editor.View: editor, projection, interaction and lifecycle bridges
internal/export      HTML / PDF export
internal/htmlcss     native HTML/CSS subset parsing and style resolution
internal/math        Untie math typesetting
internal/mermaid     Pele/goja Mermaid SVG renderer
internal/workspace, recovery, settings, i18n, diag
```

Useful checks:

```sh
gofmt -l .                                             # must print nothing
go mod tidy -diff                                      # must show no diff
env -u DISPLAY -u WAYLAND_DISPLAY go build ./...
env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...
env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...
```

On a desktop session the `env -u DISPLAY -u WAYLAND_DISPLAY` prefix can be omitted. See [docs/TESTING.md](docs/TESTING.md) for test coverage and the manual verification matrix; CI lives in [`.github/workflows/ci.yml`](.github/workflows/ci.yml) and releases in [`.github/workflows/release.yml`](.github/workflows/release.yml).

Issues and pull requests are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) before submitting; report security issues privately as described in [SECURITY.md](SECURITY.md).

## Documentation

| Document | Contents |
|---|---|
| [docs/USER_MANUAL.md](docs/USER_MANUAL.md) | User manual: per-syntax guide, tables, math, Mermaid, HTML/CSS, shortcuts, file workflow and known limitations (Chinese) |
| [docs/INSTALL.md](docs/INSTALL.md) | Platform installation, building, MyGo native packaging, file associations and troubleshooting (Chinese) |
| [docs/RELEASE.md](docs/RELEASE.md) | Release process, free-distribution signing policy, MyGo Updater signing and artifact list (Chinese) |
| [docs/TESTING.md](docs/TESTING.md) | Automated tests, screenshots, performance and manual verification matrix |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Source-first architecture baseline and data flow |
| [docs/PRODUCT.md](docs/PRODUCT.md) · [docs/ROADMAP.md](docs/ROADMAP.md) | Product scope and milestones |
| [docs/decisions/](docs/decisions/) | Architecture Decision Records (ADRs) |
| [CONTRIBUTING.md](CONTRIBUTING.md) · [SECURITY.md](SECURITY.md) | Contribution guide and security policy |
| [CHANGELOG.md](CHANGELOG.md) · [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) | Changelog and third-party notices |

## Known limitations

- The Markdown parser is MyGo's built-in implementation and is not CommonMark-certified; every source change triggers a full parse, so very large documents may pause.
- HTML/CSS is a safe native subset: scripts never run and external resources are never loaded; media queries, full grid/flex and other features are not supported. PDF export is A4-only and does not do complex shaping or bidi reordering.
- Remote images are not downloaded; only local PNG/JPEG/GIF/WebP/SVG are loaded.
- No general split view, OS-native print dialog, or custom theme palette/font-family/shortcut editor; Focus/Typewriter Mode scope is documented in the user manual.
- Interface language support is English and Simplified Chinese only; CLI usage/errors, logs and some lower-level errors remain English.
- The per-platform real-window manual verification matrix (IME, system clipboard, accessibility, etc.) is still partly pending (see [docs/TESTING.md](docs/TESTING.md)); releases follow the free-distribution policy (macOS ad-hoc/unnotarized, Windows unsigned, Linux without GPG signatures), and in-app GitHub updates require the repository to be public.

See [user manual section 17](docs/USER_MANUAL.md#17-已知限制清单) for the complete list (Chinese).

## License

Paper is released under the [MIT License](LICENSE), Copyright (c) 2026 mew.

Third-party dependencies and embedded fonts (STIX Two Math, SIL OFL 1.1; Droid Sans family and scripts, Apache-2.0; Liberation Mono, Noto Sans Symbols/Symbols 2, Noto Emoji, NanumGothic, SIL OFL 1.1; DejaVu Sans, Bitstream Vera/Arev) are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
