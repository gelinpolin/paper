# Project State — Canonical Snapshot

> This file is the durable handoff point between sessions. Keep it concise, factual and current.
> Update it at the end of every meaningful work session.

## Identity

- Project: Native Source-First Markdown editor (working title TBD; binary `paper`)
- Product model: Typora-style Live Preview; Markdown source is the only authoritative document.
- UI platform: **MyGo Native UI, pinned `github.com/egoist/mygo v1.0.0-beta.12`** (1.0 engine).
- Parser: **MyGo `ui/markdown/parser`, wrapped by `internal/markdown`** (ADR 0003).
- Module path: `github.com/gelinpolin/paper` (confirmed 2026-12-13).
- Last verified: 2026-12-19, after fenced-code syntax highlighting was implemented on
  `feat/code-syntax-highlighting`, independently reviewed with requested documentation/coverage
  fixes addressed and final verifier approval (ADR 0021,
  `docs/issues/0007-code-syntax-highlighting.md`). `main`
  remains at `aa65726` (table interaction and M5a–M5c merged); M5d's real-window manual matrix
  remains. Full `go test ./...`, `go test -race ./...` and the 1 MB code benchmark were run.

## Current Status

- Overall phase: **M4 complete; M5 Mermaid preview merged through M5c; M5d real-window manual
  checks remain.** M1/M2, M3, M4, the interactive table branch and M5a–M5c are merged into
  `main`. Math remains deferred; the manual real-window matrix and a full-UI CI runner remain
  open.
