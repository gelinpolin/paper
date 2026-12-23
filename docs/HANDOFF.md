# Latest Session Handoff

## Session

- Date/time: 2026-12-23 (Asia/Shanghai; latest follow-up adds tabbed Outline/Files sidebar, single Sidebar status switch and Workspace menu after PDF outline/anchor navigation)
- Agent role: root implementation session (owner requested production-readiness gaps, PDF export/tables/Mermaid, PDF HTML/CSS + emoji/rare glyphs, outline and navigation in editor and PDF, then sidebar tabs/menu consolidation; test and push)
- Workspace / repository path: /home/nikki/Documents/go/paper
- Branch: main (all batches committed/pushed on main 2026-12-23)
- Related ADRs: 0015/0018/0030/0032/0033/0036 amendments, 0034, 0035, 0036, 0037, 0038, 0039
  (with 2026-12-23 HTML/CSS + emoji/rare-glyph amendment), 0040 (outline and navigation), 0041
  (tabbed sidebar, unified Sidebar switch and Workspace menu)

## Task

Owner's latest request: move the Files sidebar operations (Open Folder, New File/New Folder,
Rename, Delete, Refresh) into the menu bar, merge the status bar's Files and Outline buttons into
one Sidebar button, and distinguish Outline/Files (and future panels) with tabs inside the single
sidebar. Prior requests asked to implement every production-readiness gap from the audit (file
lifecycle/management, workspace/file tree, settings/zoom/fullscreen, images/assets, HTML/CSS
extensions, table keyboard selection, HTML export/PDF, PDF outline/navigation and editor anchor
links, packaging/release docs, hardening); verify with tests and push directly.

## Outcome (all merged on main)

- **Desktop document lifecycle (ADR 0035):** MyGo `NewDocuments` with immutable `editor.Snapshot`
  content; CLI `paper [-h|--help] [-v|--version] [--] [file.md ...]`; one window per document;
  native File/Edit roles (New/Open/Open Recent/Save/Save As/Revert/Close/Quit, macOS
  Duplicate/Rename/Move To/Revert); explicit save only (`AutosaveOff`) + `AskOnQuit: true`
  Save/Discard/Cancel prompts on close/quit for every edited document; MyGo recovery copies,
  conflict/deleted/read-only handling; relative paths follow Save As/Rename/Move; exact
  line-ending/UTF-8 snapshot preservation.
- **Workspace file tree + preferences + View menu/zoom (ADR 0036):** Files/Outline mutually
  exclusive sidebar; Open Folder, New File/New Folder/Rename prompt, confirmed Delete, Refresh;
  current-file highlight/ancestor expand; guarded path containment; `settings.json` (workspace,
  sidebar visibility, zoom) persisted/shared across windows; native `ui.Context.SetZoom` 0.5-3
  with shortcuts; View menu + fullscreen role.
- **Images/assets (ADR 0037):** native image picker; clipboard PNG paste (PNG preferred over
  text, table/cell routing preserved); OS file drop (images inserted, .md documents opened);
  in-folder relative references or copies to `<docDir>/assets/` with unique names via
  `internal/assets`; one undo step per insertion; untitled documents report save-first status.
- **Table keyboard grid selection (ADR 0030 amendment):** arrows move/collapse, Shift+arrows
  extend, Tab/Home/End, table-scoped Cmd/Ctrl+A, Enter edits, Escape clears, scroll-into-view,
  stale-selection fallthrough; starts from Shift+click/drag or Escape in an active cell.
- **HTML/CSS extensions (ADR 0032 amendment):** attribute/structural/:not()/sibling selectors,
  `!important` cascade ordering, `font-family` native mapping, inline root border/radius, inline
  relative font sizes resolved against heading context; pure parser/tests.
- **Standalone HTML export (ADR 0038 + ADR 0018 amendment):** pure-Go `internal/export` with safe
  escaping/URL policy and embedded CSS; `File > Export to HTML...` (label uses the ellipsis
  character) native Save dialog, default `<doc>.html` / `Untitled.html`, atomic write,
  `Exported to <basename>` / `Export failed: ...` status; no PDF/print in that batch
  (PDF export was added later by ADR 0039); Mermaid fence ending at EOF
  without newline verified as an upstream MyGo editor line-hiding limitation with regression
  coverage.
