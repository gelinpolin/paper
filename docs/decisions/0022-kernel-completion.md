# ADR 0022: Kernel Completion — Safe Block Splitting, Cached Highlighting and Derived-State Polish

- Status: Accepted 2026-12-19 for `feat/kernel-completion` (`docs/issues/0008-kernel-completion.md`);
  independent verifier review returned Request changes, all findings were addressed and the
  branch was merged into local `main`. Real-window manual visual checks remain unverified.
  Amended 2026-12-26: emoji shortcode insertion and replacement are one `Buffer.Transact` undo
  step (one undo restores the buffer before the typed chunk; previously two steps).
- Date: 2026-12-19
- Related: ADR 0001 (source is authoritative), ADR 0003 (parser boundary), ADR 0005 (tokens/faces),
  ADR 0010 (hidden definitions), ADR 0011 (block quote reveal, amended here), ADR 0013 (block
  images, amended here), ADR 0014 (inline HTML/comments/marks, amended here), ADR 0015 (outline,
  amended here), ADR 0016 (performance/limits, amended here), ADR 0017 (M4 audit), ADR 0021
  (code syntax highlighting, extended here), `docs/issues/0007-code-syntax-highlighting.md`.

## Context

After syntax highlighting merged into `main`, the documented Markdown kernel still had a set of
usability gaps and deferred polish items: tokenization re-ran on every `Apply`, internal links
with heading fragments did not scroll, emoji shortcodes stayed literal, Cmd/Ctrl+Enter did not
split blocks, block images lost overwritten/titled/percent-encoded/container cases, multi-line and
list-nested definitions were incomplete, quote text was not muted, `<mark>` had no highlight, and
table cells did not resolve document references while editing or drawing. A local issue
(`docs/issues/0008-kernel-completion.md`) bounded this work; no GitHub Issue was created.

Every change must stay within the source-first model: source bytes are the only authoritative
state, and caches/anchors/projections/draw helpers are derived and disposable. UI commands may
only produce source edits through the existing buffer and undo/redo.

## Decision

1. **Bounded derived code-token cache.** `internal/shell/highlight.go` adds a per-`App`
   `codeTokenCache` on the UI thread. A key is a SHA-256 of the language, each content line's
   hidden container-prefix length and its source bytes, written with explicit lengths so it is
   self-delimiting; source offsets are excluded so moved unchanged blocks reuse tokens. The cache
   is bounded to 64 entries and 32 MiB estimated tokens/slices with least-recently-used eviction;
   a single block larger than the whole budget is not cached rather than flushing everything.
   Token slices returned to `faces.Tokens` remain derived state and are never mutated. Unknown,
   empty, Mermaid, indented and padded-tab blocks stay unhighlighted as before.
2. **Source-first block splitting with structural safety.** `internal/editing/split.go`
   (`SplitBlock`) returns source edits plus a selection for Cmd/Ctrl+Enter on an empty selection.
   It never inserts inside a structural marker: a caret inside list/task/ATX/quote prefixes,
   closing hashes, setext underline or hidden lines is refused. Paragraph, quote, list/task,
   ordered list, ATX heading and fenced code splits repeat their structural prefixes; ordered
   markers advance; heading markers and quote/list containers are combined (`> - # `). Setext
   headings are handled by duplicating the underline only as a separator between two valid
   headings, or opening a paragraph after the block at the title/underline end; the underline is
   never cut. An unclosed fence is first closed with its own fence length in the container's
   continuation indentation, then a new paragraph line is opened. Paragraphs after code blocks
   inside quotes/lists repeat the fence container prefix. The shell consumes refused
   Cmd/Ctrl+Enter events so the editor's default newline cannot modify the source either.
