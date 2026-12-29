# Roadmap

Status values: `Proposed`, `Ready`, `In Progress`, `Review`, `Done`, `Blocked`. Change a status only when repository evidence supports it.

Commit-status note (2026-12-22): historical paragraphs below that call earlier batches “uncommitted” record their state when written; those batches are merged in local `main` history. The production-hardening batch (including the export menu, review hardening, legacy recovery migration, and documentation merges) was merged and pushed to `origin/main` on 2026-12-22; per-platform real-window manual verification remains open.

## M0 — Feasibility and editor spike

Status: Done — tracked as [gelinpolin/paper#1](https://github.com/gelinpolin/paper/issues/1);
all 11 acceptance criteria are verified, the last one (CJK IME in the real window) by a human on
2026-12-13.

- [x] Audit the exact MyGo `ui/editor` version and APIs (v0.11.1, re-checked at v1.0.0-beta.12).
  Evidence: `docs/research/MYGO_EDITOR_AUDIT.md`.
- [x] Audit Markdown parser options and fix the parser boundary (ADR 0003).
  Evidence: `docs/research/MARKDOWN_ENGINE_RESEARCH.md`.
- [x] Create `go.mod` pinning `github.com/egoist/mygo v1.0.0-beta.12`; no other direct
      dependencies. Re-check for `v1.0.0` before M1 and bump if it has shipped.
- [x] Build a minimal Native window with a Markdown source buffer opened from a file path.
- [x] Prove heading, bold/italic, inline-code and link marker projection from parser spans.
- [x] Record the reveal-granularity decision in an ADR (0004); copy semantics recorded there
      for M1.
- [x] Verify caret reveal/hide, selection mapping and deletion next to hidden markers.
- [x] Verify typing, deletion, undo/redo and CJK IME, including composition next to a marker.
      CJK IME verified by hand on 2026-12-13: composing 你好 before and after a `**` marker then
      undoing drops no characters.
- [x] Verify save/reopen byte fidelity for LF, CRLF, mixed endings, missing final newline, CJK,
      emoji/ZWJ and combining marks.
- [x] Record limitations and decide whether MyGo needs an upstream extension or local adapter:
      no upstream work needed for the M0 scope.

Exit condition: a small, tested end-to-end slice works without a second authoritative rich-text
model, and the two open interaction decisions are written down.

## M1 — Core Markdown editing

Status: Done — [gelinpolin/paper#2](https://github.com/gelinpolin/paper/issues/2) closed after its
review fixes; the M1d recovery race ([#9](https://github.com/gelinpolin/paper/issues/9)) is fixed
and merged; #9 closed after the owner's manual crash-recovery check.

- [x] Paragraphs and headings (headings styled by line, paragraphs plain).
- [x] Bold, italic and inline code rendered as faces (ADR 0005). Strikethrough was not
      expressible in the M1 MyGo generation; it now renders on MyGo v1.0.0-beta.14 (ADR 0005
      amendment, 2026-12-20).
- [x] Links open on Cmd+click for http/https/mailto, in every form Markdown writes them — inline,
      titled, reference, angle autolink, mail address and bare URL (ADR 0009), proven with
      `ui.Tester` over section 10 of `all-features.md`.
- [x] Ordered lists keep their markers, bullets drawn as `•`, task items left alone until M2
      (issue #3).
- [x] List continuation on Enter comes from the editor itself; paper only names its language
      "Markdown" (ADR 0006). Tab/Shift+Tab move an item by two spaces (issue #4).
- [x] Source mapping and robust selection behavior (byte offsets, hidden-marker stepping).
- [x] Basic save, external modification warning, and a crash-recovery sidecar (issue #5); the
      keeper's Save race is fixed (issue #9).

## M2 — Structural Markdown

Status: Complete — M2a (fenced code blocks, `docs/images/m2a-code-block.png`), M2b
(tables, `docs/images/m2b-table.png`), Markdown kernel K1 (quotes, nested lists, task items,
setext headings, thematic breaks) and the quote/task rendering pass
(`docs/images/quote-task.png`) are done, and K2a block images (`docs/images/k2-image.png`)
and K2b inline HTML/comments/hard breaks/entities (`docs/images/k2b-html.png`) are done. The
outline and find/replace slice is done (`docs/images/m2-outline.png`). Raw HTML blocks originally
stayed source by design; native HTML/CSS rendering now covers the supported subset (ADR 0032 and
its amendment, production-hardening section below). Fenced-code syntax highlighting (ADR 0021,
`docs/issues/0007`) is merged into `main`, and the
kernel-completion pass (ADR 0022, `docs/issues/0008-kernel-completion.md`) resolved the
documented kernel limits and polish items.

- [x] Block quotes and nested lists (K1).
- [x] Task lists (K1; interactive check boxes, source toggling as one undo step).
- [x] Fenced code blocks and language labels (M2a).
- [x] Images and relative assets (K2a).
- [x] Tables (M2b); interactive cell editing, toolbar/context commands and column alignment added
     2026-12-15 (ADR 0019).
- [x] Setext headings and thematic breaks (K1).
- [x] Inline HTML, comments, hard breaks and entities (K2b; raw HTML rendering extended by the
      native HTML/CSS subset in ADR 0032; standalone raw HTML `<img>` blocks render as images,
      ADR 0023).
- [x] Find/replace and outline (M2 final slice).
- [x] Code syntax highlighting for fenced code blocks through MyGo's syntax tokenizers and the
      editor's theme token colors (ADR 0021; merged).
- [x] Kernel completion: bounded code-token cache, safe Cmd/Ctrl+Enter block splitting, emoji
      shortcodes, heading anchors/outline repeat click, block image reload/fit/percent/link/
      title/container polish, multi-line/list definitions, cached table references, muted
      quote / `<mark>` / code backgrounds, and review-driven regressions (ADR 0022).
- [x] Deferred cleanup batch 1: source snapshot/parse reuse for unchanged source, table row/
      column moves, tall-table inner scrolling, multi-cell selection deletion and standalone
      raw HTML `<img>` blocks (ADR 0023, `docs/issues/0009-deferred-items.md`).
- [x] Table drag/scroll batch: row/column drag reorder (one undo), derived column resize,
      horizontal inner scrolling with wheel/Shift+wheel, and shared editor-content-width fit
      (ADR 0025, `docs/issues/0011-table-drag-scroll.md`).
- [x] Image revalidation batch: off-UI stat/read/hash/decode, coalesced request-driven
      rechecks and same-size/same-mtime content revalidation with digest checks
      (ADR 0026, `docs/issues/0012-image-revalidation.md`).
- [x] Inline HTML script baseline batch: paired simple `<sup>/<sub>` spans render as measured,
      baseline-shifted native text objects outside selection and reveal source on caret entry,
      including table-cell inactive styling (ADR 0027, `docs/issues/0013-inline-html-script.md`).
- [x] Strikethrough rendering and MyGo v1.0.0-beta.14 pin bump: `~~x~~`/`~x~` parse as
      `Strikethrough` nodes, project as composable runs and render bold/italic/strikethrough/code
      across 15 combinations in document and table cells; `<u>/<ins>` underline nodes use the
      spare token slot; `TokenDeleted` restored to MyGo diff red (ADR 0005 second amendment,
      2026-12-20).
- [x] Complete editing kernel and shortcut conventions: `internal/editing/commands.go`
      heading/quote/list/fence/code/link/image/underline/clear-format/table/hard-break commands,
      format/paragraph/edit/view shortcuts on macOS and Linux/Windows
      (intercepted before MyGo defaults), Source Code Mode, and a table block padding fix
      (ADR 0029, 2026-12-20).
- [x] Table multi-line/auto-height/TSV batch: canonical `<br>` line breaks and CJK soft wrap in
      inactive and active cells, content-measured row/table-block heights with a 280 DIP grid
      viewport and fixed toolbar, rendered-row-bounds row drag mapping, and multi-cell selection
      TSV Copy/Cut/Paste with single-value fill and automatic row/column extension (ADR 0030,
      2026-12-20; uncommitted in the working tree at handoff). Follow-up 2026-12-21 amendment:
      ragged TSV (missing trailing elements leave source cells untouched, explicit empty clears),
      short-row missing-cell materialization with values aligned to target columns, raw
      header/delimiter/cell spelling and extra cells preserved, pipeless new-row outer-pipe
      fallback, EOL-preserving generated rows/insert row/column, clipboard empty/newline-only
      no-op, exact-1x1 fill, unavailable-context failure status, clear/cut/delete routing and
      context menu on a selected table even over an unselected same-table cell (ADR 0030
      amendment, 2026-12-21; still uncommitted). Second shell round: unified `tableSelectionValid`
      / `dropStaleTableSelection` policy (Apply and every input route drop stale selections and
      fall through to the document), copy/cut without a UI context reports `Copy failed:
      clipboard unavailable` without panic and keeps state, empty/newline-only clipboard paste
      keeps the live selection, and the table-selection context menu emits exactly one separator
      with hover and none without; second/third editing round: `finalizeRawTableRow` required
      pipe/backslash safe-space repair, `SanitizeCellText` trailing-backslash safety, raw-slot
      `ClearTableCells`/pipeless compact clear, raw-slot `InsertTableColumn` with delimiter
      spelling preserved when recoverable, and GFM task-list table prefixes (ADR 0030/0031
      amendments, 2026-12-21; still uncommitted). Final round: Source Code Mode invalidates and
      clears table selections (no old TSV copy/hidden-cell edits; copy/cut/paste/delete/menu
      routes act on visible raw source; exiting needs a fresh selection), and EOF-without-
      trailing-newline deletion of the last row or EOF table removes the preceding complete
      line ending cleanly (ADR 0030/0031 final amendments, 2026-12-21; still uncommitted).
- [x] Table move source fidelity: row/column moves preserve padding spaces/tabs, empty-cell
      padding, per-row outer-pipe styles, delimiter dash/alignment spelling, quote/list
      prefixes, and positional LF/CRLF/CR/mixed line endings with EOF-no-newline (ADR 0031,
      2026-12-20; uncommitted). 2026-12-21 amendment extends EOL preservation to inserted
      rows/columns and paste-appended rows and uses raw delimiter/header extension in
      `PasteTableCells`. Second/third editing round: raw-row safety finalization (`MoveTableColumn`,
      `PasteTableCells`, `ClearTableCells`, `InsertTableColumn`), backslash safe spaces, compact
      short-row padding preserved for existing-slot moves, `InsertTableColumn` now raw-preserves
      existing delimiter/row spelling when recoverable, task-list prefix recognition, and an
      explicit round-trip exception for rows needing required-pipe/backslash repair;
      `DeleteTableColumn`/`SetTableColumnAlign`/`InsertTableRow` still generate canonical content
      syntax; EOF-without-newline `DeleteTableRow`/`DeleteTable` remove the preceding LF/CRLF/CR
      ending with the target through EOF without stray newline bytes (ADR 0031 final amendment,
      2026-12-21; still uncommitted).

## M3 — Parser and performance

Status: Done — correctness/fuzz and benchmarks merged in `524b889` (2026-12-14); stateful
incremental parsing remains deferred (ADR 0016). The M4 audit covered projection/layout caches
and stale async results (ADR 0017). Kernel completion (ADR 0022) added a bounded per-App
code-token LRU cache and resolved multi-line/list definitions and nested empty quote reveal;
deferred cleanup batch 1 (ADR 0023) caches source snapshots by buffer version and reuses the
parsed document/derived caches for unchanged source with full-parse fallback on edits.

- [x] Correctness corpus and fuzz/property tests.
- [ ] Stateful incremental parsing diffing (deferred; ADR 0016) — unchanged-source source/parse
      reuse and full-parse fallback caches landed in ADR 0023; CI perf/fuzz smoke gates were added
      2026-12-25 (docs/governance batch), but every edit still triggers a full parse.
- [x] Projection and layout cache invalidation (audited in M4; no projection/layout cache, ADR 0017).
- [x] Large-document profiling and benchmarks.
- [x] Stale async-result rejection (audited in M4, ADR 0017).

## M4 — Advanced features and polish

Status: Complete for the source-first native scope; Mermaid moved to M5 and math rendering
landed post-M5 after the selection research (ADR 0028).

- [x] Math extension (ADR 0028, `docs/issues/0015-math-rendering.md`; merged post-M5 into local
      `main`). Technical selection `docs/research/MATH_RENDERING_RESEARCH.md` chose Untie
      v0.5.1 core + own MyGo beta.12 adapter + embedded STIX Two Math (SIL OFL 1.1). Implemented:
      display math blocks and measured inline formulas drawn natively through Painter/Path,
      selection reveal, table-cell source fallback, async coalesced loader with 128-entry
      frame-pinned cache, failure fallback to source, Unicode/CJK tests, headless screenshots and
      boundary/CI updates. Limits: no CJK font fallback, tall inline formulas stay one row,
      no math source-map editing or persistent cache.
- [x] Rich clipboard behavior (table TSV, source-exact Cmd+Shift+C, task names).
- [x] Accessibility and keyboard polish (outline levels/name, task/image/find-bar names).
- [x] Complete editing kernel, shortcut conventions and Source Code Mode (ADR 0029).
- [x] Recovery and fault-injection testing (keeper/store/corrupt/stale/removed-file).
- [x] Cross-platform CI and manual test matrix (pure CI matrix plus Linux headless UI job
      for shell/mermaid/boundary suites and focused race, issue 0014; `docs/TESTING.md` manual
      UI matrix for real windows).

## M5 — Mermaid preview

Status: Complete — M5a–M5c merged into `main` in `14de404` (2026-12-19; includes
`feat/mermaid-core` `5f8be88` and preview `a44f429`). Post-M5 interaction polish (responsive fit,
inline zoom/pan controls, Ctrl/Cmd+wheel zoom, full-screen viewer) is merged into local `main`
(ADR 0024, `docs/issues/0010-mermaid-interaction.md`). M5d Linux real-window checks and CJK IME
composition coverage completed 2026-12-20; issue #10 closed. macOS/Windows real-window and audible
speech checks remain in the general manual matrix. Decisions in ADR 0018 and ADR 0024.

- [x] M5a — `internal/mermaid` Pele/goja engine, contract, limits and golden tests (`5f8be88`,
      merged in `14de404`).
- [x] M5b — `projection.Diagram`, whole-block reveal, the native preview block, the conditional
      click shield and the height clamp.
- [x] M5c — async hash-keyed cache, one worker with coalesced queued renders and one posted
      refresh, stale-result guard, theme invalidation and live preview. Live update is immediate
      and asynchronous; no debounce is needed because the UI never waits on the engine. ADR 0034
      later replaced the stacked reveal with in-place source editing for ready
      diagrams (renders still update while editing and show on leaving).
- [x] Mermaid interaction polish — responsive fit to the editor column (≤640 DIP, 55% height
      clamp), inline zoom/pan/reset controls that do not change block height, Ctrl/Cmd+wheel zoom,
      one-click source reveal preserved, full-screen modal viewer with zoom/pan/wheel/close and
      accessibility labels (ADR 0024, `docs/issues/0010-mermaid-interaction.md`).
- [x] M5d — CJK/dark/accessibility/error hardening: light/dark real windows, narrow/short/large
      resize, tall clamp, click/shield/leave, wheel scroll, zoom/full-screen controls, error card
      reveal, AT-SPI names and CJK IME composition regression tests completed on Linux 2026-12-20
      (macOS/Windows and audible speech remain per-platform manual matrix items).

Exit condition: a fenced `mermaid` block previews as native SVG, reveals its exact source while
editing, survives malformed input and stale async results, and leaves the Markdown buffer
byte-identical when the document is unchanged.

## Production hardening (2026-12-22 batch)

Status: **In Progress** — implementation is merged on `main` (including the HTML/PDF export
menus, ADR 0038/0039, and review hardening) and headlessly verified; the real-window manual
matrix has not been run.

- [x] Desktop document lifecycle via MyGo Documents: CLI flags, native File roles/menus,
      Open Recent, explicit save only with close/quit prompts (no background autosave),
      Save As/Revert/Close/Quit, conflicts, deleted/read-only handling, recovery copies,
      quit prompt (ADR 0035; commits `3c0b0e8`, `3592f79`; original one-window-per-document
      model later superseded by ADR 0042 single-window document tabs and custom File menu).
- [x] Workspace file tree + persistent preferences + View menu/zoom: mutually exclusive
      Files/Outline sidebar, folder picker, New File/Folder/Rename/Delete/Refresh with native
      confirmation, `settings.json`, zoom 0.5–3 and full screen (ADR 0036; commits `397ed3e`,
      `595f463`, merged by `c182105`).
- [x] Image insertion, clipboard PNG paste and drag/drop: native picker, PNG preference over
      text, `assets/` imports/in-place references, one undo per insertion, drop routing for
      documents/images and status reports (ADR 0037; commits `5bf4500`, `06caa70`, `683a757`).
- [x] Table keyboard grid range selection: arrows/Shift extension, Tab/Home/End, table-scoped
      Select All, Enter edit/Escape clear, focus scroll, stale-selection fallthrough
      (ADR 0030 2026-12-22 amendment; commits `baa378f`, `0b248f3`).
- [x] Standalone HTML export (`internal/export`), native `File > Export to HTML…` menu with
      atomic writer (ADR 0038; commits `8c913b8`, `422d964`, `c4866e5`, `8d09125`) and Mermaid
      EOF-without-newline verification (ADR 0018 2026-12-22 amendment).
- [x] PDF export (`internal/export` + fpdf v0.9.0 + embedded font fallback stack: Droid Sans
      regular/bold/Fallback/scripts, Liberation Mono, DejaVu, Noto Sans Symbols/Symbols 2,
      monochrome Noto Emoji, NanumGothic; BMP PUA remapping for non-BMP), native
      `File > Export to PDF…` menu beside HTML, same atomic writer/status flow with background
      rendering/writing and UI-thread status; block/inline HTML/CSS layout reusing
      `internal/htmlcss`, styled inline HTML with nested Markdown, local/`data:` images for
      blocks and inline Markdown/HTML `<img>`, full table expansion with repeated headers,
      split tall rows and atom-aware row heights; whole Mermaid rasterization via Pele + MyGo
      SVG at 8× (~307 DPI); vector math via `internal/math`; tokenizer-based monospace code
      highlighting (ADR 0039 and 2026-12-23 amendment; tested headlessly and with rendered
      samples; GSUB shaping/CJK Ext B remain documented limits).
- [x] Outline and navigation across editor and PDF (ADR 0040): shared `markdown.AnchorIndex`
      (editor `AnchorLine` + PDF), editor raw HTML `<a href>` hover/Ctrl+click/F12 range pairing
      without synthetic nodes, PDF bookmark outline for Markdown headings with normalized levels,
      deferred internal `#fragment` link annotations matching bookmark destinations for Markdown,
      HTML and table links, missing-anchor omission and external URI preservation; tested headlessly
      and with a 34-bookmark all-features export. Follow-up status-bar discoverability: Outline
      switch at far left, filename at far right after Files, Files/Outline styled as distinct
      clickable chips (ADR 0015 2026-12-23 amendment).
- [x] Tabbed sidebar + unified Sidebar switch + Workspace menu (ADR 0041, 2026-12-23): one
      220 DIP sidebar with MyGo `ui.Tabs`/`ui.TabPanels` (`Outline`/`Files`), one status
      `Sidebar` switch (remembers tab while hidden), Files actions moved to the top-level
      `Workspace` menu (Open Folder…/New File…/New Folder…/Rename…/Delete…/Refresh) with no
      sidebar action buttons, View adds Toggle Sidebar and renames Toggle File Tree to Toggle
      Files, `settings.json` persists `sidebarVisible`/`sidebarTab` and migrates legacy
      `outlineVisible`/`fileTreeVisible`; headless tests and 900×700 renders inspected, real
      desktop menus/tabs remain in the manual matrix.
- [x] Resizable sidebar width (ADR 0042 2026-12-26 amendment; `de9e300`): 6 DIP right-edge
      `RoleSplitter` handle (localized, Range 140–480, Step 10) drags live with one preference
      report on release, double-click resets 220, arrows/Home/End adjust, pointer cancel restores,
      persisted `sidebarWidth` (140–480 default 220, legacy/partial preservation, sibling/new/
      restart tabs), narrow-window effective clamp preserves a 160 DIP editor and reachable handle
      without rewriting stored width; regression tests + independent verifier APPROVE (after
      fixing drag-x<=0 reset and narrow-window collapse/offscreen-handle majors); real-window
      pointer/hover/resize checks remain manual.
- [x] Review hardening: workspace delete traversal guard/UniquePath/rename edge cases, HTML
      raw-text Unicode safety, Windows settings test, asset import bounds/symlink/escaping,
      synchronous Save/flush/close/quit snapshot path, CLI regular/UTF-8/NUL checks, and legacy
      recovery sidecar migration (commits `54e445a`, `af8b052`).
- [x] HTML/CSS native rendering + selectors/`!important`/`font-family`/inline-border
      amendment (ADR 0032 and 2026-12-22 amendment; commits `1d586c3`, `b0b6748`).
- [x] Interaction motion Phase 1 (ADR 0033; `2d4afa0`) and Mermaid viewer usability (ADR 0034;
      full-stage viewer, pointer zoom/pan, in-place source reveal).
- [x] Packaging metadata, README, install docs and release workflow (packaging batch
      `9b060f9`, `ac7ec36`; refreshed by `feat/docs-project` including `fileAssociations`).
- [ ] **Manual real-window verification** on Linux, macOS and Windows for all new native paths:
      File/Edit/View menus and accelerators, document roles, close/quit save prompts (no background autosave),
      conflict/deleted/read-only/recovery, native dialogs, OS open-with/associations,
      drag-drop, OS clipboard PNG paste, zoom/fullscreen persistence, file-tree ops/delete
      confirm, HTML/CSS rendering, table keyboard selection (matrix rows marked **NOT YET
      MANUALLY RUN** in `docs/TESTING.md`).
- [ ] **HTML/PDF export native manual verification**: the `File > Export to HTML…`/`Export to PDF…`
      menus and ADR 0038/0039 are merged and covered by headless tests; verify native save dialogs,
      default filenames, outputs (including PDF table pagination, whole Mermaid diagrams,
      vector math, highlighted code, HTML/CSS blocks and styled inline HTML, emoji/rare glyphs,
      PDF viewer bookmark outline and internal jumps, editor raw HTML anchor jumps,
      inline/block images and non-blocking status) and error paths on real windows together
      with the matrix above.
- [x] Open-source readiness and native release packaging (2026-12-26): bilingual
      `README.md`/`README.en.md` rewrite, new headless README screenshots and refreshed feature
      screenshots, desensitization while preserving engineering docs; MyGo CLI multi-platform/
      multi-arch `.github/workflows/release.yml` (Linux amd64/arm64 deb/rpm/Arch source/AppImage/
      tar.gz/install.sh, macOS universal DMG, Windows amd64/arm64 NSIS installer + portable exe,
      `SHA256SUMS`) with optional GitHub Secrets for macOS Developer ID signing/notarization and
      Windows Authenticode signing, and ad-hoc/unsigned fallback; docs `docs/RELEASE.md`/
      `INSTALL.md`/testing updated. Linux amd64+arm64 packaging and asset collection verified
      locally at 0.1.0; actual GitHub Actions runs, real signing certificates and release tagging
      remain pending. (Superseded on 2026-12-29 by the MyGo Updater release flow; see the
      2026-12-29 items below.)
- [x] MyGo Updater release flow (2026-12-29): macOS ad-hoc, Windows/Linux unsigned;
      `mygo.json` `updates.publicKey`
      and `updates.github`; updater plugin + `File > Check for Updates…`; release workflow uses
      `go tool mygo build ... -upload` with `MYGO_UPDATER_PRIVATE_KEY` to upload signed update
      archives, per-platform manifests, install scripts and `SHA256SUMS`; docs updated.
- [x] Updated release workflow validated on GitHub runners for prerelease `v0.1.0-rc.3`
      (run 52491875464, commit `418ecb3`): Linux/macOS/Windows builds, `-upload`, `publish`,
      22 assets, matching `SHA256SUMS`, all manifest URLs/sizes and Ed25519 signatures verified;
      CI deb/rpm/`install.sh` install-uninstall verified (Linux).
- [x] Release asset layout follow-up (2026-12-29): removed `install.sh`/`install.ps1` from Release
      assets (installation steps now live in README/INSTALL.md); `publish` runs
      `scripts/prepare-release-assets.py` on the Draft Release to delete install scripts, rename
      packages/updates to grouped platform/distro names and rewrite `update-*.json` URLs (Ed25519
      signatures unchanged); `scripts/release-checksums.sh` maps final grouped names (including
      `.delta`); verified locally with scripts and a temporary draft-release probe, then validated on
      GitHub Actions for `v0.1.0-rc.5` (run 52531077398: all 7 jobs green, 20 grouped assets, no
      install scripts, checksums and Ed25519 signatures verified); already-published prereleases
      (`v0.1.0-rc.3`/`v0.1.0-rc.4`) intentionally keep the old layout.
- [x] Stable release `v0.1.0` (2026-12-29): `workflow_dispatch` run 52548902968 succeeded all
      7 jobs; published as a stable release with 20 grouped assets (no install scripts),
      `SHA256SUMS` (19 entries) and five manifests verified, Ed25519 signatures verified for all
      7 archives/AppImages.
- [ ] Remaining release acceptance: real Windows installer shortcuts/uninstall and Updater
      runtime flows, macOS DMG drag-install and Updater runtime flows,
      and make the repository public (or configure an accessible update source) before relying on
      GitHub in-app updates.

Exit condition: the new native paths pass the per-platform manual matrix with recorded
evidence, the export menus match their ADRs, and any release artifacts are intentionally built
and verified.

## Image rendering polish (2026-12-24 batch, issues #18–#22)

Status: Done — merged on `main` and headlessly verified (full test + race); real-window manual matrix remains.

- [x] #18 HTML `<img>` sizing/alignment and images inside rendered HTML blocks: standalone raw HTML
      `<img>` honors `width`/`height` attributes, inline `style` `width`/`height`/`max-width`,
      aspect ratio, column clamping and `align`; README icon renders 128×128 right-aligned; `<img>`
      inside rendered HTML blocks draws through the shared async loader with alt fallback and
      height updates; HTML presentation `align` and CSS `max-width` mapped (ADR 0013/0023/0032
      amendments).
- [x] #19 table-cell images: inactive cells render Markdown (inline, reference-style, link-wrapped)
      and standalone raw HTML `<img>` images through the async loader with cell-width fitting,
      HTML attribute/style sizes, column alignment, alt/placeholder fallback, automatic row/table
      height growth and column-resize reflow; active cells keep source editing (ADR 0013/0030
      amendments).
- [x] #20 inline images: non-block Markdown images (mixed text, headings, lists, quotes, emphasis,
      link-wrapped badges) and single-line raw HTML `<img>` outside source-only containers render
      as measured one-row native inline objects (row-height cap, alt chip fallback, tooltip,
      accessible alt, linked click, span reveal; ADR 0013/0032 #20 amendments).
- [x] #21 review fixes: table-cell image range clipping (no raw Markdown leak for entity/emphasis/
      code/escaped-pipe alt), constrained/padded/flex HTML-block image content widths, loaded HTML
      image accessible labels + RoleGroup wrapper, PDF export CSS `max-width` clamp (ADR 0030/0032/
      0039 amendments).
- [x] #22 follow-up verifier fixes: flex shares applied to nested/auto/fixed child boxes and propagated
      into content-width/height measurement; flex gap subtracted from share space; wide natural inline
      images clamped to editor column; PDF inline raw HTML `<img>` percentage width/max-width resolved
      against laid-out paragraph width (ADR 0032 amendment; shell/export regression tests).
- Verified on `main` at `519168a`: gofmt clean, build/vet/tidy/diff-check clean, `go test -count=1 ./...`
  all 16 packages ok (root 0.768s, export 1.825s, shell 3.374s), `go test -race -count=1 ./...` all
  16 packages ok (shell 23.016s, export 14.755s); headless README render confirmed 128 px right-aligned
  icon and rendered screenshot table images; inline-image probe confirmed mixed text/heading/list/
  quote/link/raw-HTML inline images.

## UX polish (2026-12-24 batch, ADR 0043)

Status: Done — merged on `main` at `46589c6` and headlessly verified; real-window manual checks remain.

- [x] Local file links: `LocalLinkOpener` resolves relative/absolute local paths (percent-decoded,
      query ignored, local `file://`), Markdown targets open/focus tabs + `#heading` scroll via
      `JumpToAnchor`, other existing files/directories use `mygo.Shell.OpenPath`, failures show
      `Open failed: ...`; source/selection unchanged.
- [x] Link label colour: Markdown visible label bytes and paired raw HTML anchor inner text get a
      projection `Link` run; shell semantic tokens recolour the Heading slot (`#0969da`/
      `#58a6ff`) without changing the 25 token slots/15 face combinations; inactive table cells
      use RichText text colour; source/active cells and exports unchanged.
- [x] Tables default fully expanded; `tableExpanded` records only explicitly collapsed tables and
      the toolbar/context toggle collapses to the 280 DIP inner-scroll viewport and expands back.
- [x] Right-floated standalone raw HTML `<img>` with computed right alignment followed by one
      top-level paragraph: derived left-text/right-image block (16 DIP gap, ≥160 DIP text, alt
      placeholder, shared reveal on click/selection); all other alignment/block/multi-paragraph
      cases keep existing behavior.
- [x] Document tab strip close/new buttons aligned as fixed centered 22×22/24×24 targets with
      11×11/13×13 icons.
- [x] Link hand pointer (commit `4a5e105`): Ctrl/Cmd hover uses MyGo's definition-link cursor
      only over real Markdown/raw HTML/CJK links (`trackLinkPointer` gates `NoDefinitionLink`),
      so prose keeps the I-beam; `TokenLink` uses link colour and a `TokenCode` semantic
      overlay preserves italic+strikethrough+code colour outside links. Hand is word-based
      (label spaces/punctuation keep I-beam). Tests: `TestCtrlHoverShowsLinkPointerCursor`,
      `TestSemanticTokensPreserveCodeComboColour`, updated token-theme tests.
- [x] Whole-link hover underline (commit `d93f216`): `Apply` collects link-label runs and
      `drawLinkUnderline` (editor `DrawOver`) paints one continuous 1 DIP underline from the
      label's first caret to its last across spaces/words/formatted runs (wrapped labels per
      row; Source Code Mode uses the full link syntax), aligned with MyGo's word underline;
      hand cursor remains word-based over link words/CJK chars. Tests:
      `TestCtrlHoverUnderlinesWholeLink`, `TestLinkUnderlineRectsWholeLabelForms`.
- Verified on `main` at `46589c6`: `gofmt -l .` no output, build/vet/tidy/diff-check clean,
  `go test -count=1 ./...` all 16 packages ok (root 0.757s, export 1.769s, shell 3.497s),
  `go test -race -count=1 ./...` all 16 packages ok (root 7.091s, export 14.558s, shell 23.771s).
  Tests: `TestLocalLinkTarget`, `TestWorkbenchLocalMarkdownLinkOpensTabAndAnchor`,
  `TestLinkLabelsRenderBlue`, `TestTableExpandCollapseOption`, `TestFloatRightImageWrapsFollowingParagraph`,
  `TestHTMLImageFloatRightTextLeft`, `TestDocumentTabButtonsCenterIcons` (plus updated table/scroll tests).
  Follow-up `4a5e105`: `gofmt`/build/vet/tidy/diff-check clean, all 16 packages ok in `go test`
  (root 1.302s, export 2.876s, shell 5.450s) and race (root 10.292s, export 20.508s, shell 30.085s);
  hand cursor and code-combo colour regressions covered. Whole-link underline follow-up `d93f216`:
  all checks clean, all 16 packages ok in `go test` (root 0.755s, export 1.784s, shell 3.555s)
  and race (root 7.331s, export 14.659s, shell 23.514s); full-label underline spans tested.

## Mermaid full-screen split editing (2026-12-25 batch, issue #23)

Status: Done — merged on `main` at `72e9dee` (commits `c76c6a1`, `705889a`, `72e9dee`) and headlessly verified; real-window manual checks remain.

- [x] Full-screen viewer opens an equal left/right split: left pane edits the fenced block's complete Markdown source
      (fence lines, indentation, quote/list prefixes) as a second MyGo `editor.State` over the document's one
      `editor.Buffer` sharing undo/redo and IME; outside lines hidden with labelled whole-line replacements.
      Selections are clamped to the editable window; edge/empty-window line/copy/cut commands are guarded; the
      full-screen source context menu is limited to guarded Cut/Copy/Paste/Select All.
- [x] Right pane renders current Mermaid code live through the existing async loader on dedicated slot -1 with stale
      result rejection; loading keeps the last ready preview with `Rendering…`; syntax/render errors replace it with
      stable diagnostic cards; broken/renamed/open/empty fences show a stable unavailable card without source edits.
- [x] Right-pane Fit/measure uses the preview pane; zoom/pan/wheel/pinch/double-click/drag gestures preserved; viewer
      keyboard `+`/`Shift+=`/`-`/`0`/arrows act only while the preview viewport is focused (clicking focuses it);
      opening focuses source; Escape/Close/backdrop close and restore main focus; view ops leave source, main
      caret/selection and undo history untouched; closing retains edits and shared undo/redo.
- [x] Accessible source value/selection report only the visible window via a reflection bridge over pinned MyGo
      beta.14's `Access` callback (LineBoxes omitted; `TextForRange` full-buffer upstream limit documented).
- [x] Regression tests in `internal/shell/mermaid_fullscreen_test.go` and adapted existing tests (source fidelity incl.
      CRLF/mixed/missing final newline and CJK IME, shared undo/redo, close/reopen, stale previews, fence/error
      recovery, 4+ space/nested/quote containers, view-op immutability, keyboard/focus routing, hidden-tail and
      empty-window guards, guarded context menu, accessible value/selection); ADR 0024/0034 amendments,
      README/USER_MANUAL/TESTING/all-features and headless screenshots updated.
- Verified on `main` at `72e9dee`: `gofmt -l .` clean; `go build ./...`/`go vet ./...` exit 0; `go mod tidy -diff` no
  diff; `git diff --check` clean; `go test -count=1 ./...` all 16 packages ok (shell 3.619s, export 1.784s);
  `go test -race -count=1 ./...` all 16 packages ok (shell 25.124s, export 14.602s); screenshot test regenerated
  `docs/images/m5-mermaid-*.png` and split full-screen image inspected. Two independent verifier REJECT rounds
  (boundary/routing/container/accessibility and empty-window bypass) were fixed before final APPROVE.

## P0-3 / P1 delivery batch (2026-12-25, ADR 0042 amendment + ADRs 0044–0051)

Status: Done for implemented workstreams — merged on `main` at `a554d78` (+ root state-docs commit) and headlessly verified (17 packages, full race, perf/fuzz smoke); real-window manual checks remain. Deferred: incremental stateful parsing and general split view.

- [x] Docs drift + CI/governance (`ee7c69e`, `b74532e`, `06d170d`, `6ff9241`): README/all-features/USER_MANUAL/INSTALL/TESTING/ARCHITECTURE reconciled with source; `SECURITY.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, PR/issue templates; CI `go mod tidy -diff`, perf smoke, 10 s fuzz smoke, release vet/race; Makefile checks.
- [x] P0-3 Untitled draft crash recovery (ADR 0042 amendment; `f4855de`, `7aeab68`, `f603834`): `untitled-<16 hex>` sidecars, 1 MiB cap, name-collision checks, stale-sidecar cleanup (≤200 ms keeper tick), Save/Save As/Don't Save/Close/Revert/closeAll cleanup/migration.
- [x] Session/tab restore + Quick Open + tab strip (ADR 0044; `af8c320`, `52ee30e`, `fbf60fc`): restore file-backed tabs/active tab (`sessionTabs`/`sessionActive`, CLI wins), `Cmd/Ctrl+P` Quick Open (tabs + ≤200 workspace files), Ctrl+Tab/Ctrl+Shift+Tab, tab overflow/All Tabs/drag/Move Tab Left/Right, `Cmd/Ctrl+Shift+T` 20-entry reopen, Save As/rename extension and open-path guards.
- [x] Local rotating diagnostics log (ADR 0045; `5cde4bc`, `d7dc117`, `1c8796d`): `internal/diag`, `paper.log` + `.1` rotation (1 MiB, 0600/0700 best-effort, stderr mirror, panic flush, no document content), View > Open Log Folder / Copy Diagnostics.
- [x] Image upgrades (ADR 0046; `eb4e257` … `71c2decd`): local WebP + validated SVG, PDF WebP embedding, block/float native Image viewer, partial-batch rollback, Untitled Save As-first insertion, deterministic height test.
- [x] Standalone HTML export parity (ADR 0047; `ded671f` … `be3e74f`): safe raw HTML/CSS subset, static math/Mermaid SVG + fallbacks, strict SVG sanitizer, `ui/syntax` highlighting, `Options.Lang`, raw `<img align>`.
- [x] Settings modal + live theme/body font size (ADR 0048; `91041ad` … `2d8767e`): Appearance system/light/dark, fontSize 10–32 DIP, Zoom 0.5–3, sidebar switch, read-only workspace/session summary; active-cell-safe focus handling and 2×/3× layout.
- [x] File-tree upgrades (ADR 0049; `67c7f19` … `989c045`): workbench debounced watcher with polling fallback, row/panel context menus, guarded drag/Move to…, native `Shell.TrashItem` delete, open-tab/recovery/session/reopen retarget with Conflict/Deleted preservation.
- [x] Markdown extensions (ADR 0050 + ADR 0007 amendment; `78830c0` … `b01486f`): footnotes/alerts/front matter/TOC across parser/projection/editing/shell/export; unified export-order footnote numbering, nested child-fragment propagation, footnote-definition heading exclusion from outline/TOC/PDF bookmarks, unnumbered copy `*`.
- [x] Editor modes + Print (PDF Preview) fallback (ADR 0051 + ADR 0039 amendment; `729c08c` … `a554d78`): Typewriter `F9` with guards + wake resume, Focus `F8` editor-glyph dimming with marker-line candidates and source-order tie-breaking, background temp A4 PDF + system viewer fallback with cleanup/pruning and active-cell snapshot semantics.
- [ ] Stateful incremental parsing diffing (deferred; M3 item remains open).
- [ ] General split editor view (deferred; rationale recorded in ADR 0051).
- [ ] Manual real-window verification for the entire batch and existing matrix rows on Linux/macOS/Windows (rows marked NOT YET MANUALLY RUN in `docs/TESTING.md`).

## Interface language i18n (2026-12-25, ADR 0052)

Status: Done for implemented workstreams — English and Simplified Chinese (`zh-Hans`) headlessly verified (18 packages, full race); real-window language checks remain pending.

- [x] Pure-Go `internal/i18n` catalog (English keys + Simplified Chinese map, normalization/system preferred-language resolution, format-verb parity/catalog coverage tests); `settings.json` `language` (`system`/`en`/`zh-Hans`) and `shell.Preferences.Language`; Settings Language selector after Session.
- [x] Live switching: root menu/dialog/status/export/Quick Open and shell window/tab strip/sidebar/outline/status/Settings/file-tree/table/image-viewer/math/HTML/Mermaid/diagnostics localization; `DynamicOn` view/Settings/Quick Open rebuild; mount-generation cleanup guard; Settings/Quick Open focus restoration; localized untitled display names with stable internal keys; MyGo `SetLanguages`/`SetLocale`/`OnLocaleChanged` integration.
- [x] Regression tests: catalog coverage/dynamic keys/format verbs, Chinese shell/window/Settings/Quick Open tests, workbench persistence/menu/Quick Open/restart tests, Settings Language selector end-to-end.
- [x] Review fixes (#24/#25; `3036150`): same-App language remount flushes pending active-cell text and clears view state (reusable loaders stay alive) before rebuilding labels/blocks; stale status/table hints and prompt errors clear while prompt labels/workspace errors/image-viewer default alt re-localize live; status bar localizes Untitled names only for pathless tabs; Chinese alert labels use `%s（提醒）`, Caution=`小心`, Quick Open wording unified, Alert key pinned; regression tests added and independent verifier APPROVE.
- [ ] Manual real-window Chinese/English checks (native menus/dialogs/MyGo built-in labels, focus, IME/AT, restart) on Linux/macOS/Windows; row in `docs/TESTING.md`.
- [ ] Further languages or export document-content localization (not in current scope).

## Deferred — MyGo visual gap (owner-marked 2026-12-14, not blocking K2)

One remaining rendering difference needs a MyGo change, not an app-level workaround; the app-side
behavior and tests are already in place.

- **Soft-wrap quote indent.** MyGo 1.0's `wrapIndent` reads leading spaces of the displayed text;
  a replacement displays an object character, so wrapped quote rows start at the bar's column (or
  the line's left for an indented quote) and the border is painted only on the source line's first
  row. Fix: let `wrapIndent` account for replacement widths (or expose a wrap-indent API). Pinned
  by `TestSoftWrappedQuoteBorderPinsMyGoLimit`; ADR 0011/0022.
- Quote text color was resolved in kernel completion (ADR 0022) through the existing
  `TokenComment` token base in `faces.Tokens`; code lines are excluded from muting.

Revisit the wrap-indent gap when pinning a newer MyGo, taking a fork, or upstreaming it.

## Current execution rule

Only one milestone should be actively driven at a time. The canonical immediate task is recorded in `docs/PROJECT_STATE.md`. Do not infer progress from this roadmap's unchecked boxes alone; update it together with project state and the relevant Issue.
