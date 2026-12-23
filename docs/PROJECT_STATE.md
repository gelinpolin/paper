# Project State — Canonical Snapshot

> Durable state between sessions. Keep concise and factual; repository history and ADRs are authoritative.

## Identity

- Project: Native source-first Markdown editor (binary `paper`; module `github.com/gelinpolin/paper`).
- Product model: Typora-style Live Preview; Markdown source is the only authoritative document.
- UI platform: MyGo Native UI, pinned `github.com/egoist/mygo v1.0.0-beta.14`.
- Parser: MyGo `ui/markdown/parser`, wrapped through the local parser boundary (ADR 0003).
- License: MIT (Copyright (c) 2026 mew); third-party notices incl. embedded STIX Two Math (SIL OFL 1.1), Droid Sans family/scripts (Apache-2.0), Liberation Mono / Noto Sans Symbols / Noto Sans Symbols 2 / Noto Emoji / NanumGothic (SIL OFL 1.1), DejaVu Sans (Bitstream Vera/Arev), fpdf v0.9.0 (MIT).

## Last Verified

- **2026-12-23 (latest, status bar Outline/filename swap + styled switch chips)**, on `main`:
  - `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `go vet ./...`, `go mod tidy -diff` (no diff) and `git diff --check` exit 0.
  - `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` — all 16 packages ok (root 0.621s, export 1.717s, shell 2.981s).
  - `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` — all 16 packages ok (root 7.050s, export 14.756s, shell 16.744s).
  - `TestStatusBarOutlineFirstFilenameLastAndButtonStyled` pins Outline at far left, filename far right after Files, chip background distinct from the status row, and checked-state colour change; headless 900×700 screenshots inspected for hidden and shown outline states.

- **2026-12-23 (PDF outline/internal navigation + editor raw HTML anchor links, ADR 0040)**, on `main`:
  - `gofmt -l .` — no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `go vet ./...` — exit 0; `go mod tidy -diff` — no diff; `git diff --check` — clean.
  - `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` — all 16 packages ok (root 0.727s, export 1.851s, shell 3.038s).
  - `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` — all 16 packages ok (root 7.405s, export 15.401s, shell 17.641s).
  - New tests: `TestPDFBookmarksOutlineAndInternalLinks`, `TestPDFNavigationWithoutHeadingsOrAnchor`, `TestAnchorIndexSharedRules`, `TestRawHTMLAnchorLinkRangeAt`, `TestRawHTMLAnchorLinkAttributesAndEdges`, `TestRawHTMLAnchorLinkJumpsToHeading`, `TestRawHTMLAnchorLinkOpensExternalURL`.
  - Final `all-features.md` export: 23 A4 pages / 509841 bytes, 34 Markdown heading bookmarks (`/Outlines`, `/PageMode /UseOutlines`) and 23 link annotations; `pdftotext` confirmed the raw HTML anchor fixture; headless tests verify link destinations match bookmark page/Y. Real PDF viewer outline inspection remains manual.

- **2026-12-23 (HTML/CSS layout + emoji/rare-glyph PDF amendment)**, on `main`:
  - `gofmt -l .` — no output.
  - `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` — exit 0.
  - `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` — exit 0.
  - `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` — all 16 packages ok (root 0.741s, export 1.785s, shell 3.128s).
  - `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` — all 16 packages ok (root 7.538s, export 14.378s, shell 17.511s).
  - `go mod tidy -diff` — no diff; `git diff --check` — clean.
  - New tests: `internal/export/pdf_html_test.go` (block HTML/CSS layout, inline styled/semantic HTML with nested Markdown, inline/HTML images and placeholders, long-box pagination, table atom row heights, emoji/rare-glyph PUA remap) and `internal/htmlcss/html_pre_test.go` (pre/listing/textarea leading newline).
  - Visual/metadata checks: HTML/CSS probe `pdftoppm` (backgrounds, borders/radius, flex, pre, hr, auto-margin centring, links/mark/kbd); emoji/rare probe 0 missing across 1361 NotoColorEmoji cmap code points, `pdftotext` no `?`, monochrome emoji/symbols/scripts rendered; updated `all-features.md` (new section-12 emoji/rare fixture) exports to 23 A4 pages / 500242 bytes with `pdfinfo`/`pdftotext`/`pdftoppm` page checks. Real-window manual matrix still pending.

- **2026-12-23**, on `main` after PDF export (ADR 0039) and the limit-removal follow-up:
  - `gofmt -l .` — no output.
  - `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` — exit 0.
  - `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` — exit 0.
  - `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` — all 16 packages ok (root 0.598s, export 0.600s, shell 2.585s).
  - `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` — all 16 packages ok (root 6.618s, export 4.518s, shell 15.757s).
  - `go mod tidy -diff` — no diff (fpdf v0.9.0 and x/image v0.47.0 direct; go.sum updated).
  - `git diff --check` — clean.
  - Real Mermaid PDF sample: 4 A4 pages (181902 bytes), `pdfimages -list` embedded 2048×2360 PNG (307 DPI), `pdftotext -layout` 45/45 rows, 45/45 `<br>` second lines, 4 repeated headers, 0 leaked Mermaid source; `pdftoppm` showed the whole centered diagram uncropped. Feature probe visually confirmed real Latin bold + sheared italic, highlighted Liberation Mono code, vector inline/display math and `data:` image embedding; a 3-goroutine concurrent export passed under `-race`. Fixed an Underline recursive-collectInline stack overflow found while exporting `all-features.md`; `TestPDFUnderlineDoesNotRecurse` and `TestPDFAllFeaturesCorpus` cover it, and a full real export of `all-features.md` yielded 30 A4 pages (2281349 bytes, 13 Mermaid images) in 1.82s at that point (before the HTML/CSS + emoji amendment; that follow-up produced 23 A4 pages / 500242 bytes, and the latest navigation build produces 23 A4 pages / 509841 bytes).
- Previous 2026-12-22 verification (all 16 packages, race, vet/build, tidy/diff-check) remains recorded in `docs/TESTING.md`. These are headless/CLI runs only; real-window native paths remain a manual matrix.

## Current Status

- Production-hardening batch is merged on local `main` (base `bc01b46`) and pushed to `origin/main` on 2026-12-22. All workstream branches were integrated by the root session; no pending merges remain.
- Completed and merged in local `main` history (all verified by the commands above where applicable):
  - **Desktop document lifecycle** via MyGo Documents (ADR 0035, merged `3592f79`/`3c0b0e8`; prompt-before-save correction below): CLI flags, one window per document, File roles/menus, Open Recent, explicit save only (`AutosaveOff`), close/quit Save/Discard/Cancel prompts, Save As, conflict/deleted/read-only handling, recovery, Revert/Close/Quit.
  - **Workspace file tree, persistent preferences, View menu and zoom** (ADR 0036, merged from `feat/filetree-settings` `595f463`): file tree/outline single sidebar slot, folder picker, New File/Folder/Rename/Delete/Refresh with native confirmation, persisted `settings.json` (workspace/sidebar/zoom), View menu and zoom/full-screen.
  - **Image insertion, clipboard PNG paste and file drop** (ADR 0037, merged `683a757`/`06caa70`; asset helpers `5bf4500`): native image picker, clipboard PNG preference, Markdown image insertion into `assets/` or in-place, multi-image one-undo, drop routing for documents/images.
  - **Table keyboard grid range selection** (ADR 0030 2026-12-22 amendment, merged `0b248f3`/`baa378f`): arrows/Shift extend/Tab/Home/End/Ctrl-Cmd+A, Enter/Escape, focus scroll, stale-selection fallthrough.
  - **Standalone HTML export and native menu** (`internal/export`, merged `422d964`/`8c913b8`; menu/atomic writer merged `8d09125`/`c4866e5`, ADR 0038): pure-Go standalone HTML + embedded CSS with safe escaping/URL policy; native `File > Export to HTML…` save dialog with `Exported to <basename>` / `Export failed: …`; Mermaid EOF-without-newline upstream limit verified and pinned (ADR 0018 amendment).
  - **HTML/CSS native rendering + amendment** (ADR 0032 and 2026-12-22 amendment, merges `1d586c3`/`b0b6748` plus base `2988a0b`): pure-Go `internal/htmlcss`, native block/inline rendering, selectors, `!important`, `font-family`, inline border; bounded subset.
  - **Interaction motion Phase 1** (ADR 0033, `2d4afa0`) and **Mermaid viewer usability** (ADR 0034, local `main` history including `bc01b46` upstream point; full-stage viewer, pointer zoom/pan, Typora in-place source reveal, sharp vector re-rasterization).
  - Prior baselines: Live Preview, Markdown kernel (quotes/tasks/setext/breaks/entities/inline HTML), tables multi-line/auto-height/TSV/source-preserving moves, code syntax highlighting, math (Untie), Mermaid preview (Pele/goja), outline/find, Source Code Mode, Typora shortcuts, motion/caches, README/packaging/release workflow.
- **Review hardening** (commit `54e445a`): workspace delete rejects `..`/root traversal; `UniquePath` cannot spin on permission errors; case-only renames handled; HTML raw-text parser is ASCII-fold byte-safe (Unicode U+023A panic fixed); settings Windows permission test; asset imports reject non-regular files, cap reads, refuse escaping assets symlinks and escape Markdown alt text; inline CSS relative font sizes resolve against heading size (`projection.HeadingFontSize`).
- **Lifecycle hardening** (commit `af8b052`): CLI rejects non-regular/unreadable files; snapshot read rejects invalid UTF-8/NUL; custom synchronous File > Save menu flushes active table cells and pushes the latest snapshot (replacing RoleSave); `OnClose`/`OnBeforeQuit` flush pending cell edits before MyGo prompts/saves; startup migrates legacy `recovery/` sidecars into MyGo recovery layout with `recovery.legacy` backup.
- **Prompt-before-save fix (2026-12-22 late):** owner reported edits saved silently on exit. `documentOptions` now uses `AutosaveOff` + `AskOnQuit: true`: no background/blur autosave; close/quit prompts Save/Discard/Cancel for every edited document; explicit Ctrl/Cmd+S or prompt Save is the only disk write; MyGo recovery copies remain. Regression test `TestDocumentOptionsPromptBeforeSaving`; manual matrix wording updated.
- Manual user guide (`docs/USER_MANUAL.md`) and feature checklist (`all-features.md`) updated (merge `e1be20c`); README/INSTALL/TESTING/project docs updated (merge `818d535`).
- **PDF export + limit-removal follow-up (2026-12-23, ADR 0039; initial version superseded below by the HTML/CSS + emoji amendment):** `internal/export` PDF renderer using `github.com/go-pdf/fpdf v0.9.0`; embedded Droid Sans regular/bold + Droid Sans Fallback (Apache-2.0) and Liberation Mono (SIL OFL 1.1); font coverage via `golang.org/x/image/font/sfnt`; real Latin bold, CJK stroke-simulated bold and 12° shear italics; `File > Export to PDF…` beside HTML export with `.pdf` dialog default, atomic writer and background render/write posted back through `Window.Update` (dialog/snapshot stay on UI thread). A4 pagination/footer/metadata; tables fully expanded with wrapped cells, automatic page breaks, repeated headers and split tall rows (no editor collapse/clipping); vector math via `internal/math` (Untie display list → fpdf paths for display and inline formulas); monospace code panels with MyGo tokenizer syntax highlighting via `PDFOptions.Code`; Mermaid via Pele → MyGo `ui.ParseSVG` → 8× PNG (≤3600 px/side, ~307 DPI at 2.5× display cap) fitted whole and centered; local PNG/JPEG/GIF plus base64 `data:image/...` images embedded with fit-to-page scaling; raw HTML falls back to code panels; sanitizer maps unsupported glyphs to `?`. Tests in `internal/export/pdf_test.go`, `pdf_export_test.go`, `internal/export/file_test.go`; docs/ADR/notices updated.
- **Outline and navigation (2026-12-23, ADR 0040):** shared `markdown.AnchorIndex` (used by `Doc.AnchorLine` and PDF); PDF outline/bookmarks for every Markdown heading with normalized levels and deferred internal `#fragment` link annotations resolved to the same page/Y (Markdown, inline/block HTML anchors, table cells; missing anchors omitted); editor raw HTML `<a href>` pairing as hidden-pair link ranges without synthetic Markdown Link nodes (`LinkAt`/`LinkRangeAt`) enabling hover/Ctrl+click/F12 jumps and external opens.
- **Status bar discoverability (2026-12-23):** `Outline` switch moved to the far left (old filename slot), filename moved to the far right after `Files`; both `Outline`/`Files` switches use a button-chip style (surface fill, 1 DIP border, radius, semibold, hover/pressed/accent-checked states) distinct from muted status text; `statusBar()` layout and test updated; no source/state changes.
- **PDF HTML/CSS + emoji/rare-glyph amendment (2026-12-23, ADR 0039 amended):** `pdf_html.go`/`pdf_html_inline.go` reuse `internal/htmlcss` to lay out block HTML/CSS (box model, backgrounds/alpha, solid/dashed borders/radius, flex row/column with justify/align/gap, pre whitespace + HTML leading-newline rule, br/hr/img, display:none, style-only skip/fallback, page-sliced boxes) and styled/semantic inline HTML with nested Markdown translated to HTML, plus inline Markdown/HTML images and atom-aware line/table row heights; font fallback stack expanded to DejaVu Sans, Noto Sans Symbols/Symbols 2, monochrome Noto Emoji, Thai/Devanagari/Hebrew/Armenian/Georgian/Tamil/Ethiopic/Korean script fonts, with generated BMP PUA cmap remaps (`pdf_font_remaps.go`) so non-BMP emoji/math/symbols do not panic fpdf; `pdf_content.go` keeps atom/math-only paragraphs visible; `htmlcss.ParseFragment` implements the single leading-newline rule for pre/listing/textarea; emoji/rare fixture added to `all-features.md`; tests, ADR, README, manual, testing matrix, notices and handoff synced.

