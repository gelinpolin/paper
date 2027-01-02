# Changelog

Paper's notable changes, compiled from repository commits and dated history. Prerelease tags (for example `v0.1.0-rc.1`/`v0.1.0-rc.2`) have been published; entries are grouped by date rather than invented version numbers. Dates are commit dates in local history (Asia/Shanghai session timezone).

## [Unreleased]

- Added named coding theme presets (ADR 0054): GitHub Light/Dark, One Dark, Dracula, Nord, Solarized Light/Dark, Monokai, Tokyo Night and Catppuccin Mocha, selectable from Settings > Appearance alongside System/Light/Dark and persisted in `settings.json`. Each preset drives the MyGo UI palette, Markdown link/inline-code/alert/table-link colors, editor prose/syntax token colors and palette-driven Mermaid math/HTML previews; System/Light/Dark keep their existing behavior and all theme changes preserve source, selection and undo history.
- Fixed slow startup with large workspace folders (for example `~`): the file tree now materializes only the workspace root and folders the user expands, and every directory listing runs on a worker goroutine and posts back to the UI thread (ADR 0053). `SetPreferences`, `Mount` and refreshes no longer call recursive `workspace.Tree(root, 32)` on the main thread; stale listings are rejected by generation, expansion/selection/current-file reveal and workspace errors are preserved, and `workspace.ListDir`/`workspace.MarkdownFiles` avoid statting unrelated non-Markdown files before checking their names. Regression tests cover root-only initial listing, non-blocking mount while a listing is gated, and stale results after switching workspaces.
- Upgraded MyGo from `v1.0.0-beta.16` to `v1.0.0-beta.19` (latest upstream tag; no stable `v1.0.0`), with transitive `github.com/klauspost/compress` `v1.18.6` → `v1.20.5`.
- Adapted footnote label tests to MyGo beta.19's Unicode case-folded reference labels and added `TestFootnoteUnicodeCaseFoldAliases` (`Straße`/`STRASSE`, `İ`/`i\u0307`, `ﬀ`/`ff`).
- Settings dialog now stacks field labels above controls so every control stays inside the narrow dialog panel introduced by MyGo beta.19 (ADR 0048 amendment).
- Fixed heading markers staying hidden after clearing a heading's text: heading prefixes now reveal whenever the caret is on their line (ADR 0004), including empty headings and tab separators, and Backspace edits Markdown source characters one at a time (space, then each `#`) instead of removing the whole prefix at once; heading opening markers now include a tab separator.

## [0.1.0-rc.5] - 2026-12-29

Prerelease validating the grouped release asset layout and the removal of install scripts from Release assets.

- Removed `install.sh`/`install.ps1` from Release assets; installation instructions live in `README.md`, `README.en.md` and `docs/INSTALL.md`.
- Release assets use grouped platform/distro names: `paper-<version>-linux-{deb,rpm,appimage,tar}-...`, `paper-<version>-macos-universal.{dmg,tar.gz}`, `paper-<version>-windows-{installer,update}-...`; `update-<target>.json` names stay unchanged and their current-release URLs are rewritten (Ed25519 signatures unchanged). `scripts/release-checksums.sh` maps local MyGo outputs to the final names (including `.delta` deltas), and `scripts/prepare-release-assets.py` performs the rename/rewrite and writes the manifest checksum fragment on draft releases only. Previously published prereleases keep their original layout.

## [0.1.0-rc.4] - 2026-12-29

Prerelease validating the optimized release workflow (tag-specific checkout, version consistency check, Ubuntu Windows build with NSIS, per-job checksum fragments) and signed MyGo Updater updates.

- Release workflow optimization: kept `meta → prepare-release → parallel verify/package → publish`; moved `go test -race` out of Release (it remains in the PR/push CI UI job); verify/package/publish explicitly check out the release tag; added version consistency check (`v${mygo.json.version} == tag`), automatic tag creation for `workflow_dispatch` when missing, and a guard refusing to modify already-published releases; Windows packages build on Ubuntu with NSIS; updated actions to `checkout@v7`, `setup-go@v7`, `upload-artifact@v7`, `download-artifact@v8`; package jobs compute per-platform SHA-256 fragments and publish merges/validates them against the release asset list without re-downloading large assets.
- Signing and MyGo Updater behavior are unchanged from `0.1.0-rc.3`: macOS is ad-hoc signed and unnotarized, Windows packages are unsigned, Linux packages have no GPG signature, and update archives/manifests remain Ed25519-signed by `MYGO_UPDATER_PRIVATE_KEY`.