3. **Emoji shortcodes are source edits.** Typing a closing colon after a known GitHub-style
   shortcode in ordinary prose produces the Unicode emoji through the buffer; the typed text and
   replacement are grouped in one `Buffer.Transact`, so a single undo restores the buffer before
   the typed chunk.
   Code spans and fenced code blocks stay literal using strict containment of the caret in code
   ranges, so carets immediately before/after inline code or before a fence still convert.
4. **Heading anchors are derived navigation.** `Doc.AnchorLine` resolves a fragment against
   heading labels (case-insensitive, percent-decoded, GitHub-style lowercase slug with duplicate
   suffixes). Slug allocation uses a used-slug map so collisions with explicit suffixed headings
   (`Doc`, `Doc-1`, `Doc`) advance correctly. The shell opens `#fragment` links by scrolling
   the editor to the heading line; repeat clicks on an already-selected outline row post a direct
   `ScrollTo`, bypassing MyGo's equal-signal skip.
5. **Block image polish remains derived from a source node.** Local destinations are percent
   decoded; decoding uses `ui.DecodeBitmapScaled(data, 4096)` and source headers are bounded to
   16384 pixels per side / 64 Mi pixels with a placeholder on refusal. Images are fitted to the
   current editor width (not only 640 DIPs) while a table cell is active the width effect is
   deferred so focus is not stolen. A link wrapping only an image is interactive and opens its
   destination; non-linked images are not given a pointer cursor; image titles are exposed as
   native tooltips. Local images reload when their file stamp (existence, size, mtime UnixNano)
   changes, guarded by a generation so a stale async read cannot overwrite a newer result; a
   deleted/recreated or overwritten file recreates the block image. An image alone in a quote,
   list or task item paragraph is now a block candidate. A title/alt/block image's stale comment
   was corrected. The cache still keys by existence/size/mtime: a same-size rewrite preserving
   mtime intentionally keeps the cached bitmap, and `statFile` runs on the UI thread per Apply;
   both are documented limits rather than hidden behavior.
