# ADR 0016: Fuzz and Property Tests, Measured Performance, and the Incremental-Parsing Decision

- Status: Accepted for M3 (correctness/fuzz and benchmarking)
- Date: 2026-12-14
- Related: ADR 0001 (source is authoritative), ADR 0003 (parser boundary),
  ADR 0004 (span reveal), ROADMAP M3

## Context

M3 starts with correctness evidence and a performance baseline before any
incremental parsing or caching work. Two questions had no measured answer:

1. Does `internal/markdown` keep its range contract on inputs nobody wrote by
   hand — invalid UTF-8, NUL, lone CR, unclosed constructs, huge source?
2. What does the app's full-parse-and-project per `Apply` cost, and would
   MyGo's incremental `parser.Document.Edit` pay for itself now?

The app still parses the whole source and builds the whole projection on every
`Apply` (`internal/shell`). `markdown`/`projection` must stay independent of
`ui`/`style`/`editor.View` (ARCHITECTURE §3); MyGo's parser owns CommonMark
conformance, so these tests are a supplement to it, not a conformance suite.

## Decision

### 1. Fuzz and property tests

Two fuzz targets, both also run as ordinary seed tests under `go test ./...`:

- `FuzzParse` in `internal/markdown`: `Parse` never panics; `Doc.Src()` equals
  the input byte for byte; every node's `Start/End` is in `[0,len]` with
  `Start <= End`; `Line` is the line of `Start`; `BlockStart/BlockEnd` are
  valid; every marker is a valid source range; a non-whole-line node's markers
  are inside the node; a heading level is 1..6; a code block's inner range, a
  task's box and an image's link range are valid. Markers of whole-line
  constructs (rule, fence, definition) and headings may cover bytes just
  outside the node's own range: their marker is the line ending, the setext
  underline or the ATX closing run, and the node's range is its content. That
  is the contract the projection relies on, and it is stated in the test.
- `FuzzProjection` in `internal/projection`: `Build` never panics in any of
  its three modes; replacements are ordered and non-overlapping; quote bars,
  task boxes and image descriptors are valid, non-overlapping ranges; a task
  box is `[ ]`/`[x]`/`[X]`; an image descriptor covers exactly its line; a
  bullet's replacement starts at a bullet byte; headings, runs, code spans,
  tables and rules are in range; the source is unchanged. Selections are:
  none, a caret at every line start and text end (sampled above 64 lines),
  forward and backward pseudo-random ranges, and each caret alone. Random
  ranges are derived from the input's hash, so a failure reproduces without
  the fuzzer.

`internal/markdowntest` holds the shared seed table (headings, setext, rules,
fences, tables, quotes, tasks, images, inline HTML/comments, hard breaks,
entities, links/autolinks/definitions, CJK, emoji, CRLF, lone CR, NUL, invalid
UTF-8, unclosed constructs), the deterministic document generator, and the
benchmark sizes. Both seed tests also read the repository's `all-features.md`.
`FuzzParse` accepts up to 512 KB; `FuzzProjection` up to 64 KB, because it
projects many selections per input. The 1 MB case is one deterministic test,
not a fuzz iteration.

Run:

```bash
go test ./...                                              # seeds as tests
go test ./internal/markdown -run '^$' -fuzz=FuzzParse -fuzztime=30s
go test ./internal/projection -run '^$' -fuzz=FuzzProjection -fuzztime=30s
```

Go writes a failing input under `internal/<pkg>/testdata/fuzz/`; the two files
there now are the regressions from this work and run with `go test`.

### 2. Bugs found and fixed

Fuzzing and the 1 MB test found five real defects, all in paper code:

