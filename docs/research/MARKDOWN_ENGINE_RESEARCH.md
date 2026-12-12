# Markdown Engine Research

- Audited at: 2026-12-12 (Asia/Shanghai)
- Versions inspected:
  - **MyGo `ui/markdown/parser`** — same module as the editor candidate. Inspected in v0.11.1
    (`…/mygo@v0.11.1/ui/markdown/parser`, 8,175 lines of Go including tests, stdlib-only imports)
    and confirmed **byte-identical in v1.0.0-beta.12** (`diff -rq` on the package: no
    differences), so the pinning decision below does not change it.
  - **Goldmark v1.8.7** (`/home/nikki/go/pkg/mod/github.com/yuin/goldmark@v1.8.7`)
  - **Cindermark 0.3.0** (Rust) — docs.rs/crates.io, design reference only
  - **CodeMirror 6 / Lezer, Silkdown** — design reference only
- Repo state: no `go.mod`, no parser dependency yet.

## 1. Summary

The repository assumed Goldmark would be the parser candidate and that source positions might
be insufficient. The audit changes that: **MyGo already ships a source-preserving, incremental,
CommonMark + GFM parser with byte offsets and explicit open/incomplete blocks**, in the same
module version as the editor, with no third-party imports. It is a better fit than Goldmark for
a source-first editor, and it removes the coordinate conversion problem entirely.

Recommendation: wrap `github.com/egoist/mygo/ui/markdown/parser` behind our own `markdown`
boundary (ADR 0003). Goldmark stays a **conformance oracle for tests only**, not a runtime
dependency.

## 2. Comparison

| Project | Language | Full parse | Incremental | Source ranges | Source fidelity | License | Intended use here |
|---|---|---|---|---|---|---|---|
| MyGo `ui/markdown/parser` | Go | yes (`Parse`, `Document.Set`) | **yes** (`Document.Edit`, `Document.Append`) | byte offsets on every block **and inline, markers included** | high: raw ranges kept, decoded text alongside; `Open` marks incomplete constructs | MIT | **production parser** |
| Goldmark | Go | yes | **no** | block `Lines()` segments; inline `ast.Text.Segment`; **no delimiter ranges** | medium: delimiters unrecoverable; some nodes carry decoded `Value` only | MIT | conformance oracle in tests |
| Cindermark | Rust | yes | yes (`incremental_update`) | byte + UTF-16 + line per block; inline spans UTF-16 | medium: payloads are owned strings, only raw HTML/Mermaid claim exact source | MIT | design reference only; no FFI |
| CodeMirror 6 / Lezer | TypeScript | yes | yes | UTF-16 offsets | high (Lezer nodes per delimiter) | MIT | concept reference only |

## 3. MyGo parser — evidence

### 3.1 API (`go doc github.com/egoist/mygo/ui/markdown/parser`)

- `Parse(src)` / `New(ext)` / `(*Document).Set(src)`
- `(*Document).Edit(from, to int, text string)` — *"Parsing restarts at the top-level block
  before the change and goes on until a top-level block starts where one started before it,
  from which the blocks parsed before are kept."* (`document.go:513`)
- `(*Document).Append(text)` — for streaming/incomplete input
- `(*Document).Block(i)`, `Children(i)`, `Inlines(i)`, `Line(i,k)`, `LineCount(i)`, `Lines(i)`,
  `Len()`, `HTML()`, `Footnote(label)`
- `Block{Kind, Parent, Next, Start, End, Open, Level, Ordered, Number, Marker, Tight, Task,
  Fenced, Header, Alert, Align}` (`block.go`)
- `Inline{Kind, Text, Dest, Title, Start, End, Next, Auto, Display, Pending}` (`inline.go:56`)
- `Extensions`: `ExtTables`, `ExtAlerts`, … and `GFM`, `Default` presets

`Parent`/`Next` are indices into a flat document-order slice, so walking the tree needs no
pointers and no allocation, and subtrees can be skipped with `Next`.