6. **Definitions, tables, marks and faces stay derived.**
   - `internal/markdown/definition.go` scans complete multi-line definitions (destination/title
     on later lines, quote prefixes stripped) and detects list-item definitions even when the
     parser gave the item only a covering marker, using a source-scanned item content start.
     `DefinitionsText` extracts all definition lines including list/quote-nested ones for
     synthetic cell parses; the shell caches `defsText` once per parse so drawing cells does not
     rebuild it per cell.
   - `Doc.MarkRanges` records each `<mark>` opening's block bounds and never pairs across block
     boundaries, clearing stale stack entries instead. The shell paints mark backgrounds through
     `editor.TextBackgrounds`, combining them with the Cmd+hover link background.
   - Quote plain text is drawn in the muted comment face through `faces.Tokens`' base
     `TokenComment` kind, preserving bold/italic/code tokens; code lines (fenced and indented,
     including an open fence's content lines) are excluded from quote muting. Code blocks get a
     `LineBackgrounds` surface fill via `editor.State.LineBackgrounds`, excluding Mermaid rows.
   - Table cell projection resolves document reference definitions through the cached
     `DefinitionsText`; quote copy keeps a prefixed block comment's newline; nested empty quote
     ranges extend through descendants.
7. **No second document model, no new dependency, no MyGo fork.** All changes stay in
   `internal/markdown`, `internal/editing`, `internal/projection` and `internal/shell`;
   parser dependencies remain behind the markdown boundary, and all caches are process/session
   derived state discarded on rebuild.

## Alternatives considered

- **Re-tokenize on every Apply (status quo ADR 0021)** — rejected for large code blocks because
  selection/caret changes would pay the full ~26 ms/MB cost; the bounded content-hash cache keeps
  immediate correctness while reusing unchanged blocks.
- **Cache code blocks by line number** — rejected: edits elsewhere move blocks and line-keyed
  caches would miss or return stale offsets.
- **Detect image content changes by hashing files on every Apply** — rejected: adds UI-thread
  reads and CPU cost per frame; size+mtime stamp plus generation guard covers normal editor/save
  flows, with the same-size/same-mtime limitation documented.
- **Split marker-bearing lines by inserting blank lines at the caret** — rejected: it corrupts
  headings, setext underlines, marker runs and open fences; prefix-aware structural edits or
  refusal are safer.
- **Give quote text color via line styles or a custom token** — rejected: MyGo's line style has
  no color; reusing the existing base `TokenComment` through `faces.Tokens` needs no fork or
  new API. Soft-wrap quote border remains a MyGo limitation.

## Consequences

- All new state is rebuildable: deleting caches, anchors, marks, backgrounds or projections and
  re-running `Apply` produces the same rendering; source bytes are unchanged by projection,
  scroll, anchor navigation, image loading or resizing.
- Cmd/Ctrl+Enter is source-safe on every documented structural case, including setext headings,
  container headings and unclosed fences; refused positions are no-ops.
- Code highlighting now has bounded memory and near-zero cost for unchanged blocks on selection
  changes, at the cost of SHA-256 key construction over code content per Apply and occasional
  rebuilds when code/prefix/language changes.
- Image loading responds to overwritten files and narrow windows, but a same-size rewrite that
  preserves mtime stays cached until mtime/size changes or restart; `statFile` syscalls remain
  per local image per Apply.
- Remaining platform limits (not regressions): soft-wrapped quote border only first row; raw
  HTML blocks/details/HTML images stay source; `<sup>/<sub>` baseline; table drag/reorder/resize,
  multi-cell selection and inner scroll; M3 incremental parse deferred; M5d real-window manual
  matrix still open.

## Review fixes (2026-12-19)

Independent verifier reviewed `main..feat/kernel-completion` and returned Request changes;
all findings were addressed:

- **Critical** Cmd/Ctrl+Enter corruption of Setext headings and structural markers: rewrote
  `SplitBlock`/context logic; added refusal and setext/heading/container regression tests.
- **Major** open fence could not open a paragraph after itself: open blocks now append a closing
  fence (container continuation prefix) before the paragraph line; tests at opening fence, content
  end and EOF; shell tests type into the new paragraph.
- **Major** emoji conversion at code boundaries: strict code containment plus boundary shell
  tests before/after code spans and before fences.
- **Minor** quote muting missed indented/open-fence code; `MarkRanges` cross-block pairing;
  `DefinitionsText` omitted list-nested definitions; slug collision handling; container-prefix
  drops for heading/code paragraph insertion; image cache comments/cursor pointer; per-cell
  `DefinitionsText`; dead emoji helpers. Each fixed with regression tests (quote/mark/definition/
  anchor/cache/split/emoji/image/table resize).
- **Review test gaps** addressed: setext/marker splits, open fences, heading containers, emoji
  boundaries, quote code lines, cross-block marks, list definitions, slug collision, code cache
  byte/LRU/over-budget tests, active-cell resize, same-size same-mtime image cache boundary.
- **Reviewed and documented, not fixed**: UI-thread `statFile` per image per Apply and
  same-size+same-mtime image cache behavior (ADR consequence above).

## Verification

Commands run on the final branch before merge (all passed): `gofmt -l .`, `go build ./...`,
`go vet ./...`, `go mod tidy -diff`, `go test -count=1 ./...` (10 packages),
`go test -race -count=1 ./internal/markdown ./internal/projection ./internal/shell
./internal/editing ./internal/document`, `git diff --check`. Benchmarks on AMD Ryzen 5 5600 (`-benchtime=3x`): `BenchmarkCodeLineTokens1MB` =
23.97 ms/op, 13,871,029 B/op, 68,396 allocs/op; `BenchmarkCodeTokenCacheReuse1MB` =
2.78 ms/op, 1,646,602 B/op, 2 allocs/op. The gated screenshot test passes and updates
`docs/images/code-syntax-highlighting.png`; no real-window manual checks were performed in this
session.