## [0.1.0-rc.3] - 2026-12-29

Prerelease validating the release pipeline and signed MyGo Updater updates.

### Highlights

- Code signing: macOS is ad-hoc signed and not notarized, Windows packages are unsigned, and Linux packages carry no GPG signature; download integrity uses `SHA256SUMS`.
- MyGo Updater is integrated with background checks, `File > Check for Updates…` (`文件 > 检查更新…`), release notes, download, install/relaunch and rollback after a failed first start; `mygo.json` embeds the update public key and GitHub source (no private key in the repository).
- Releases use `go tool mygo build ... -upload` with `MYGO_UPDATER_PRIVATE_KEY` to upload signed update archives, per-platform `update-<target>.json` manifests, `install.sh`/`install.ps1` and `SHA256SUMS`. AppImage and `install.sh` user-directory installs self-update; DEB/RPM installs remain managed by APT/DNF.

## [0.1.0] - 2026-12-29

First stable release of Paper, a native source-first Markdown editor built with Go and MyGo Native UI.

### Highlights

- Live Preview editing with source-range reveal; Markdown extensions for footnotes, GitHub alerts, front matter and `[TOC]`; interactive tables, syntax-highlighted code, Untie math, Mermaid diagrams, local images with viewer, and a safe native HTML/CSS subset.
- Single-window document tabs, workspace file tree with watcher, Outline, Quick Open, find/replace, session restore, crash-recovery copies, Settings (theme, font size, zoom, sidebar, language), and English/Simplified Chinese UI.
- Standalone HTML export, A4 PDF export with bookmarks/embedded fonts, PDF preview printing, and local diagnostics logs.
- Native packages for Linux (deb/rpm/AppImage/tar.gz), macOS universal DMG, and Windows NSIS installer, with `SHA256SUMS`.

### Packaging and updates

- Code signing: macOS builds are ad-hoc signed and not notarized; Windows and Linux packages are unsigned. Users may see Gatekeeper/SmartScreen warnings.
- Signed in-app updates use MyGo Updater with an Ed25519 key: update archives and per-platform manifests are signed by `mygo build`. AppImage, writable macOS app bundles and Windows per-user installs update in place; DEB/RPM installations remain managed by APT/DNF and are not self-updated.
- MyGo Updater plugin is integrated with background checks, `File > Check for Updates…` (`文件 > 检查更新…`), release notes from this changelog, download progress, install/relaunch and rollback after a failed first start; `mygo.json` configures `updates.publicKey` and `updates.github` (no private key in the repository).
- Release assets use grouped platform/distro names (`paper-<version>-linux-{deb,rpm,appimage,tar}-...`, `paper-<version>-macos-universal.{dmg,tar.gz}`, `paper-<version>-windows-{installer,update}-...`) plus `update-<target>.json` manifests and `SHA256SUMS`; `install.sh`/`install.ps1` are not included. Installation steps are in README and `docs/INSTALL.md`.

## Unreleased (2026-12-27)

- Release asset organization and prerelease validation: package jobs now run in parallel with `verify` while `publish` still waits for all jobs; `publish` renames downloaded assets into grouped `paper-<version>-<platform>-<distro>-...` names (Linux `appimage`/`arch`/`deb`/`install`/`rpm`/`tar`, macOS `macos-universal`, Windows `windows-installer`/`windows-portable`) before generating `SHA256SUMS`, so GitHub Release sorts same-platform/same-distro assets together and checksum names match uploaded assets; prerelease Debian/RPM `~` names normalize to `-`. README/INSTALL/RELEASE docs use the new asset names. Published prereleases `v0.1.0-rc.1` and `v0.1.0-rc.2` from GitHub Actions (rc.2: all jobs green, 17 assets + matching `SHA256SUMS`, verified with a small-asset checksum check); owner reported the `v0.1.0-rc.2` Fedora RPM and Windows installer installed and ran normally. Those prerelease artifacts are ad-hoc/unsigned. This grouped-rename step was superseded on 2026-12-29 by the MyGo `-upload` workflow; grouped asset names were restored in 0.1.0-rc.5 (see above).