- **Packaging/docs:** README (Chinese + English summary), docs/INSTALL.md, Makefile,
  scripts/build.sh, cross-platform release workflow, CI package coverage, verified `mygo.json`
  metadata including `fileAssociations`, third-party notices (including Pele/Mermaid/Lucide
  embedded bundle), updated user manual, feature checklist, testing matrix, roadmap and state.
- **PDF export + limit-removal follow-up (ADR 0039, 2026-12-23; superseded for HTML/emoji by the amendment below):** owner asked “导出支持一下pdf，注意表格的展开、mermaid完整显示”, then “解决一下限制”. Added `internal/export/pdf*.go` using `github.com/go-pdf/fpdf v0.9.0` + embedded Apache-2.0 Droid Sans regular/bold and Droid Sans Fallback (CJK) + SIL OFL Liberation Mono, with `golang.org/x/image/font/sfnt` coverage sanitization (unsupported glyphs → `?`, ZWJ/variation selectors dropped); real Latin bold, CJK simulated bold, 12° shear italics; A4 pagination/metadata/footer; inline/block Markdown mapping (links with annotations, underlines/strike, quote bars, nested lists/tasks); tables fully expanded (column fitting, wrapping incl. `<br>`/CJK, repeated headers, tall rows split across pages, no clipping); vector display+inline math via `internal/math` (Untie display list and quadratic→cubic curve conversion); monospace code panels with MyGo tokenizer syntax highlighting (`PDFOptions.Code` callback, unknown languages plain); Mermaid callback lazily creates Pele engine (light theme, MaxWidth 1200, SVG, 8 s), parses via MyGo `ui.ParseSVG`, rasterizes 8× (≤3600 px/side, 307 DPI at 2.5× display), caches by source, fits whole diagram centered with page breaks, falls back to code; local relative PNG/JPEG/GIF plus base64 `data:image/png|jpeg|gif` (<64 MiB) embedded fit-to-page with `[image: alt]` fallback, inline images still alt; raw HTML remains code fallback. `File > Export to PDF…` placed next to HTML export with `.pdf` dialog default; dialog/snapshot on UI thread, rendering/writing on a background goroutine, completion status posted via `Window.Update` (non-blocking). Added `export.TargetPathExt`/`WriteFileBytes`, tests in `internal/export/pdf_test.go`, `internal/export/file_test.go`, `pdf_export_test.go`, ADR 0039, notices and docs. Verified: 4-page A4 sample (181902 bytes), 2048×2360 embedded Mermaid at 307 DPI, 45/45 rows, 45/45 second lines, 4 repeated headers, 0 leaked Mermaid source; feature probe confirmed real bold/italic, highlighted mono code, vector math and data image; 3-goroutine concurrent export passed `-race`.
- **PDF HTML/CSS + emoji/rare-glyph amendment (2026-12-23 late):** owner asked for full PDF HTML/CSS layout, emoji and rare glyphs with no remaining loose ends. Reused `internal/htmlcss` in `internal/export/pdf_html.go` for block HTML/CSS (backgrounds/alpha, padding/margins/auto-centring, width/height, solid/dashed borders/radius, flex row/column/reverse/justify-content/align-items/gap, pre whitespace with HTML leading-newline rule ignored once, br/hr/img, display:none, style-only skip vs unreachable code fallback, page-sliced boxes, style rules also collected from nested quote/list blocks, `htmlcss.ParseFragment` pre/listing/textarea newline fix) and `pdf_html_inline.go` for paired inline HTML (CSS/style/semantic atoms with inner Markdown translated to HTML, plain tags hidden, source-only tags kept, `<u>/<ins>`/`<br>` preserved). Added inline Markdown/HTML `<img>` atoms with aspect fitting and local/`data:` loading, atom-aware Markdown line height and table row ascent/descent; fixed `hasVisibleRuns` for atom/math-only paragraphs. Expanded the embedded font stack with DejaVu Sans, Noto Sans Symbols 2, Noto Sans Symbols, monochrome vector Noto Emoji, Droid Sans Thai/Devanagari/Hebrew/Armenian/Georgian/Tamil/Ethiopic and NanumGothic, using generated BMP PUA cmap remaps (`internal/export/pdf_font_remaps.go`) for font copies with non-BMP glyphs so fpdf never panics; sanitize only falls back to `?` for code points no embedded font covers (e.g. most CJK Ext B). Added section 12 emoji/multilingual/rare fixture to `all-features.md`; added `internal/export/pdf_html_test.go` and `internal/htmlcss/html_pre_test.go`; updated ADR 0039, README, user manual, testing matrix, third-party notices, state/roadmap/lock. Documented remaining limits: no GSUB/GPOS shaping or bidi reordering (Arabic/Indic unshaped, RTL unreordered, emoji ZWJ/flag/skin-tone as components, monochrome vector emoji), PUA text extraction for remapped non-BMP glyphs, HTML table block-flow/no full grid/flex-wrap, oversized inline styled atoms not split across pages.
- **Tabbed sidebar + unified Sidebar switch + Workspace menu (2026-12-23, ADR 0041):** owner asked to move Files sidebar actions (Open Folder, New File/New Folder, Rename, Delete, Refresh) into the menu bar, merge the Files/Outline status buttons into one Sidebar button, and use tabs for Outline/Files. Implemented one 220 DIP sidebar with MyGo `ui.Tabs`/`ui.TabPanels` (`RoleTabList`/`RoleTab`/`RoleTabPanel`, tab strip + underline, click/keyboard switching, panel border keeps 220 DIP accessible width), `sidebarVisible`/`sidebarTab` signals with remembered hidden tab and outline-choice clearing on tab switch, single left `Sidebar` status chip (filename far right, chip style preserved), top-level `Workspace` menu with the removed operations dispatching to exported shell actions `OpenFolder/NewFile/NewFolder/RenameSelected/DeleteSelected/RefreshWorkspace` (auto-reveal Files as appropriate; no sidebar buttons remain), View menu `Toggle Sidebar`/`Toggle Outline`/`Toggle Files` with existing chords, and `settings.json` `sidebarVisible`/`sidebarTab` replacing legacy `outlineVisible`/`fileTreeVisible` (read-migrated with files priority and cleared on save). Tests: `internal/shell/sidebar_test.go`, updated `filetree_test.go`, `statusbar_test.go`, `outline_test.go`, `accessibility_test.go`, `motion_internal_test.go`, root `menu_test.go`/`preferences_test.go`, settings migration tests; docs/README/all-features/manual/testing/state/roadmap/work lock and ADR 0015/0033/0036 amendments synced; headless 900×700 renders inspected for both tabs.
- **Status bar Outline/filename swap + clickable switch chips (2026-12-23; superseded by ADR 0041):** Outline switch moved from far right to far left (old filename slot), filename moved to far right after Files; `outlineToggle` restyled with surface fill, 1 DIP border, radius 5, semibold 12 DIP, pointer cursor, hover/pressed states and accent checked fill/text; statusBar layout order changed accordingly (`internal/shell/shell.go`, ADR 0015 amendment); tests/docs updated.
- **Outline and navigation (2026-12-23, ADR 0040):** user asked to support outline and jump in both editor and PDF. Extracted shared `markdown.AnchorIndex` from `AnchorLine` for GitHub slug/percent/CJK/duplicate/label resolution; PDF export now emits fpdf bookmark outlines for every rendered Markdown heading (normalized nesting, empty `(empty heading)`, quote/list headings; `/PageMode /UseOutlines`) at the heading page/top, and turns `#fragment` links from Markdown, inline/block HTML `<a href>` and table cells into deferred internal link annotations resolved to the same page/Y as the bookmark (`finishInternalLinks`), omitting missing anchors while keeping external URI annotations. Editor now pairs hidden raw HTML `<a href>` tags (`Doc.htmlLinks`, no synthetic Link nodes) so hover/Ctrl+click/F12 jumps `#fragment` and opens decoded http/https/mailto links; existing sidebar outline/Markdown anchors retained. Added `internal/export/pdf_nav_test.go`, `internal/markdown/html_anchor_test.go`, `internal/shell/html_anchor_test.go`, raw HTML anchor fixture in `all-features.md`, ADR 0040 and docs/notices/manual/testing updates.
- **Prompt-before-save correction (late follow-up):** owner observed an edit saved immediately
  on exit without a prompt because `AutosaveInPlace` + 2 s/blur autosave made MyGo's close/quit
  path write silently. Switched `documentOptions` to `AutosaveOff` + `AskOnQuit: true`: pause/blur
  never writes the `.md`; Ctrl/Cmd+S or choosing Save in the close/quit prompt is the only disk
  write; Close/Quit prompt Save/Discard/Cancel for edited docs; recovery copies still protect
  crashes. Added regression test `TestDocumentOptionsPromptBeforeSaving` and updated all docs.