| Finding | Smallest repro | Fix | Regression test |
|---|---|---|---|
| `heading()` sliced backwards (`restStart > LineTextEnd`) when a setext heading's text starts with `#` | `"#\xe4\n\xb8\r-"` | classify ATX from the line's own shape (`#`×1–6 then space/tab/EOL), not from the first byte or `Block.End` (`atxOpening`) | `TestParseSetextHeadingStartingWithHash`, `TestSetextHeadingKeepsALiteralHash` |
| An empty quote's node could end before its own prefix (`">"` is `Start == End == 0` with a marker at `0..1`), so a caret at the end did not reveal it | `">"` | `quoteMarkers` extends the node to cover each marker | `TestEmptyQuoteCoversItsMarkers`, `TestEmptyQuoteRevealsAtTheEnd` |
| The line index split only on `\n`, but CommonMark and MyGo's parser treat a lone `\r` as a line ending; a quote's marker landed on the wrong line | `">\r\r>0"` | `lineStarts` handles LF, CRLF and lone CR | `TestLoneCRIsALineEnding` |
| `definitions()` asked every leaf block about every definition-looking line: O(lines × blocks) | 1 MB parse | mark the lines blocks cover once (`coveredLines`) | existing definition tests + `TestDefinitionCannotInterruptParagraph`, `TestDefinitionAfterTable` |
| `resolveRuns` scanned every run per boundary (O(runs²)); `ItemAt` scanned every item per quote (O(quotes × items)) | 1 MB projection | sweep with an active set, preserving the original tie-break; binary-search items | `TestResolveRunsMatchesReference` (oracle + 5,000 random run sets), existing item tests |

The panic is reachable in the app: a file with invalid UTF-8 can be opened and
is parsed on every `Apply`. The performance faults are data-size dependent and
invisible at the sizes the previous tests used.

### 3. Benchmarks and the measured model

The generator cycles realistic blocks (heading + paragraph with CJK, entity and
hard break; lists/tasks; quote + reference definition; fences; table; block
image + rule), deterministically, so a number is reproducible. Measured sizes:
1,149 B, 102,557 B, 1,048,599 B. Parse and Build are measured separately;
`Apply` is approximately their sum plus the outline.

Machine: AMD Ryzen 5 5600, Linux amd64, Go 1.27.4, `GOMAXPROCS=12`. Median of
three `-count=3` runs; no wall-clock assertion exists in any test.

```bash
go test ./internal/markdown -run '^$' -bench 'BenchmarkParse|BenchmarkMyGoParseAndEdit' -benchmem -count=3
go test ./internal/projection -run '^$' -bench BenchmarkProjectionBuild -benchmem -count=3
```

| Op | 1 KB | 100 KB | 1 MB |
|---|---:|---:|---:|
| `markdown.Parse` | 50.4 µs, 110 KB, 196 allocs | 5.31 ms, 7.8 MB, 13,055 allocs | 42.8 ms, 86.6 MB, 128,938 allocs |
| `projection.Build` | 5.35 µs, 8.9 KB, 43 allocs | 0.89 ms, 1.15 MB, 138 allocs | 9.25 ms, 15.6 MB, 219 allocs |
| estimated `Apply` | ~55 µs | ~6.2 ms | ~52 ms |

Before the two performance fixes the developer's run reported 14.3 ms / 960 ms
for Parse at 100 KB / 1 MB and 2.06 ms / 120 ms for Build; an independent
re-measure on base `8adeb1a` saw 10.9 ms / 608–625 ms for Parse and a similar
Build figure. The exact ratio is machine/run dependent; the stable claim is
that the 1 MB document is now roughly 14–22× faster to parse and ~10–13× faster
to project, and both are linear in size (Parse ~24 MB/s, Build ~115 MB/s).

### 4. Incremental parsing is deferred, not integrated

`BenchmarkMyGoParseAndEdit` measures MyGo's parser alone: a full parse with all
inlines, and one insert + one delete in the middle of an already parsed
document. The edit figure is for a pair, so a keystroke is half of it.

| Parser only | 1 KB | 100 KB | 1 MB |
|---|---:|---:|---:|
| full parse | 32.6 µs | 2.21 ms | 16.9 ms |
| incremental edit, per keystroke | ~6.2 µs | ~251 µs | ~2.39 ms |