- Active milestone: M5 — Mermaid preview (`internal/mermaid` Pele/goja renderer, native SVG block,
  async cache and stacked interaction), tracked as
  [#10](https://github.com/gelinpolin/paper/issues/10); M5d is the only open M5 slice.
- GitHub Issues: [#10](https://github.com/gelinpolin/paper/issues/10) (Mermaid M5d),
  [#11](https://github.com/gelinpolin/paper/issues/11) (interactive tables),
  [#12](https://github.com/gelinpolin/paper/issues/12) (modifier-key cell regression) and
  [#13](https://github.com/gelinpolin/paper/issues/13) (active cell raw Markdown) remain open in
  the tracker; their code is merged locally. No GitHub mutation was made by this session.
  #1, #2 and #9 are closed; every earlier issue is closed.
- Branches: `main` at `aa65726` contains `feat/table-interaction` (`05f1e5b`) and
  `feat/mermaid-preview` (`14de404`, including `feat/mermaid-core` `5f8be88`).
  `spike/mermaid-block` remains an unmerged spike branch. Active feature branch
  `feat/code-syntax-highlighting` (from `aa65726`, docs `227ae01`, feature `3b3cf69`) adds
  fenced-code syntax highlighting and awaits final review/merge. Local only: no push, PR or
  remote merge.
- Local Issue: `docs/issues/0007-code-syntax-highlighting.md` tracks syntax highlighting; it has
  not been created on GitHub. GitHub issues #10–#13 remain open in the tracker (no mutation).
- Working tree: clean on `feat/code-syntax-highlighting` after commits; `main` is unchanged.
  The built `paper` binary is ignored.
- Current work owner: none after this handoff; `docs/WORK_LOCK.md` is free. M5 worktrees remain
  on disk and were not modified after their commits.

## What exists

```text
main.go                      the window, one file from os.Args
internal/markdown/           MyGo parser → byte ranges, delimiters included; no MyGo type escapes
internal/projection/         pure Build(doc, selections, mode) → hidden ranges + heading lines
internal/document/           open/save/edit with per-line line endings; atomic save
internal/editing/            ToggleEmphasis, copy filter and table edit builders as one undo step
internal/mermaid/            Pele 1.13 in goja behind the backend-neutral Engine (ADR 0018)
internal/shell/              the only package importing ui/style/editor.View
internal/boundary/           a test that fails if that boundary is crossed
```

Verified by tests: span precision (fresh parse of every construct, CJK included), byte-exact
round-trip (LF, CRLF, CR, mixed, no final newline, CJK, emoji/ZWJ, combining marks), atomic save,
one-step undo with selection restoration, invisible-marker caret stepping, and span-by-span
reveal. `go build ./...`, `go vet ./...`, `go test ./...`, `gofmt -l .` are clean.

## Confirmed Decisions

1. Markdown source is the single source of truth (ADR 0001).
2. Typora-style Live Preview, not a canonical rich-text model (ADR 0001, `docs/PRODUCT.md`).
3. MyGo Native UI is the platform; M0 pins `v1.0.0-beta.12`, the product baseline waits for
   `v1.0.0` (ADR 0002 verification section).
4. Only the app shell may import `ui`, `style` or `editor.View`; `markdown`, `projection`,
   `document` and `editing` stay independent of the UI generation (ARCHITECTURE §3, enforced by
   `internal/boundary`).
5. Markdown parsing uses MyGo's source-preserving parser behind a local boundary; Goldmark is not
   a runtime dependency (ADR 0003).
6. Inline syntax reveals span by span; line and block reveal were implemented and rejected
   (ADR 0004). Inline faces come from a Markdown language's tokens fed by the projection
   (ADR 0005).
7. Canonical coordinate is the UTF-8 byte offset; the only other coordinate the app owns is the
   line index (ARCHITECTURE §4).
8. **Mermaid preview is derived and replaceable** (ADR 0018): fenced `mermaid` blocks render through
   `internal/mermaid` (Pele 1.13 in goja) to SVG drawn natively by MyGo; source is never rewritten;
   the shell sees only the backend-neutral `Engine` contract.

## Acceptance status for issue #1

| AC | Status |
|---|---|
| AC-1 build, pin, vet, gofmt | done |
| AC-2 parse → project, boundary kept | done (`internal/boundary` enforces it) |
| AC-3 span precision, CJK, incomplete input | done |
| AC-4 no second document model | done (`TestApplyRebuildsFromSource`, `TestRebuildIsIdentical`) |
| AC-5 byte-exact persistence, endings kept | done |
| AC-6 reveal decision recorded | done (ADR 0004 + `TestRevealModes`) |
| AC-7 caret/selection around hidden markers | done; the hidden-line sub-case cannot arise in M0 (no blocks) |
| AC-8 one undo step, selection restored | done |
| AC-9 CJK IME, manual | done — human check 2026-12-13, no dropped characters |
| AC-10 copy semantics recorded | done (ADR 0004, `TestCopyCarriesSourceMarkers`) |
| AC-11 scope guard | kept: no tables, images, blocks, settings or custom text editing |

## Acceptance status for issue #2 (M1a)

| AC | Status |
|---|---|
| AC-1 runs in source bytes | done (`TestRuns`, `TestRunsDoNotDependOnReveal`, `TestTokenEndSurvivesHiddenMarkers`) |
| AC-2 language + pure tokenizer | done (`TestTokenRuns`, `TestLineRuns`) |
| AC-3 bold/italic/code faces | done, screenshot `docs/images/m1a-faces.png` |
| AC-4 faces steady across reveal | done (`TestRunsDoNotDependOnReveal`) |
| AC-5 links | done — inline, titled, reference, autolink, mail and bare-URL links all open; definitions are hidden (ADR 0010) (`TestSection10LinksOpen`); the word-level definition highlight is off; Ctrl+hover fills the link and names it. Review also found and fixed a Cmd+C panic on a definition line (`TestCopyDefinitionLine`, `TestRenderedTextNeverPanics`) |
| AC-6 external change guard | done (table test in `internal/document`); `CanSave` refuses a changed file and never overwrites it |
| AC-7 status + reload | **scope reduced by the owner**: the Ctrl+Shift+R shortcut and the "Opening …" status were removed. The save-refusal status remains; the reload half of this AC is waived. |
| AC-8 regression | done: build, vet, gofmt, all tests clean; no new direct dependency |

## Fix for issue #9 (recovery keeper data race)

| Check | Status |
|---|---|
| race on `wrote`/`writtenVersion` | fixed with one mutex covering the state and the save/remove sequence (`TestKeeperDiscardRace`) |
| Discard vs in-flight write | fixed; `Discard` waits and no sidecar survives (`TestDiscardWaitsForInflightWrite`) |
| Stop lifecycle | fixed; safe before Start, repeated, concurrent, and waits for a write (`TestStopBeforeStart`, `TestStopWaitsForInflightWrite`, `TestConcurrentStops`) |
| keeper error path | `OnError` documented as keeper-goroutine; `main.go` marshals through `Window.Update` |
| regression | build, vet, gofmt, full suite and `go test -race ./...` clean; no new dependency |

Not verified by hand: the crash-recovery check (kill the app with unsaved edits, reopen) and the
real OS Ctrl+click path. Unit and integration tests cover the code paths. A normal close now saves
the edits instead of leaving a recovery copy; the owner's 2026-12-13 test found the old behavior
(reopen showed the cache while the file was unchanged) and `finish` is the fix.

## Markdown kernel K1 — block structure

Status: merged 2026-12-13 (`1f3cd79`); reviewed (Approve).

| Check | Status |
|---|---|
| block quotes | `Quote` nodes with exact `>` prefixes; hidden outside, revealed for the quote block; a continuous 4 DIP left border per nesting level (ADR 0011); all lines of one quote share the bar x, list-item continuations included |
| nested lists | unordered nesting keeps bullets; ordered numbers stay source; indentation preserved |
| task items | a real interactive 14×14 check box in a 20 DIP cell; clicking the cell toggles `[ ]`/`[x]` in the source as one undo step, `[X]` counts as checked; ordered tasks keep `1.` and replace only the box (ADR 0012) |
| setext headings | underline hidden/revealed, heading style kept; distinct from `---` rules |
| thematic breaks | `***`/`---`/`___` become a 17 DIP rule block; source hides/reveals |
| CRLF | `LineTextEnd` treats a trailing `\r` as line ending for setext, tasks, ATX closing hashes and definitions |
| overlap | whole-line markers win over contained bullet/task/quote markers (`- ***`, `- [ ] ***`, `> ***`) |
| corpus | `all-features.md` parses/projects; constructs found; markers in source; no overlap; bytes unchanged |
| regression | full suite and `go test -race ./...` clean; no new dependency; boundary holds |

Visual limits: quote text is not muted (`editor.Font` has no colour); a soft-wrapped quote line
paints its border on the source line's first row only, because MyGo 1.0's `wrapIndent` reads
leading spaces of the displayed text and a replacement displays an object character (pinned by
`TestSoftWrappedQuoteBorderPinsMyGoLimit`, ADR 0011). A column-0 quote's wrapped rows start at the
bar's column; an indented or list quote's wrapped rows start at the line's left, inside the
border. Lazy continuation lines, and a four-space line inside a list item whose `>` is literal
content, have no bar; a rule inside a quote has none either. A quote starting a task item is not
width-padded on its continuation lines (its bar is 20 DIPs off, the check-box cell's width). The
rule block is 17 DIP. A definition on a list item's first line
(`- [a]: /x`) is not detected; a fence/table as an item's first block loses that item's bullet/box
because the whole-line marker wins (documented behavior). ADR 0007/0010/0011/0012 record the
copy/reveal/definition and quote/task rules. Screenshots (headless `ui.Tester`):
`docs/images/markdown-kernel-k1.png` (pre-Typora K1, text bars and glyphs) and
`docs/images/typora-quote-task.png` (the border and real check boxes).

## Markdown kernel K2a — block images

Status: merged 2026-12-14 (`777d208`); reviewed (code approved; the review items were an ADR
addendum and a reproducible screenshot).

| Check | Status |
|---|---|
| image node | exact range, decoded alt, destination and title; no MyGo type escapes (`internal/markdown/image.go`) |
| block candidate | one-line paragraph with only one image, or one link wrapping only that image; leading spaces allowed; inline/multi-line/quote/list/heading/table images stay source |
| projection | hidden whole line plus `projection.Image`; line-granular reveal; source unchanged; no overlap with rules/tables/quotes/tasks |
| resolution | relative to the document directory; absolute paths; `data:` base64; local PNG/JPEG/GIF; missing/unreadable/remote/no-doc-path placeholders with alt; no network |
| loader | one worker off the UI thread, cache by resolved identity, one coalesced `Context.Post` refresh, failures cached; no frame reads/decodes; closed on window cleanup |
| render | centered `ui.Image` at bitmap size, max 640 DIPs, aspect preserved, 96 DIP placeholder, non-interactive so a click reveals the source line |
| tests | generated PNG/JPEG/data/missing/CJK, off-UI blocking decoder, decode-once cache, aspect/symmetry pixels, reveal/click-through, CRLF/last-line, screenshot |
| docs | ADR 0013, this snapshot, `docs/images/k2-image.png` |

Limits: an image title is not shown (the fixture's hover-title is K2b); a picture wider than a
narrow window is clipped, not re-fit; inline images mixed with text remain source; reference-style
images are promoted like inline ones; percent-encoded local paths are not decoded; the cache is
process-lifetime and keyed by destination (an overwritten file needs a restart); a linked image's
destination is recorded but clicking the picture does not open it; very large images decode at full
size. See ADR 0013.

## Markdown kernel K2b — inline HTML, comments, hard breaks, entities

Status: merged 2026-12-14 (`af43737`); reviewed (Request changes on autolink entities and the
source-only context, fixed; re-review Approve).

| Check | Status |
|---|---|
| inline HTML | tags hide/reveal and their text shows (`<kbd>Ctrl</kbd>` → `Ctrl`); `<img>/<br>/<hr>/<input>/media/script/style/textarea/title/svg` stay source |
| embedded context | a source-only element (`svg`, `picture`, `object`, `video`, …) keeps its whole subtree source; formatting after the matching close hides again |
| comments | inline and block comments are invisible; a block comment after a list/task/quote prefix keeps that marker; comments inside raw HTML blocks stay source |
| raw HTML blocks | `<div>`, `<details>/<summary>`, block `<img>` stay source; no centering or folding (explicit native-UI limit) |
| hard breaks | two trailing spaces or `\` hide the marker, reveal at the caret, keep the source newline; soft breaks untouched; CRLF/CR/EOF |
| entities | parser-decoded text shows (`&amp;` → `&`), source reveals at the caret; autolink labels stay raw (`&amp;` is not decoded into the URL); escaped and line-ending entities stay source |
| projection/copy | spans/line reveal, no overlaps with images/quotes/tasks/rules; rendered copy filters the markers, source copy unchanged |
| tests/docs | table and corpus tests, `ui.Tester` layout, screenshot `docs/images/k2b-html.png`, ADR 0014 |

Limits: `<mark>` has no highlight and `<sup>/<sub>` sit on the baseline; raw `<div align=center>`
is not centered and `<details>` does not fold; HTML `<img>` stays source (Markdown images are the
only image path); inline `<br>/<hr>/<input>/media` stay source; optional-end HTML elements may keep
the source-only context longer than expected; entities in table cells stay source at rest; a
comment on a list/quote line copies with the marker joined in rendered copy. See ADR 0014.

## M2 — outline and find/replace

Status: merged 2026-12-14 (`1f47b3d`); reviewed (three rounds: label masking, bare links,
hide-focus; final Approve).

| Check | Status |
|---|---|
| outline | 220 DIP sidebar, ATX/setext/CJK headings, level indentation, empty note; hidden by default; status switch + Cmd+Shift+O |
| labels | derived from the parsed heading nodes: marker ranges masked, image Alt, entities decoded, bare URLs/emails kept; empty fallback `(empty heading)`; no source writes |
| navigation | click scrolls the heading to the top, highlights it, keeps the caret/selection/buffer/modified state, focuses the editor; keyboard browsing keeps the sidebar focused; hide returns the keyboard |
| update | one reactive frame after typing/add/remove/setext↔ATX/level/CJK; line-keyed selection |
| find/replace | editor's built-in Cmd+F/Cmd+Alt+F (Ctrl+H fallback); query/matches, one replace, Replace All, one undo, Escape closes/refocuses |
| tests/docs | outline/find/layout/narrow/keyboard/platform tests; screenshot `docs/images/m2-outline.png`; ADR 0015 |

Limits: repeat-clicking the already-selected row after a manual scroll does not scroll again
(MyGo's equal-signal guard); rows are keyed by line, so structural edits can move the remembered
choice; visibility is session-only; rows are visually indented but flat for assistive technology;
hiding while the find bar is open focuses the editor (the next keys edit the document); at very
narrow widths the filename/Ln/Col elide to zero and only the switch remains. See ADR 0015.

## M3 — correctness, fuzz and performance

Status: merged 2026-12-14 (`524b889`); reviewed (Approve; the reviewer independently reproduced the
five fixes and the projection digests).

| Check | Status |
|---|---|
| fuzz/property | `FuzzParse`/`FuzzProjection` plus seed tests and `testdata` crashers; source, ranges, lines, replacement order/non-overlap, descriptors, all reveal modes |
| corpus/seeds | `all-features.md`, rules/setext/fences/tables/quotes/tasks/images/HTML/comments/hard breaks/entities/links/autolinks/CJK/CRLF/CR/NUL/invalid UTF-8/unclosed |
| bugs fixed | setext/ATX classification, empty-quote End, lone-CR line model, lone-CR definition line ending, quadratic definitions and projection runs |
| performance | 1 MB Parse 42.8 ms / 86.6 MB / 128,938 allocs; Build 9.25 ms / 15.6 MB / 219 allocs; roughly 14–22× parse and 10–13× build faster than the base |
| large document | deterministic 1 MB parse+project invariant test, no wall-clock assertion |
| incremental | measured and **deferred** (ADR 0016); full parse stays until cache/version-guard work |
| docs | ADR 0016 with method, numbers, bugs, limits and revisit conditions |

Limits: fuzz caps 512 KB parse / 64 KB projection (1 MB covered once); fuzz checks paper invariants,
not CommonMark conformance (MyGo owns the grammar); the generator is synthetic; Parse still
allocates ~86 MB per 1 MB document; multi-line reference definitions hide only their first line;
nested empty quotes can leave the outer bar in span mode; benchmark numbers are machine-specific.

## M4 — advanced audit, clipboard, accessibility, recovery, CI

Status: merged 2026-12-14 (`afa70fa`, `64ad9f8`); reviewed (M4 audit Approve; clipboard fixes
Request changes on the coalescing proof/table endings, then Approve).

| Check | Status |
|---|---|
| cache/async | no projection/layout cache; the image loader caches by resolved path/data digest and its coalesced post refreshes the latest source; held-decode moved/deleted/destination-changed and one-refresh tests |
| rich clipboard | whole table copies as TSV (header/body, tabs, rows, CRLF/CR, empty/CJK cells, prefix excluded); partial selection keeps source; Cmd+Shift+C byte-exact; block image keeps Markdown syntax |
| accessibility | outline tree named "Outline", rows carry levels 1–6; task names include their text and state; image alt; find bar fields/buttons; tests |
| recovery fault | keeper write/clear failures, store failure, corrupt/stale copy, removed-file clean-exit refusal; no sleeps/permission tricks |
| CI/manual | `.github/workflows/ci.yml` pure-package matrix (Ubuntu/macOS/Windows, Linux race); `docs/TESTING.md` full UI matrix and commands |
| docs | ADR 0017 (no cache, image async, clipboard/a11y/recovery, remaining M4) |

Limits: math and Mermaid stay source (no native renderer; ADR 0017); raw HTML blocks, image title
and narrow-window clipping remain as ADR 0013/0014; the app's copy uses the LF buffer snapshot, so
CRLF/CR file copy is LF-normalized; task names repeat for identical text/state; the shell/UI suite
is manual because a headless CI runner is not a desktop; the real Ctrl+click, IME, OS clipboard,
crash recovery and accessibility checks remain human.

## Acceptance status for issue #3 (M1b)

| AC | Status |
|---|---|
| AC-1 drawn bullet, task item untouched | done (`TestBullets`, `TestBulletTextReachesEditor`) |
| AC-2 ordered markers untouched | done (`TestMarkers` ordered case, `TestBullets`) |
| AC-3 reveal | done (`TestBulletReveals`) |
| AC-4 buffer unchanged by a shorter text | done (projection never edits; `TestApplyRebuildsFromSource`) |
| AC-5 regression | done: build, vet, gofmt, full suite |
| AC-6 screenshot | done, `docs/images/m1b-lists.png` |

## Acceptance status for issue #5 (M1d)

| AC | Status |
|---|---|
| AC-1 store | done — `TestStoreRoundTrip`: atomic write, file 0600, directory 0700, read back |
| AC-2 stamp | done — `TestMatches` (changed size and a removed file both stop matching) |
| AC-3 keeper | done — `TestKeeperWritesAndClears`: writes after the quiet period, clears when saved |
| AC-4 restore | done — `TestRestore`: matching copy loads as an unsaved edit, stale copy is refused |
| AC-5 save discards | done — `App.Save` calls the keeper's `Discard` |
| AC-6 file untouched | done — `TestKeeperWritesAndClears` asserts the .md bytes stay as they were |
| AC-7 regression | done: full suite, boundary test holds (`recovery` imports only `editor`) |
| clean exit | done — `finish` saves unsaved edits on a normal close and drops the copy; a crash keeps it (`TestFinishSavesAndDiscardsOnCleanExit`, `TestFinishKeepsCopyWhenSaveIsRefused`) |

## M2b — tables (issue #8)

| Check | Status |
|---|---|
| table recorded with rows, header, aligns | done (`TestTableNode`) |
| whole block hidden, grid returned | done (`TestTableHidesAndReveals`) |
| one block per table, buffer unchanged | done (`TestTableRendersAsBlock`) |
| height matches the drawn rows | measured 89 DIP at a 92 estimate after dropping the cells' `Width(0)` |
| screenshot | `docs/images/m2b-table.png` |

## Table interaction (owner request, 2026-12-15)

Status: implemented on `feat/table-interaction`; ADR 0019, active-cell editor in ADR 0020 (issue #13).

| Check | Status |
|---|---|
| click a cell edits it in place | done; block stays installed, grid not replaced by source (`TestTableClickKeepsGridAndEditsOneCell`, `TestTableAtDocumentStartGridAndTypingEntersCell`) |
| cell source sync | embedded cell editor writes its text to the cell's UTF-8 byte range through `document.Replace`; `|` escaped as `\|`, line breaks as `<br>`; tested CJK and pipe (`TestTableCellSanitizesPipeAndCJK`) |
| inline rendering | inactive cells use `RichText` spans from the same inline projection (bold/italic/code/entity text), so formatting stays after leaving a cell; the active cell is an embedded MyGo editor with that projection, hiding markers and styling runs (`TestTableRendersInlineMarkdownInInactiveCells`, `TestCellSpansRenderInlineStyles`, `TestActiveCellShowsInlineProjection`, ADR 0020) |
| keyboard | Tab/Shift+Tab; Tab on last cell adds a row; Enter goes down / adds a row at the end; Shift+Enter inserts `<br>`; Cmd/Ctrl+Enter adds a row; Cmd/Ctrl+Shift+Backspace deletes a row; Escape returns to the editor; Cmd/Ctrl+Z and Shift+Cmd/Ctrl+Z use the buffer and resync the field |
| toolbar / menu | toolbar above table: Add row, Add column, Delete row, Delete column; right-click via editor context menu: insert row above/below, column left/right, delete row/column/table, alignment submenu; alignment rewrites only the delimiter row and renders via `TextAlign` |
| boundary / keyboard entry | table boundary caret keeps the grid; typing at a rendered boundary opens the cell; Up/Down from the adjacent line enters the first/last row; a selection strictly inside still reveals source |
| modifier keys / focus | Shift/Ctrl (and their modified keys) stay in the focused cell; only Escape, a pointer press, switching cells, or an editor key event after focus escaped leave it (`TestTableModifierKeysStayInCell`, `TestTableFocusLeavesToOutlineEndsCell`, issue #12) |
| shortcuts / paste / save | Cmd/Ctrl+B edits the cell, not the hidden editor selection; pasted line breaks become `<br>`; Save flushes the field first; platform Edit commands and cell-menu Cut/Copy/Paste/Select All sync immediately (`TestTableBoldShortcutEditsCellNotEditor`, `TestTablePasteNewlinesBecomeBreaks`, `TestTablePlatformEditCommandsSyncCell`, `TestSaveFlushesActiveCell`) |
| menus / spelling | active-cell pointer menu acts on the cell; a press outside ends the cell with document focus and the document menu, keeping an other-cell hover target; untouched `\|`/`\\|` runs, alternate `<br>` spellings and code-span bytes survive edits (`TestTableActiveCellContextMenuActsOnCell`, `TestTableRightClickOutsideActiveCellUsesDocumentMenu`, `TestTableRightClickAnotherCellKeepsTableMenu`, `TestCellSourceSpellingRoundTrip`, `TestActiveCellKeepsSourceSpelling`) |
| end boundary / stale menus | typing at a table end without a trailing newline edits the last cell; an old hover no longer offers table commands on plain text after table deletion (`TestTableEndBoundaryTypingUsesLastCell`, `TestTableStaleHoverDoesNotOfferTableMenuOnText`) |
| source edits | multiple edits in one `Buffer.Transact`; generated rows preserve header prefix/outer pipes; deleting a table takes its trailing blank separator |
| tests | editing, markdown, projection and shell tests as listed above; `go test ./... -count=1`, `-race`; screenshot `docs/images/table-interaction.png` (active cell shows bold + code rendered) |
| limits | cell-local projection parses a cell in isolation (document reference definitions are not resolved while editing); the main editor menu is a local mirror of pinned MyGo's default menu for active-cell dispatch; no drag reorder/resize, multi-cell selection deletion, or inner table scrolling; toolbar is always visible (no hover-only handles) |

## M2a — fenced code blocks (issue #7)

| Check | Status |
|---|---|
| fenced block node with language and inner range | done (`TestCodeBlockNode`) |
| both fences hidden, code lines named | done (`TestCodeBlockFences`) |
| code in a monospace face, buffer unchanged | done (`TestFencedCodeBlock`) |
| reveal when the caret is inside | done |
| indented code untouched, no Markdown inside a fence | done |
| screenshot | `docs/images/m2a-code-block.png` |

## Code syntax highlighting (ADR 0021, docs/issues/0007)

Status: implemented on `feat/code-syntax-highlighting`; independent verifier review requested
changes, which were addressed, then approved; merge remains. GitHub Issue not created.

| Check | Status |
|---|---|
| Node.CodeLines source offsets without copying code bytes | done (`TestCodeLinesOffsets`, `TestCodeLinesPaddedTabFallback`) |
| shell tokenizes known fence languages via MyGo syntax; aliases/case/info first word | done (`TestCodeTokenKinds`, `TestCodeHighlightLanguageChoice`) |
| container prefixes, CJK/emoji byte offsets, blank-line override | done (`TestCodeHighlightContainersAndCJK`, `TestCodeHighlightBlankLineOverride`) |
| multi-line tokenizer state, open fences, separate blocks | done (`TestCodeHighlightMultiLineState`, `TestCodeHighlightOpenFence`) |
| malformed UTF-8, NULs, long lines, bad language bytes | done (`TestCodeHighlightMalformedInput`) |
| CRLF/CR normalized snapshot with exact bytes kept | done (`TestCodeHighlightNormalizedLineEndings`, `TestCodeSyntaxHighlightKeepsExactBytes`) |
| theme-colored render, language edit/undo, reveal colors | done (`TestCodeSyntaxHighlightRendersColors`, `TestCodeSyntaxHighlightFollowsEditAndUndo`, `TestCodeSyntaxHighlightVisibleWhileRevealed`) |
| unknown/empty/Mermaid/indented/padded-tab stay plain | done (`TestCodeHighlightLanguageChoice`, `TestCodeHighlightPaddedTabStaysPlain`) |
| fixture corpus and fence lines stay uncolored | done (`TestCodeHighlightCorpus`) |
| screenshot / benchmark | `docs/images/code-syntax-highlighting.png`; `BenchmarkCodeLineTokens1MB`: 26.5 ms, 13.87 MB, 68,393 allocs per 1 MB Go code (Ryzen 5 5600) |

Limits: tokenization runs synchronously in `Apply` (including caret/selection `Apply`) with no
persistent cache; unknown/indented/padded-tab blocks stay monospace plain; Mermaid keeps its
preview; token colors are MyGo's default editor-theme `TokenKind` colors only (no custom
themes/backgrounds or languages outside MyGo's `ui/syntax`); manual real-window light/dark
visual check remains optional.

## M1e — copy filter (ADR 0007)

| Check | Status |
|---|---|
| Cmd+C copies rendered text | done (`TestCopyFiltered`): `**bold**` → `bold` |
| Partial selection keeps syntax | done (`TestCopyPartialConstruct`): `**bo` |
| Cmd+Shift+C copies source | done (`TestCopyFiltered`) |
| Menu Copy follows | done through the `InputCommand` path (same function) |
| Cut unchanged | source in M1, recorded in ADR 0007 |

Not verified by hand: the launch wiring (`startRecovery` in `main.go`) — it needs a real crash or a
manually planted copy; unit tests cover the store, the keeper and restore.

## Acceptance status for issue #4 (M1c)

| AC | Status |
|---|---|
| AC-1 item query | done (`markdown.ItemAt`, `TestItemAt`) |
| AC-2 Enter continues | done by the **editor** (ADR 0006): `TestEditorContinuesLists` runs `editor.Newline` through the app — bullets, `1.`/`2)` increment, CJK, nesting |
| AC-3 empty item ends the list | done by the editor; covered in `TestEditorContinuesLists` |
| AC-4 Enter untouched elsewhere | no interception at all: every Enter goes to the editor |
| AC-5 Tab/Shift+Tab | done (`TestIndentItem`, `TestTabIndentsAndOutdents`); never below the margin |
| AC-6 one undo step | done (`TestContinuationIsOneUndoStep`, `TestListCommandIsOneUndoStep`) |
| AC-7 regression / IME | suite, build, vet, gofmt clean; IME is safe by construction — nothing of ours sees a composition key |

## Next Action

The table-interaction and Mermaid preview branches are merged into local `main`;
`feat/code-syntax-highlighting` is implemented and awaiting final review/merge. Issues #10–#13
await owner review/closure on GitHub (no push or GitHub mutation was done). Next steps:

- Review and merge `feat/code-syntax-highlighting` into `main` (owner approval), then optionally
  run a real-window light/dark visual check of code colors; GitHub Issue for code highlighting
  still needs owner approval if it should be created.
- Run the M5d real-window checks on Linux, macOS and Windows: Mermaid CJK/IME inside the revealed
  block, dark/light theme legibility, tall-diagram clamp and narrow-window letterboxing, real
  pointer/click-shield and scroll behavior, Mermaid copy/paste, and the screen-reader names;
  also check CJK IME inside an active table cell. Record results in `docs/TESTING.md` or an
  issue comment. These cannot be verified headlessly here.
- Once M5d is recorded, update/close #10–#13 as appropriate (requires owner approval).
- Optional cleanup: remove merged worktrees/branches and the `/tmp/paper-*` pruned entries;
  keep `spike/mermaid-block` unless its notes are archived.
- Later: Math remains deferred (ADR 0017); an optional full-UI CI runner with a display/GL stack;
  re-check MyGo `v1.0.0` before any bump.

## Blockers / Unknowns

- **CJK IME is verified by a human only.** No automated test can drive a system IME; the
  editor's own composition behaviour is covered upstream (`TestCodeEditorComposition`).
  Composition inside an active table cell and a revealed Mermaid block remains part of the M5d
  manual matrix.
- **Reload has no UI shortcut.** The owner asked for Ctrl+Shift+R to be removed, together with the
  "Opening …" status after Ctrl+click. An external change plus local edits therefore has no in-app
  resolution; the buffer and the .md are left alone. Revisit if a conflict dialog is wanted.
- **A clean exit saves; a crash recovers.** `finish` writes unsaved edits when the window closes
  normally and then drops the recovery copy. If the save is refused because the file changed
  underneath, the copy stays for the next launch. There is no close prompt yet.
- **Beta pin**: `v1.0.0-beta.12` is a beta with near-daily releases; the shell boundary keeps a
  bump to `v1.0.0` cheap. Re-check for the final release before any MyGo bump.
- **Recovery keeper follow-ups** (non-blocking): `Stop` from inside `OnError` self-deadlocks and is
  only documented as forbidden; `internal/boundary` does not include `recovery`; quiet/maxWait have
  no direct test.
- **Deferred MyGo visual gaps** (owner-marked 2026-12-14, not blocking K2): (1) a soft-wrapped
  quote line paints the border only on the source line's first row, because MyGo's `wrapIndent`
  ignores replacement widths; (2) quote text cannot be muted `#777`, because `editor.Font` /
  `LineStyle` carry no color. Both need a MyGo change/fork; see ROADMAP "Deferred" and ADR 0011;
  pinned by `TestSoftWrappedQuoteBorderPinsMyGoLimit`.
- **Markdown kernel K1 limits** (non-blocking): lazy lines and rules inside quotes have no bar; a
  four-space `>` line inside a list item is literal content; a quote in a task item has no
  continuation pad; a definition on a list item's first line is not detected; an item whose first
  block is a fence/table loses its bullet/box to the whole-line marker.
- **K2a image limits** (non-blocking): no title tooltip; narrow windows clip a wide picture instead
  of re-fitting; inline images mixed with text and images in quotes/lists/headings/tables stay
  source; reference-style images are promoted; percent-encoded paths are not decoded; the cache is
  process-lifetime/destination-keyed; a linked picture does not open its link; full-size decode.
- **K2b HTML limits** (non-blocking): no `<mark>` background or sup/sub baseline; raw HTML blocks
  (`div`, `details`, HTML `img`) stay source, so no centering/folding/HTML images; inline
  `br`/`hr`/`input`/media stay source; optional-end elements can extend the source-only context;
  table-cell entities stay source at rest; rendered copy of a prefixed comment can join lines.
- **M2 outline limits** (non-blocking): repeat-click within one showing does not scroll; line-keyed
  selection after structural edits; session-only visibility; flat accessibility rows; hiding while
  the find bar is open moves focus to the editor; very narrow widths elide the status texts.
- **M3 parser/performance limits** (non-blocking): Parse allocates ~86 MB per 1 MB; incremental
  parsing is deferred until the cache/version guard; multi-line reference definitions hide only
  their first line; nested empty quotes can leave the outer bar in span mode; fuzz is not a
  conformance oracle; benchmarks are machine-specific.
- **Table interaction limits** (ADR 0019/0020): a cell's inline projection parses it in
  isolation, so document-level reference definitions are not resolved while editing that cell;
  no drag reorder/resize, multi-cell selection deletion, or inner scrolling; the toolbar is
  always visible rather than hover-only; a main-editor selection strictly inside a table still
  reveals source as the direct-editing fallback.
- **Code syntax highlighting limits** (ADR 0021): languages come from MyGo `ui/syntax`
  (case-insensitive names/aliases); unknown, empty, Mermaid, indented and padded-tab blocks stay
  plain monospace. Tokenization runs synchronously in `Apply` (~26.5 ms / 13.87 MB / 68,393
  allocs for a 1 MB Go block on Ryzen 5 5600) with no persistent cache or incremental reuse, so
  caret/selection Apply and large code blocks pay it again. Colors are MyGo's default editor
  theme token colors; no code block background or custom theme.
- **M5 Mermaid limits** (ADR 0018): a fence whose closing fence is the file's last byte with no
  trailing newline stays source-only; no zoom/pan/full-screen or clickable nodes; wide diagrams
  letterbox in narrow windows and tall diagrams clamp to 55% of the viewport; the renderer cache
  is process-lifetime (64 entries / 32 MiB, current-frame entries pinned); Pele's Mermaid 12.1.0
  target is not pixel-identical to Mermaid.js; closing the window cancels in-flight renders
  without joining them.
- **M4 advanced limits** (by design/deferred): math stays source; raw HTML blocks source;
  LF-normalized copy for CRLF/CR files; duplicate task names for identical text/state; the UI suite
  and real-window/clipboard/IME/crash checks are manual; no full-UI CI runner.

## Last Session Handoff

See `docs/HANDOFF.md`.