- **Review hardening:** workspace delete rejects `..`/roots and UniquePath cannot spin; case-only
  rename; HTML raw-text Unicode byte-length panic fixed; Windows settings permission test guard;
  asset imports reject non-regular files, cap reads, refuse escaping assets symlinks and escape
  alt text; CLI rejects non-regular/unreadable files; snapshot read rejects invalid UTF-8/NUL;
  File > Save is a custom synchronous menu item that flushes active table cells and pushes the
  latest snapshot before MyGo saves; close/quit flush hooks; startup migration of legacy
  `<userData>/recovery/` sidecars into MyGo recovery layout with `recovery.legacy` backup.

Parallel worktrees under `/home/nikki/Documents/go/paper-wt/` were used for all workstreams; all
branches are merged. They can be pruned later.

## Verification (actually executed after final code/docs merges)

From `/home/nikki/Documents/go/paper` on main (2026-12-23 latest, tabbed Outline/Files sidebar + single Sidebar switch + Workspace menu, ADR 0041):

- `gofmt -l .` -> no output, exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` -> exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` -> exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` -> all 16 packages ok (root 0.621s, export 1.705s, shell 3.085s), exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` -> all 16 packages ok (root 7.190s, export 14.686s, shell 16.820s), exit 0
- `go mod tidy -diff` -> no diff, exit 0; `git diff --check` -> clean, exit 0
- New tests pass: `TestFileTreeShowsWorkspaceFiltersAndTabsWithoutButtons`, `TestSidebarTabsSwitchAndStatusToggle`, `TestSidebarTabClickReportsPreferencesAndClearsOutlineChoice`, `TestSidebarHiddenRemembersTabAndPreferences`, `TestWorkspaceActionsWithoutWorkspaceReportStatus`, `TestStatusBarSidebarFirstFilenameLastAndButtonStyled`, `TestAppMenuWorkspaceAndSidebarDispatch`; updated filetree prompt/rename/delete/refresh/empty-state, outline, accessibility, motion, settings migration and menu tests.
- Headless 900×700 renders inspected for Files and Outline tabs: tab strip with accent underline, 220 DIP pane with continuous right border, CJK workspace/title/tree, indented Outline rows, single Sidebar chip at lower left and filename/path at far right; no sidebar action buttons. Real-window tab/menu/pointer verification remains manual.