## Architecture / Package Map

```text
main.go                  CLI flags, MyGo App setup, Documents controller wiring
menu.go                  application menu template (File/Edit/View/Window roles) and per-window dispatch
preferences.go           process-wide settings store/broadcast
workspace_host.go        native folder/delete dialogs + Documents.Open adapter
media.go                 native image picker + file-drop classification/dispatch
internal/markdown/       MyGo parser wrapper -> local syntax nodes/byte ranges
internal/projection/     pure Build(doc, selection, mode) -> replacements/blocks/styles
internal/editing/        source-buffer commands, table cells, copy filter, emoji, split
internal/document/       source buffer snapshot/path/save/reload helpers
internal/htmlcss/        HTML/CSS subset parsing, selectors, cascade, computed styles
internal/math/           Untie v0.5.1 TeX rendering behind Engine + embedded STIX font
internal/mermaid/        Pele 1.13 in goja behind Engine (native SVG output)
internal/assets/         image validation/import, `assets/` placement, Markdown image refs
internal/export/         standalone HTML export (embedded CSS, safe escaping/URLs) and A4 PDF export (fpdf, embedded font fallback stack with BMP PUA remaps, internal/htmlcss block/inline HTML/CSS layout, shared markdown.AnchorIndex headings→bookmarks and internal link destinations, vector math via internal/math, highlighted code, full tables with atom-aware row heights, block/inline/local/data images, Mermaid)
internal/settings/       atomic JSON preferences (fontSize, workspace, sidebar, zoom)
internal/workspace/      workspace listing/tree/filter and guarded file operations
internal/shell/          only package importing MyGo ui/style/editor; headless-testable App
internal/recovery/       legacy sidecar store + tests, used only by one-time startup migration
internal/boundary/       boundary test enforcing parser/UI separation
docs/                    manual, ADRs, testing/matrix, roadmap/state/handoff
```