### 3.2 Positions and fidelity (probe run this session)

Input (byte offsets shown by the probe):

```markdown
# Hello *world* &amp; \*x\*

- [ ] task

**b** and `c` [l](u) ![i](p.png)

| a | b |
|---|---|
| 1 | 2 |

```go
x
```

unclosed **bold
```

Parsed with `parser.Parse(src)`; selected output (line comments below are this report's
annotations, not program output):

```
blk  1 heading      [  0, 27] open=false level=1  "# Hello *world* &amp; \\*x\\*"
      inl text       [  2,  8] text="Hello "
      inl emphasis   [  8, 15] text=""            # includes the * delimiters
      inl text       [  9, 14] text="world"
      inl text       [ 15, 27] text=" & *x*"      # decoded, range still the raw bytes
blk  2 list         [ 29, 39] marker="-"
blk  3 item         [ 29, 39] marker="-" task=Unchecked
blk  5 paragraph    [ 41, 73]
      inl strong     [ 41, 46]                    # **b**
      inl code       [ 51, 54] text="c"           # `c`
      inl link       [ 55, 61] dest="u"           # [l](u)
      inl image      [ 62, 73] dest="p.png"
blk  6 table        [ 75,102]
blk  7 table row    [ 75, 82] header=true
blk  8 table cell   [ 77, 78] "a"
blk 13 code block   [106,117] fenced=true          # includes the ``` fences
blk 14 paragraph    [119,134] open=true            # incomplete: "unclosed **bold"
```

This is exactly the shape a projection layer needs:

1. **Every construct has a byte span that includes its delimiters** — `emphasis[8,15]`,
   `strong[41,46]`, `code[51,54]`, `link[55,61]`, `heading[0,27]`. Hiding `# `, `**`, `` ` ``
   or a link destination is a direct subtraction of ranges; no re-scanning of the source.
2. **`Text` is decoded while `Start/End` point at raw bytes** — `&amp;` and `\*` show as `&`
   and `*` in `Text`, but the range still covers the source spelling. Rendering and source
   fidelity are decoupled.
3. **`Open` marks an incomplete construct** — the trailing `unclosed **bold` is an open
   paragraph, not an error. This is the "malformed while typing" behaviour the product requires.
4. **`Pending` marks a link/image whose destination is still being typed** — the UI can show it
   as text until it is complete.
5. **Tables carry rows, cells, `Header` and `Align`** with exact spans; task items carry `Task`.

### 3.3 Conformance and incremental tests

The package ships `testdata/commonmark.json` (CommonMark **0.31.2** examples) and
`testdata/gfm.json`, plus `TestCommonMark` / `TestGFM` (`spec_test.go`), which fail on any
mismatch. Incremental behaviour is covered by `TestEditsMatchWhole`, `TestEditWorkScalesWithTail`,
`TestParserReviewRandomEdit`, `TestParserReviewEditStaleRestartPanics`, `TestAppendMatchesWhole`
and related tests.

**Executed in this session:** `go test github.com/egoist/mygo/ui/markdown/parser` →
`ok … 5.626s`.

### 3.4 Cost and coupling

- Imports are **stdlib only** (`html`, `iter`, `slices`, `strconv`, `strings`, `unicode`,
  `unicode/utf8`, `unsafe`) — no `ui`, no `mygo` import at all.
- It still lives under `mygo/ui/…`, so our `markdown` package must not leak its types upward,
  and a future swap (Goldmark, a fork, an own CST) must stay possible. That is the ADR.

## 4. Goldmark — evidence and gaps

Probe on the same fixture (`goldmark.New().Parser().Parse(text.NewReader(src))`):