From `/home/nikki/Documents/go/paper` on main (2026-12-23, HTML/CSS + emoji/rare-glyph PDF amendment):

- `gofmt -l .` -> no output, exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` -> exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` -> exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` -> all 16 packages ok (root 0.741s, export 1.785s, shell 3.128s), exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` -> all 16 packages ok (root 7.538s, export 14.378s, shell 17.511s), exit 0
- `go mod tidy -diff` -> no diff, exit 0; `git diff --check` -> clean, exit 0
- New tests pass: `TestPDFHTMLBlockLayout`, `TestPDFHTMLInlineCSSAndNestedMarkdown`, `TestPDFHTMLImagesAndPlaceholders`, `TestPDFHTMLBoundsPaginationAndFallbacks`, `TestPDFTableAtomRowHeight`, `TestPDFEmojiAndRareGlyphCoverage`, `TestParseFragmentPreLeadingNewline`.
- Visual/PDF checks: HTML/CSS probe rendered with `pdftoppm` (class background/border/radius, style inheritance, flex space-between/gap, dashed rounded box, pre whitespace without leading blank line, hr, auto-margin centred box, flex columns, mark/kbd/links); emoji/rare probe 0 missing across a 1361-codepoint NotoColorEmoji cmap scan, `pdftotext` no `?`, `pdftoppm` showed monochrome emoji, `𝕏`/`⤢`/`Ⱥ`/`龘`/`䶮` and multilingual scripts; updated `all-features.md` (new section-12 emoji/rare fixture) exported to 23 A4 pages / 500242 bytes, `pdftotext -layout` and `pdftoppm` page 16 confirmed the new fixture (RTL/unshaped limits documented).