## Unreleased (2026-12-26)

- Open-source readiness and packaging: rewrote `README.md` in Chinese and added `README.en.md` for users and contributors (project strengths, feature overview, screenshots, installation/package matrix, build and MyGo packaging commands, shortcuts, architecture, docs index, limitations, license); added `readme_screenshot_test.go` with new headless-generated screenshots (`docs/images/readme-editor.png`, `readme-workspace.png`, `readme-settings.png`, `readme-dark.png`) and refreshed feature screenshots; removed local paths/usernames from handoff and research docs while keeping engineering documents. `mygo.json` now configures native Linux packages (deb/rpm/pkgbuild/appimage, `webview:false`, `command:"paper"`) and macOS DMG; `.gitignore` ignores signing/package artifacts; `.github/workflows/release.yml` was rebuilt around MyGo CLI `v1.0.0-beta.16` with Linux amd64/arm64, macOS universal DMG and Windows amd64/arm64 NSIS+portable jobs, `SHA256SUMS`, and optional GitHub Secrets signing/notarization (macOS Developer ID + notarytool, Windows PFX + signtool) with ad-hoc/unsigned fallback (superseded on 2026-12-29 by the MyGo Updater release flow). Added `docs/RELEASE.md` and updated `docs/INSTALL.md`, `CONTRIBUTING.md`, `SECURITY.md`, `docs/USER_MANUAL.md`, `docs/PROJECT_STATE.md`, `docs/TESTING.md`, `docs/HANDOFF.md` and `docs/WORK_LOCK.md`. Verified locally: gofmt/tidy/build/vet, full tests and race (18 packages), README screenshot tests, MyGo Linux amd64+arm64 build at version 0.1.0 (`paper --version`), asset collection + `SHA256SUMS` check; actual GitHub Actions runs and real signing/notarization certificates remain unverified. No commit/push performed. A follow-up wording cleanup removed unrelated third-party editor brand references from README, docs/ADRs, research notes, comments, tests and asset names, renamed the related internal test/ADR/screenshot files, and regenerated the README screenshots; full tests were re-run afterward.
- Memory optimization for large documents: Mermaid and math renderer engines now idle-unload after 5 s (worker timer; cached SVG/formula views stay ready and a new render reloads lazily); the compiled Pele goja program is reference-counted across engines and released when the last engine closes, then idle memory is returned via `debug.FreeOSMemory`. On real `all-features.md` the app RSS dropped from ~214 MB at 3 s to ~157 MB at 6 s after opening (empty-document baseline ~150 MB); headless real-like probe RSS 158→118 MB. Regression tests cover program refcounts and idle loader close/reload; full build/vet/test/race pass. Scroll CPU profiling shows the remaining first-pass cost is MyGo/Pango glyph rasterization, not Paper callbacks.
- MyGo v1.0.0-beta.16 follow-up small changes: all three `editor.State`s (main, active table cell, full-screen Mermaid source) set `NoInvisibleCharacters: true` to keep the pre-upgrade Live Preview rendering and `SmoothCaret: true` (respects Reduce Motion); system open events batch through `mygo.App.OnOpenFiles` + `workbench.openFiles` in one window update (order preserved, duplicate paths focus the existing tab, unreadable paths skipped); emoji shortcode completion wraps both edits in `Buffer.Transact` so one undo restores the pre-chunk buffer; regression tests added/updated for all three states, batch open source invariants and single-step emoji undo. `DynamicOnFunc` and `TooltipAtPointer` evaluated and intentionally not adopted. Full build/vet/test/race pass.
- MyGo v1.0.0-beta.14 → v1.0.0-beta.16 upgrade: dependency/go.sum updated (`golang.org/x/net` indirect removed); the Mermaid full-screen source editor's accessibility callback migrated from the removed (and now silently inert) reflected `Element.Access` bridge to the public `ui.AccessText` API, keeping visible-window value/rune selection and clearing `Runs`/`Lines`; tests migrated to `Tester.AccessAll`/`AccessByRole` (`internal/shell/mermaid_fullscreen_test.go`, `table_test.go`); no Markdown source/projection/buffer behavior change. Full build, vet, test and `-race` suites pass on beta.16. Audit identified zero-code performance/IME/Linux-text gains and candidate follow-ups (`OnOpenFiles` batching, emoji double-edit transaction, `NoInvisibleCharacters` policy); existing beta.14 limitation tests still pass on beta.16.
- Interface language support (ADR 0052): new pure-Go `internal/i18n` catalog (English keys + Simplified Chinese), persisted `language` setting (`system`/`en`/`zh-Hans`) and Settings Language selector (Follow System / English / 简体中文); root menus, dialogs/prompts/status, shell tab strip/sidebar/outline/status bar, file tree, tables, image viewer, math/HTML/Mermaid labels, diagnostics, export/PDF/print dialogs and Quick Open localize live without touching Markdown source/selection/undo; MyGo native locale follows via `SetLocale`; fixed mount-generation cleanup on same-App remount and overlay focus restoration after language changes; catalog coverage/format-verb tests plus Chinese shell/window/workbench/Quick Open regression tests. English/Chinese only; CLI/logs/exported document content and some lower-level error details remain English; real-window manual checks pending.
- i18n review fixes (#24, #25; `3036150`): live language-change remounts flush pending active table-cell text and clear view-scoped state (without closing reusable loaders) before rebuilding labels/blocks; stale localized status/table hints and prompt errors clear while prompt labels, workspace errors and the image-viewer default alt re-localize live; only pathless untitled tabs localize their status-bar name (real `Untitled Report.md` stays verbatim); Chinese alert labels use `%s（提醒）` (no `提示提示`), Caution is `小心`, Quick Open wording unified and the `Alert` fallback key is pinned; regression tests added and independently verified (verifier APPROVE); real-window manual checks remain pending.
- Table grid insert + undo viewport fix (`85179b1`): right-click `Insert column left`/`Insert row above`/`Insert row below` or toolbar structure edits from the inactive grid now park the main caret on the byte boundary before the edited table and restore the current scroll after the action; undoing with Cmd/Ctrl+Z no longer jumps the viewport to the top of a long document or reveals the table as source. Active-cell undo keeps the cell path. Regression `TestTableInsertFromGridUndoKeepsViewportAtTable` added; real-window manual checks remain pending.
- Resizable sidebar width (ADR 0042 2026-12-26 amendment; `de9e300`): a localized 6 DIP `RoleSplitter` divider on the sidebar's right edge now drags live between 140 and 480 DIP (default 220), with hover accent/cursor, double-click reset to 220, keyboard Left/Right ±10 and Home/End, pointer-cancel restore and one preference report on release (no per-move settings writes). Stored `sidebarWidth` persists in `settings.json` (140–480 default 220, legacy/partial updates preserved, sibling/new/restarted tabs inherit it); narrow windows clamp the effective width to keep a 160 DIP editor and keep the grip reachable without rewriting stored width. Regression tests cover drag/clamp/double-click/keyboard/cancel/hide-show/narrow-window/persistence/broadcast and source invariants; independent verifier first requested changes for drag-to-left-edge resetting to 220 and narrow-window collapse, both fixed and re-verified APPROVE; real-window pointer/hover/resize checks remain manual.
- Documentation drift sweep: corrected stale pre-ADR-0042 multi-window / MyGo Documents / Untitled-recovery statements and stale shortcuts/menu/recovery/limit descriptions across `README.md`, `docs/INSTALL.md`, `docs/USER_MANUAL.md`, `all-features.md`, `docs/TESTING.md` and `docs/ARCHITECTURE.md`; fixed stale comments in `menu.go` and `internal/shell`; updated ADR 0003/0035 status notes. Follow-up fix corrected manual-matrix rows, recovery-import wording, status messages, image/limit descriptions, release/benchmark docs, and CHANGELOG dates.
- CI/engineering governance: added bounded benchmark smoke and fuzz smoke jobs (`-benchtime=1x`, 10 s fuzz targets) to `.github/workflows/ci.yml`, `go mod tidy -diff` to the UI job, build/race checks to `.github/workflows/release.yml`, a `FuzzProjection` seed corpus, `make tidy-check`/`bench-smoke`/`fuzz-smoke` targets, and `SECURITY.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, a pull request template and the wired GitHub issue template.

## 2026-12-25

- Mermaid full-screen viewer is now a left/right split with editable fenced source and live preview (#23): shared source buffer/undo/IME, guarded hidden-tail and empty-window edits, guarded source context menu, stale-result rejection, stable error/unavailable cards, focus restoration and scoped accessibility value.
- Docs/CI follow-up: corrected stale tab/menu/lifecycle descriptions (including explicitly documenting that Untitled drafts have no crash recovery); added `go mod tidy -diff` and cross-OS `go build ./...` to CI, tidy/vet checks to release, and recorded the maturity gap assessment in `docs/PROJECT_STATE.md`.

## 2026-12-24

- Single-window document tabs with redesigned sidebar, workspace isolation, icon Sidebar switch and Workspace menu (ADR 0042).
- UX polish batch (ADR 0043): local Markdown links open/focus tabs with `#heading` jumps (other existing files/directories go to the system opener); blue link labels across prose and inactive table cells; Ctrl/Cmd hover whole-label underline and hand pointer; tables default fully expanded with per-session collapse; right-floated standalone raw HTML images beside the following paragraph; centered document tab close/new icons.
- Image rendering batch (#18–#22): raw HTML `<img>` sizing/alignment/style and images inside HTML blocks; images in inactive table cells; inline Markdown and single-line raw HTML images; review fixes for flex shares/gap, width propagation, PDF limits and table-cell clipping.
- ADR 0042 review fixes (#15–#17): reusable tab views retaining loaders, close-all/cancel recovery behavior, and one-time non-destructive legacy recovery import.
- Tests/verification: broad headless regression coverage; real-window manual matrix remains pending.

## 2026-12-23

- Tabbed sidebar, equal-width Outline/Files tabs, single Sidebar switch, status-bar layout and top-level Workspace menu (ADR 0041).
- PDF export (ADR 0039): A4 fpdf export with embedded font fallback stack and BMP PUA remapping, expanded tables with repeated headers, Mermaid 8× raster diagrams, vector math, background rendering; extended with native HTML/CSS block/inline layout, emoji/rare glyph support and outline/internal `#anchor` navigation (ADR 0040).
- Outline and navigation added for editor and PDF; status bar layout updated.

## 2026-12-22

- Production-readiness batch: workspace file tree with guarded create/rename/delete and persisted view preferences/zoom (ADR 0036); native image picker, PNG clipboard paste and file drop into `assets/` (ADR 0037); standalone HTML export with atomic writer (ADR 0038); desktop document lifecycle, close/quit save prompts and external-change watching (ADR 0035, later superseded for windowing by ADR 0042); table keyboard grid selection.

## 2026-12-19 to 2026-12-21

- Mermaid interactions (ADR 0024): zoom, pan, full-screen and responsive fit for the Pele/goja SVG preview.
- Tables: interactive cell editing and embedded active-cell editor (ADR 0019, 0020), drag handles/column resize/horizontal scroll (ADR 0025), multi-line cells and TSV range selection (ADR 0030).
- Code syntax highlighting through MyGo tokenizers (ADR 0021); kernel completion batch including parse reuse, safe block splitting, emoji shortcodes, anchors, outline repeat and rendering polish (ADR 0022); deferred cleanup batch (ADR 0023).
- Math rendering with Untie and embedded STIX Two Math (ADR 0028); inline sup/sub and image revalidation; shortcut conventions/Source Code Mode (ADR 0029); headless UI CI and race checks.

## 2026-12-13 to 2026-12-16

- M0 live-preview spike over MyGo (ADR 0001–0004); M1 inline faces, rendered/source copy semantics, link forms/affordance, list continuation and recovery sidecar (ADR 0005–0010); M2 structural Markdown (quotes, tasks, setext, tables, images, HTML/comments/hard breaks/entities) and outline/find-replace (ADR 0011–0015); M3 parser tests, fuzz/property tests and performance (ADR 0016); M4 audit (ADR 0017); Mermaid native SVG preview via Pele/goja (ADR 0018), interactive table editing (ADR 0019) and active-cell embedded editor (ADR 0020).

## 2026-12-11 to 2026-12-12

- Initial repository, Go module, MyGo platform/parser research, session/workflow docs and ADR 0001–0003 groundwork.