```
Heading   at=0 lines=[2,27]="Hello *world* &amp; \\*x\\*"  level=1
Text      at=2 seg=[2,8]="Hello "
Emphasis  at=8 level=1
Text      at=9 seg=[9,14]="world"
List      at=29 lines=<empty>
ListItem  at=29 lines=<empty>
TextBlock at=31 lines=[31,39]="[ ] task"
Emphasis  at=41 level=2
Text      at=43 seg=[43,44]="b"
CodeSpan  at=51            # no range of its own
Link      at=55 dest="u"   # brackets/destination positions not exposed
FencedCodeBlock at=75 lines=[81,83]="x\n"   # content only, fence excluded
Heading   at=88 lines=[88,94]="Setext" level=1
```

Source-fidelity gaps:

1. **Delimiters are not represented.** `Emphasis` has `Level` only (`ast/inline.go`,
   `type Emphasis`); `*` vs `_` and the exact run length must be recovered by reading source at
   `Pos()` and guessing the end from the last child. `CodeSpan` has no span at all.
2. **`List`/`ListItem` have empty `Lines()`** — ranges must be derived from descendants.
3. **`ast.String` carries `Value []byte` and no `Segment`** — any node that resolves an entity
   or escape to a decoded value loses its source range (`ast/inline.go`, `type String`).
   In this fixture the raw spelling survived in `ast.Text`, but the API permits nodes where it
   does not.
4. **`Link.Destination`/`Title` are decoded; reference links resolve to a definition elsewhere**,
   so the written destination cannot be located from the AST.
5. **No task list, no alerts, no table cells in core** — those come from extensions with their
   own node types and the same range problem.
6. **No incremental parsing and no "open block" state** — every keystroke is a full parse and
   incomplete constructs are simply reclassified as text.

Goldmark remains excellent for **what it is for**: a mature CommonMark/GFM implementation to
compare structure against in tests. It is not the editing parser.

## 5. Cindermark — design reference (secondary research)

Provenance: researched by a delegated sub-agent against cited primary sources (crates.io,
docs.rs rendered source). Not re-fetched in this session; claims below retain their labels.

- VERIFIED: Rust crate, MIT, latest **0.3.0** (2026-09-09), low adoption; the declared GitHub
  repository returns 404, so only Rustdoc and the crate-hosted README were available.
- VERIFIED: flat, sorted block list `Document{blocks, line_count}`; `BlockNode` carries
  `byte_start/byte_end`, `utf16_*` and `line_*`; `InlineSpan` carries marker-inclusive and
  content ranges in UTF-16 only.
- VERIFIED incremental strategy (`incremental.rs`): binary search the dirty block range, expand
  **±1 block**, align the reparse slice to line boundaries, parse the substring standalone, then
  shift absolute coordinates. Full reparse when the dirty region touches code/math/raw-HTML/
  table blocks or when fence/math/HTML markers appear near the edit.
- VERIFIED: no node IDs; identity is positional. `u32` coordinates require `safe_add_delta`
  guards throughout, aborting to a full parse on overflow.
- Transferable lessons: (a) flat sorted spans keyed by byte range; (b) unconditional ±1 block
  expansion for boundary reclassification; (c) cheap conservative full-parse gates around opaque
  constructs; (d) line-aligned substring reparse; (e) no UTF-16 duplication when the host
  language and UI both use bytes; (f) expose the dirty range as the UI contract.
- Not transferable: UTF-16 coordinate mirroring, the UniFFI surface, and positional identity
  without IDs (we need stable identity only if projections cache per node).

The MyGo parser already implements (a)–(e) in Go, with the added advantage that its
`Document.Edit` restart rule is defined in terms of top-level block boundaries.

## 6. CodeMirror 6 / Silkdown — design reference (secondary research)

Provenance: delegated research against codemirror.net docs and the `@codemirror/state`,
`@codemirror/view` and Silkdown sources; URLs are recorded in the research notes. Key points for
our design, none of which we adopt as code:

- **Immutable state + transactions + change sets**, with positions expressed in the *original*
  document and a `mapPos(pos, assoc, mode)` mapper. We have the equivalent: `Snapshot` +
  `Buffer.Version` + `Change{OldStart,OldEnd,NewStart,NewEnd}` + `Replacements()` returning
  ranges as moved by edits.
- **Decorations**: `mark`, `widget`, `replace`, `line`, with `block: true` widgets drawn between
  lines. MyGo's `Replacement` ≈ inline `replace`/`widget`, `Block` ≈ block widget,
  `LineStyle`/`LineBackground` ≈ line decoration.
- **Atomic ranges** are a *facet the editor consults on each motion path*, and even upstream has
  gaps: programmatic selection can enter an atomic range, and containment is strict-interior.
  MyGo's equivalent is built into the editor itself (carets step over a replacement as one
  character; an empty one costs no step), which is a stronger guarantee than CM6's opt-in facet.
- **Reveal algorithm** (Silkdown): skip the hiding decoration when the selection overlaps or is
  adjacent to the *parent* range (whole emphasis/link/heading), emit it otherwise; recompute on
  doc, viewport **or selection** change. Reveal granularity is an explicit product choice —
  Silkdown documents Obsidian = line, Typora = block.
- **IME**: CM6 composes in the `contenteditable` surface and Silkdown *freezes decoration
  rebuilds while composing* to avoid dropped characters; its own docs warn that synthetic
  composition events in browser automation do not exercise this guard. Our equivalent risk is
  real and must be tested with a real IME (§8 of the MyGo audit).
- **Do not port**: UTF-16 offsets, the name `RangeMapping` (no such public type), or the
  assumption that atomicity is free.

## 7. Answers to the template's questions

### Source fidelity

- *Exact delimiters*: MyGo inline spans include them; Goldmark does not expose them.
- *Whitespace and line endings*: the buffer preserves line endings per line; parser spans are
  byte ranges, so indentation and trailing spaces stay in the source, not in the tree.
- *Reference links and definitions*: MyGo has a `reference.go` and a `Footnote` lookup;
  Goldmark resolves destinations, losing where they were written.
- *Malformed/incomplete while typing*: MyGo marks blocks `Open` and links `Pending`; Goldmark
  has no such concept.
- *CST/trivia side table needed?* For the M0 subset, **no**: spans + decoded `Text` are enough.
  For M2 tables/images, blocks provide the stand-in; for source rewriting (e.g. reordering
  table columns) a later ADR may still need delimiter-level tokens, which the span pairs
  already give.

### Incremental parsing

- *Minimal dirty region*: the change itself (`Change` from the buffer / `Edit(from,to,text)`).
- *Boundary expansion*: at minimum, the enclosing or adjacent top-level block; the parser
  handles this internally by restarting at the top-level block before the change.
- *Safe full-parse fallback*: `Document.Set(src)` (or a fresh `Parse`) on any uncertainty.
- *Node identity after edits*: indices are **not** stable; ranges are. Cache by range and
  version, never by index across edits — or re-parse and rebuild.
- *Stale asynchronous results*: compare `Snapshot.Version()`; discard anything older.

## 8. Recommendation and smallest experiment

1. `markdown/` package owns the parser: it accepts the buffer's snapshot text (a `string` or
   `Snapshot`, depending on the boundary chosen in M0), returns its own node types with byte
   spans, and hides the MyGo parser types behind an interface (ADR 0003). It must not import
   `ui`/`style`, so a MyGo 1.x bump cannot reach it.
2. M0 uses the parser for headings, emphasis/strong, code spans, links and bullet lists only;
   tables, images and code blocks stay plain source until M2.
3. No new module dependency. Goldmark is **not** added; if differential testing is wanted later,
   it belongs in a separate tool/test module with an explicit decision.
4. Smallest experiment: the M0 Live Preview spike (`docs/issues/0001-m0-live-preview-spike.md`),
   whose exit criterion is byte-exact round-trip plus correct caret/IME behaviour over hidden
   markers — not parser completeness.