From `/home/nikki/Documents/go/paper` on main (2026-12-23 latest, status bar Outline/filename swap + styled switch chips):

- `gofmt -l .` -> no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `go vet ./...`, `go mod tidy -diff` (no diff), `git diff --check` -> clean/exit 0.
- `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` -> all 16 packages ok (root 0.621s, export 1.717s, shell 2.981s), exit 0.
- `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` -> all 16 packages ok (root 7.050s, export 14.756s, shell 16.744s), exit 0.
- New `TestStatusBarOutlineFirstFilenameLastAndButtonStyled` passes; headless 900×700 renders checked (accent Outline chip left) and unchecked (surface/border chip left) inspected, with filename at far right after Files. Real-window hover/pointer verification remains manual.

Previous run on main (2026-12-23, PDF outline/internal navigation + editor raw HTML anchor links, ADR 0040):

- `gofmt -l .` -> no output, exit 0; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `go vet ./...` -> exit 0; `go mod tidy -diff` -> no diff; `git diff --check` -> clean.
- `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` -> all 16 packages ok (root 0.727s, export 1.851s, shell 3.038s), exit 0.
- `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` -> all 16 packages ok (root 7.405s, export 15.401s, shell 17.641s), exit 0.
- New tests pass: `TestPDFBookmarksOutlineAndInternalLinks`, `TestPDFNavigationWithoutHeadingsOrAnchor`, `TestAnchorIndexSharedRules`, `TestRawHTMLAnchorLinkRangeAt`, `TestRawHTMLAnchorLinkAttributesAndEdges`, `TestRawHTMLAnchorLinkJumpsToHeading`, `TestRawHTMLAnchorLinkOpensExternalURL`.
- Final `all-features.md` export: 23 A4 pages / 509841 bytes, 34 Markdown heading bookmarks (`/Outlines`, `/PageMode /UseOutlines`), 23 link annotations; destination page/Y equals the matching bookmark destination in tests; `pdftotext -layout` confirmed the raw HTML anchor fixture and navigation description.

Previous run on main (2026-12-23, PDF export + limit-removal follow-up):

- `gofmt -l .` -> no output, exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` -> exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` -> exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` -> all 16 packages ok (root 0.598s, export 0.600s, shell 2.585s), exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` -> all 16 packages ok (root 6.618s, export 4.518s, shell 15.757s), exit 0
- `go mod tidy -diff` -> no diff, exit 0 (fpdf v0.9.0 and x/image v0.47.0 direct)
- `git diff --check` -> clean, exit 0
- PDF end-to-end sample (`PAPER_PDF_MAIN_OUT=/tmp/main_sample2.pdf go test -run TestWritePDFForDocumentTablesAndRealMermaid .`): `pdfinfo` A4/4 pages, 181902 bytes; `pdfimages -list` one 2048×2360 RGB image at 307 DPI; `pdftotext -layout` 45/45 rows, 45/45 `<br>` second lines, 4 headers, 0 leaked Mermaid source lines; `pdftoppm` showed whole centered diagram uncropped and crisp. Comprehensive feature probe (192096 bytes) visually confirmed bold/italic, Liberation Mono highlighted code, vector inline/display math and `data:` PNG image. Concurrent 3-goroutine export passed under `-race`. Owner then reported a panic exporting `all-features.md`: fixed the `<u>/<ins>` Underline node case to output its inner text directly (previously `collectInline` recursed on the same range and overflowed the stack); added `TestPDFUnderlineDoesNotRecurse` and `TestPDFAllFeaturesCorpus`. A full `writePDFForDocument` run on `all-features.md` produced 30 A4 pages (2281349 bytes, 13 Mermaid images) in 1.82s at that point with no panic (before the HTML/CSS + emoji amendment; that follow-up produced 23 A4 pages / 500242 bytes, and the latest navigation build produces 23 A4 pages / 509841 bytes).
- Previous 2026-12-22 production-batch verification (all 16 packages, race 15.690s shell, build/vet/tidy/diff-check) was also executed and remains recorded in `docs/TESTING.md`.

## Not verified / remaining manual work