- Source ranges: UTF-8 byte offsets (plus line index for line-oriented presentation); snapshot comparisons also check per-line endings. CJK/emoji/combining/CRLF edge tests exist across layers.
- UI boundary: only `internal/shell` imports MyGo `ui/style/editor` (enforced by `internal/boundary`). `internal/markdown`, `projection`, `editing`, `document`, `htmlcss`, `assets`, `export`, `settings`, `workspace` remain pure Go; `internal/math` imports Untie; `internal/mermaid` imports goja.
- MyGo Documents owns per-document windows, file watching/conflict detection, recovery copies, native dialogs and menus. `shell.App` integrates via `FileHost`/`WorkspaceHost`/`MediaHost` interfaces so it has no MyGo root dependency.

## Confirmed Decisions (durable summary)

1. Markdown source is the single source of truth; AST/projection/decorations/layout/widgets are derived and disposable (ADR 0001). Never silently rewrite source; all edits are buffer transactions; one undo step per normal operation.
2. Native MyGo UI only; no WebView/HTML/JavaScript editor model. Coordinate canonical is UTF-8 byte offsets.
3. Parser boundary wraps MyGo's source-preserving parser; `internal/markdown` exposes no MyGo types (ADR 0003).
4. Inline syntax reveals span-by-span with caret/tag/range reveal; line/block reveal choices documented in ADRs 0004/0011/0014/0027/0032/0034.
5. Desktop lifecycle uses MyGo Documents (ADR 0035): snapshot is immutable content, `Equal` compares byte content + per-line endings, `AutosaveOff` + `AskOnQuit: true` (no background autosave; close/quit prompt Save/Discard/Cancel for every edited document; recovery copies still cover crashes), one window per document, native File/Edit roles. In bound mode the File menu's Save is a custom synchronous item that flushes the active table cell and pushes the snapshot before `Document.Save`; close/quit listeners flush pending edits before MyGo's prompts. Leftover `recovery/` sidecars are migrated once at startup.
6. Workspace/preferences (ADR 0036): file tree and outline share one sidebar surface (mutually exclusive); workspace tree is a recursive snapshot (depth 32) with guarded file ops; delete always confirms, no trash/watcher; settings JSON atomic 0600 with font size preserved; zoom uses native `ui.Context.SetZoom` 0.5–3; View menu roles are installed after `NewDocuments`.
7. Images (ADR 0037): every insertion produces ordinary Markdown image syntax in one source transaction; untitled docs must be saved first; images inside doc folder referenced in place, otherwise copied to `<docDir>/assets/` with unique names; PNG clipboard wins over text; active cell/table selection routing unchanged; no orphan cleanup.
8. Tables (ADR 0030/0031 + amendments): rendered grid editing, multi-line/wrap, row/col moves preserve source spelling where recoverable, TSV range clipboard, keyboard grid selection, stale-selection policy, Source Code Mode invalidation, Expand/Collapse session state; `finalizeRawTableRow` repair exceptions documented.
9. HTML/CSS (ADR 0032 + amendment): supported raw HTML/CSS renders natively from pure `internal/htmlcss` descriptors; unsupported/unsafe values ignored, scripts never execute, source reveal intact.
10. Math (ADR 0028) uses Untie + embedded STIX Two Math; Mermaid (ADR 0018/0024/0034) uses Pele/goja and Typora in-place reveal with full-stage zoom/pan; both keep source bytes authoritative. Standalone HTML export is pure Go with a native `File > Export to HTML…` menu and atomic writer (ADR 0018 amendment for EOF fence, ADR 0038 for export UI). PDF export (ADR 0039) is pure Go (`internal/export` + fpdf + embedded Droid Sans/Liberation Mono fonts), uses the same source snapshot/menu/dialog/atomic write conventions via `File > Export to PDF…`, renders/writes in a background goroutine while status returns via `Window.Update`, fully expands tables across repeated-header pages, typesets math as vectors through `internal/math`, highlights monospace code, embeds local and base64 `data:` images (block and inline), lays out block/inline HTML and CSS by reusing `internal/htmlcss`, and rasterizes whole Mermaid diagrams via Pele + MyGo SVG at 8×; the embedded font fallback stack (Droid Sans family/scripts, DejaVu, Noto Sans Symbols/Symbols 2, monochrome Noto Emoji, NanumGothic, Liberation Mono) uses generated BMP PUA remaps for non-BMP glyphs (no GSUB/bidi shaping; uncovered code points remain `?`).
11. Interaction motion (ADR 0033) uses native MyGo transitions/animations in Phase 1; motion tokens in `internal/shell/motion.go`.