Incremental parsing would remove most of the parser's share, but that share is
only ~17 of the ~52 ms `Apply` costs at 1 MB. Paper would still rebuild its
`Doc` node list (42.8 − 16.9 ≈ 26 ms) and run the projection (~9 ms), because
`Doc` has no per-block node cache and no offset shifting. The shell also only
hands `Apply` a source snapshot (`document.Src()`); edit offsets would have to
be plumbed from the buffer or diffed, and a stateful parser needs the same
source-version guard that M3's cache-invalidation item is meant to add.

**Decision: keep the full parse per `Apply` for now.** Integrating it today
would save at most ~30% at 1 MB while adding a stateful `Doc`, edit plumbing and
stale-result risk. Revisit after the projection/layout cache invalidation and
version guard land, when the parser becomes the obvious remaining cost; the
benchmark and its 1 MB baseline are in place for that comparison.

## Consequences

- No new dependency; `markdown` and `projection` still import no UI package.
- `internal/markdowntest` is test support only; production does not import it.
- The seed tests keep running the awkward constructs and the corpus on every
  `go test`; the fuzz targets add mutation coverage without becoming a
  conformance authority.
- `Parse` allocates ~86 MB per 1 MB document. That is a follow-up target after
  caching; it is not part of this decision.

## Known limits

- Fuzzing is a supplement: it checks paper's invariants, not CommonMark
  conformance. MyGo's parser owns the grammar.
- A fuzz run proves nothing exhaustively. The invariant check is the contract;
  the fuzzer is a search.
- The generator is synthetic. The real `all-features.md` is a seed in both
  targets, but a construct that only appears in some other document is not
  guaranteed to be exercised.
- Fuzz input size is capped per target (512 KB / 64 KB); larger inputs are
  covered once by `TestLargeDocumentInvariants` (1 MB, no timing assertion).
- Benchmark numbers are machine-specific and must be re-measured before any
  performance claim; they are not an acceptance threshold.
- `Apply` also computes the outline and converts the projection for the
  editor; the estimated `Apply` row excludes those.
- In block-reveal mode an empty quote still uses the parser's empty block range
  for reveal; the shipped mode is span reveal (ADR 0004), where the fixed node
  range applies.
- Nested empty quotes (`">>"`, `"> >"`) may leave the outer bar visible in span
  mode: each empty quote's range was extended only to its own marker, not to a
  descendant's. This is not a regression from the pre-M3 behavior; extending
  inherited ranges is a follow-up.
- A multi-line reference definition (`[a]: /u` with an indented title line, or
  the destination on the next line) is consumed by MyGo, but `definitions()`
  hides only the first line in the pre-existing cases; the link still
  resolves. This is a known follow-up, not part of M3's performance fix.

## Amendment (ADR 0022, 2026-12-19)

- Multi-line reference definitions (destination/title continuations and quote prefixes) now hide
  their complete range, and `DefinitionsText` extracts them including list/quote-nested
  definitions; table cells use a per-parse cached `defsText`. The multi-line definition limit
  above is resolved.
- Nested empty quotes extend their ranges through descendants (ADR 0011 amendment); the
  nested-empty-quote limit above is resolved.
- The shell now adds a bounded per-App code-token LRU cache (64 entries / 32 MiB, keyed by
  language + line prefixes + content hash; over-budget single blocks not cached), so selection/
  caret Apply reuses unchanged blocks instead of re-tokenizing (ADR 0022). Full parse per Apply
  and incremental parsing stay deferred; Parse allocation (~86 MB per 1 MB) remains a follow-up.

## Amendment (ADR 0023, 2026-12-19)

The shell now caches the normalized source snapshot by buffer version
(`Document.SrcVersion`) and reuses the parsed `Doc` plus derived outline/definitions/quote
lines/mark ranges/code tokens for unchanged source; selection/caret `Apply` therefore skips
parsing, while any edit conservatively falls back to a full parse. `BenchmarkEnsureParsedUnchanged1MB`
measures ~360 ns/op and 0 allocs on an unchanged 1 MB source. Stateful incremental parser
diffing remains deferred; Parse allocations/incremental parse limits above are otherwise
unchanged.
