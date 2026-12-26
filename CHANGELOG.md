# Changelog

Paper's notable changes, compiled from repository commits and dated history. No release tags have been published in this repository yet, so entries are grouped by date rather than invented version numbers. Dates are commit dates in local history (Asia/Shanghai session timezone).

## Unreleased (2026-12-26)

- MyGo v1.0.0-beta.16 follow-up small changes: all three `editor.State`s (main, active table cell, full-screen Mermaid source) set `NoInvisibleCharacters: true` to keep the pre-upgrade Typora-style rendering and `SmoothCaret: true` (respects Reduce Motion); system open events batch through `mygo.App.OnOpenFiles` + `workbench.openFiles` in one window update (order preserved, duplicate paths focus the existing tab, unreadable paths skipped); emoji shortcode completion wraps both edits in `Buffer.Transact` so one undo restores the pre-chunk buffer; regression tests added/updated for all three states, batch open source invariants and single-step emoji undo. `DynamicOnFunc` and `TooltipAtPointer` evaluated and intentionally not adopted. Full build/vet/test/race pass.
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
- Math rendering with Untie and embedded STIX Two Math (ADR 0028); inline sup/sub and image revalidation; Typora shortkeys/Source Code Mode (ADR 0029); headless UI CI and race checks.

## 2026-12-13 to 2026-12-16

- M0 live-preview spike over MyGo (ADR 0001–0004); M1 inline faces, rendered/source copy semantics, link forms/affordance, list continuation and recovery sidecar (ADR 0005–0010); M2 structural Markdown (quotes, tasks, setext, tables, images, HTML/comments/hard breaks/entities) and outline/find-replace (ADR 0011–0015); M3 parser tests, fuzz/property tests and performance (ADR 0016); M4 audit (ADR 0017); Mermaid native SVG preview via Pele/goja (ADR 0018), interactive table editing (ADR 0019) and active-cell embedded editor (ADR 0020).

## 2026-12-11 to 2026-12-12

- Initial repository, Go module, MyGo platform/parser research, session/workflow docs and ADR 0001–0003 groundwork.