## Current Constraints / Known Limits / Blockers

- **Manual real-window matrix pending for this batch**: native File/Edit/View menus and accelerators, document roles (New/Open/Open Recent/Save/Save As/Revert/Close/Quit, macOS Duplicate/Rename/Move To), close/quit save prompts (no background autosave), conflict/deleted/read-only/recovery on Linux/macOS/Windows, native dialogs, OS open-with/drag-drop, OS clipboard PNG paste, zoom/fullscreen persistence, file-tree ops/delete confirmation, HTML/CSS rendering, table keyboard selection, and HTML/PDF export save-dialog/output have **not** been manually run on any platform in this batch. Rows are marked NOT YET MANUALLY RUN in `docs/TESTING.md`.
- **Release artifacts**: unsigned/unnotarized plain executable tar.gz archives only; no macOS `.app`/`.dmg`, Windows installer/resources/icon, Linux packages/desktop entry/install.sh, or signing/notarization. No real release build run in this docs session; release workflow is configured for `v*` tags.
- **System integration**: `mygo.json` declares `md`/`markdown` `fileAssociations` (verified against MyGo beta.14 config and `NewDocuments` `App.OnOpenFile` wiring); registration only takes effect through MyGo CLI packaging, not a plain `go build`. MyGo CLI is not pinned as a `go tool`; offline environment did not run `go run .../cmd/mygo`.
- **Upstream MyGo limits**: Mermaid fence closing at EOF without newline stays source (cannot hide unterminated final line); soft-wrapped quote border/wrapIndent limitation; 25 token kinds mean underline cannot compose with other faces in editor; some inline object geometry limitations (nested inline borders/width/height/flex). Incremental stateful parser diffing remains deferred (full parse on each edit; unchanged-source parse/doc reuse cached).
- **Feature limits**: no tabs/splits/document switcher/focus/typewriter/native printing/theme-switching/full settings panel/custom shortcuts; PDF export is A4-only with dialog on the UI thread and background rendering/writing, lays out the documented `internal/htmlcss` subset for block/inline HTML (no full CSS grid/absolute positioning/flex-wrap, HTML tables block-flow, non-interactive `<details>`, oversized inline styled atoms not split across pages) with inline Markdown/HTML images, embeds local PNG/JPEG/GIF and base64 `data:` images (remote/missing show alt), embeds a font fallback stack with BMP PUA remapping for non-BMP glyphs (`?` only outside all embedded fonts, e.g. most CJK Ext B; extracted remapped chars are PUA), performs no GSUB/GPOS shaping or bidi reordering (complex scripts unshaped/unreordered, Emoji ZWJ/flag/skin-tone as components, monochrome vector emoji), uses real Latin bold + simulated other bold + 12° shear italics + monospace tokenizer-based highlighting (unknown languages plain), vector-typesets math, rasterizes Mermaid at 8× (≤3600 px/side) and falls back to code on failure; PDF bookmarks cover Markdown headings only (raw HTML headings are not bookmarked), no printed TOC page, missing `#fragment` anchors create no annotation and internal jumps are same-document only; editor raw HTML anchors are links only for paired hidden `<a href>` tags (no synthetic Link nodes; styled-atom pointer mapping follows source offsets); file tree has no watcher/trash/filesystem undo; images are local PNG/JPEG/GIF only (no remote download; clipboard paste PNG only; no asset cleanup on undo); HTML/CSS only documented native subset (no external CSS/media queries/state pseudo-classes/pseudo-elements/full flex/grid/script execution); Markdown parser not CommonMark-certified; math/table-cell math limits as documented; table limits (no merged cells, non-canonical `<br/>` stays source, inline math/images in cells stay source, TSV tab ambiguity, empty-value clipboard limitation, no keyboard cross-table/column-resize/reorder shortcuts); `internal/recovery` is retained for its tests and the one-time startup migration only (the keeper is no longer started).
- **Physical platform verification**: physical CJK IME, screen-reader speech/AT-SPI on macOS/Windows, real OS Ctrl/Cmd+click and crash-kill recovery checks are per-platform manual items; existing 2026-12-20 Linux evidence predates this batch's lifecycle paths.

## Next Action

1. Run the `docs/TESTING.md` production-readiness manual matrix on real Linux windows first, then macOS and Windows (native menus/dialogs/roles, close/quit save prompts with no background autosave, recovery/conflict, OS open-with/drop, clipboard PNG, zoom/fullscreen persistence, file tree ops/delete confirm, HTML/PDF export save dialog/output, PDF table/Mermaid pagination, PDF bookmark outline/internal jump destinations (including real viewer outline panel), vector math, highlighted code, HTML/CSS block-inline rendering, raw HTML anchor jump, emoji/rare glyphs (documented unshaped/bidi limits), data URLs and non-blocking status updates); record dates/evidence and update limits/rows.
2. When a release is wanted, tag `v*` so the release workflow builds/checksums archives; optionally set up MyGo CLI packaging (with `fileAssociations`) and platform signing/notarization/installers as a separate task.
3. Optional follow-ups: MyGo upstream wrap-indent/EOF/token-kind gaps, incremental parsing, asset cleanup on undo, tab/theme/focus features, and cleanup of merged local branches/worktrees.

## Last Session Handoff

See `docs/HANDOFF.md`.