- **Real-window native matrix NOT YET RUN** for this batch on Linux/macOS/Windows: native
  File/Edit/View/Workspace menus, tabbed Outline/Files sidebar clicks/keyboard and single
  Sidebar switch, Workspace menu file actions, accelerators and document roles, close/quit Save/Discard/Cancel prompts
  and no-background-autosave checks, conflict/deleted/read-only/recovery prompts and legacy
  recovery restore flow, OS open-with/file
  associations, native Open/Save/folder/image/confirm dialogs, OS clipboard PNG paste, drag/drop,
  zoom/fullscreen persistence, file-tree operations/delete confirmation, HTML/CSS rendering,
  table keyboard selection, and HTML/PDF export save dialog/output (including PDF table pagination, whole Mermaid pages, vector math, highlighted code, HTML/CSS blocks and styled inline HTML, emoji/rare glyphs, inline/block images, PDF viewer bookmark outline/internal jumps, editor raw HTML anchor clicks and non-blocking background completion). Headless/fake tests only; see `docs/TESTING.md` matrix rows marked NOT YET MANUALLY RUN.
- No release archives were built/published in this session; releases are unsigned plain Go
  binaries (no macOS .app/.dmg, Windows installer, Linux packages/desktop entry). MyGo CLI
  packaging was not executed offline; `mygo.json` file associations require that packaging path.
- Physical OS CJK IME, screen-reader/AT-SPI audible output and crash-kill recovery remain
  per-platform manual checks.
- Upstream MyGo limits remain: Mermaid EOF-without-newline fence stays source-only; soft-wrap
  quote border; 25 token kinds limit underline composition; nested inline boxes; etc.
- Incremental parsing remains deferred; full parse still runs on each edit; unchanged-source
  parse/derived caches reuse.

## Known risks / notes

- File tree delete is permanent with a native confirmation (no trash/watcher/multi-select).
- Imported image assets are not cleaned up on undo or partial failure.
- `internal/recovery` keeper is no longer run in production; the package remains for its tests
  and the startup migration helper.
- Legacy recovery migration unit tests check the generated MyGo index/session layout, but a
  real crash-upgrade restore was not exercised in a window.
- PDF Underline regression: paired `<u>/<ins>` spans are Underline nodes covering inner text;
  the PDF renderer must draw them directly rather than recursing into the same range.
- PDF reuses `internal/htmlcss` for the documented HTML/CSS subset only (no full CSS grid,
  absolute positioning, `flex-wrap`, or CSS table layout; oversized inline styled atoms do not
  split across pages). The font fallback stack covers emoji and many rare/multilingual glyphs via
  BMP PUA remaps, but has no GSUB/GPOS shaping or bidi reordering (Arabic/Indic unshaped, RTL
  unreordered, emoji ZWJ/flag/skin-tone as components, monochrome vector emoji); code points
  outside all embedded fonts (e.g. most CJK Ext B) still become `?`, and extracted remapped
  non-BMP glyphs are PUA. Remote images are not fetched; missing/remote images show alt text;
  Mermaid remains an 8× raster PNG; PDF is fixed A4. PDF bookmarks cover Markdown headings only
  (raw HTML `<h1>`–`<h6>` are not bookmarked), there is no printed TOC page, missing `#fragment`
  anchors create no annotation and internal jumps are same-document only; editor raw HTML anchors
  are links only for paired hidden `<a href>` tags and use source-offset hit testing.

## Exact next action

- **Manual matrix** for production batch + PDF export: Linux first, then macOS/Windows — native File/Edit/View/Workspace menus, tabbed Outline/Files sidebar + single Sidebar switch and Workspace file operations, save dialogs (HTML/PDF defaults and errors), close/quit save prompts, recovery/conflict, file tree ops/delete confirm, image picker/clipboard/drop, zoom/fullscreen, HTML/CSS rendering, table keyboard selection, raw HTML anchor Ctrl+click jumps, and PDF output (A4 footers, full table page breaks/repeated headers, wrapped `<br>` rows, whole 8× Mermaid diagrams, PDF viewer bookmark outline and internal `#fragment` jumps, vector math, highlighted mono code, block/inline HTML/CSS layout and styled spans with nested Markdown, emoji/rare/multilingual glyphs with documented shaping/bidi limits, data-URL/local and inline images, missing/remote image placeholders, real Latin bold/italic and non-Latin simulated bold, links, background completion while the window stays responsive).
- **Release** when wanted: tag `v*` for the release workflow; optionally package via MyGo CLI (`fileAssociations`) and add signing/notarization/installers in a separate task.
