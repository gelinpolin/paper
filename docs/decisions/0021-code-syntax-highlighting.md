# ADR 0021: Fenced Code Syntax Highlighting Through MyGo's Token Pipeline

- Status: Accepted 2026-12-19; implemented on `feat/code-syntax-highlighting` (docs `227ae01`,
  feature `3b3cf69`); independent verifier review approved; merged into local `main` via
  `feat/kernel-completion` (ADR 0022).
- Date: 2026-12-19
- Related: ADR 0001 (source is authoritative), ADR 0005 (inline faces/tokens),
  ADR 0018 (Mermaid preview), `docs/issues/0007-code-syntax-highlighting.md`,
  PRODUCT.md Later Scope "Code syntax highlighting", `all-features.md` code section.

## Context

Fenced code blocks are already hidden-fence monospace blocks (issue #7), but no token colors
are emitted. The product specification lists code syntax highlighting as later scope, and the
`all-features.md` fixture expects comments, strings, numbers, keywords, types, functions and
HTML tags/attributes to be colored, while unknown languages stay plain.

The pinned MyGo `v1.0.0-beta.12` already provides:

- `ui/syntax` line tokenizers for the languages the fixture names (Go, Rust, Python,
  JavaScript/TypeScript, JSON, TOML, YAML, Shell, SQL, CSS, HTML/XML, ...), found by
  case-insensitive name/extension/alias through `editor.LanguageNamed(name)`;
- `Tokenizer.Tokenize(line, state, tokens)` with state carried across lines and byte-offset
  token ends;
- `editor.TokenKind` constants and a light/dark GitHub-style palette in
  `editor.DefaultTheme`, which the editor uses automatically when `State.Theme` is nil.

No dependency is needed for this feature. The app's existing `faces` highlighter already feeds
`editor.Token` lists to the editor for inline Markdown runs.

## Decision

1. **Keep Markdown parsing independent of highlighting.** `internal/markdown` remains the only
   package importing MyGo's Markdown parser. For each fenced code block it records
   `Node.CodeLines []int`: the source byte offset where each content line's code text begins,
   from the parser's own line segments (container prefixes and fence indentation already
   stripped). Only per-line offsets are stored, not duplicate code bytes. If a line's parser
   text cannot be mapped back to the source slice exactly (for example a padded tab case), the
   block is left unhighlighted rather than risking misaligned colors.
2. **Tokenization stays in the app shell.** A new `internal/shell/highlight.go` adapter maps
   each fenced code block's `Lang` through `editor.LanguageNamed`; unknown, empty, indented
   and Mermaid languages produce no override (plain monospace as today). Mermaid is skipped
   explicitly rather than relying on MyGo's language table lacking a Mermaid entry. For each recognized
   block it tokenizes content lines from the first line in order, carrying the tokenizer state
   across lines. Token ends are shifted by the hidden container prefix (the difference between
   the recorded content offset and the line start) so they are source-line byte offsets like
   the existing projection runs. Every line's token list covers 0..line-end contiguously, with
   `TokenText` for the hidden prefix and plain gaps.
3. **Reuse the existing faces pipeline.** `App.Apply` derives per-line code tokens alongside
   `lineRuns` from the same parse; `faces.Tokens` returns the code tokens for a code content
   line when present, clamping their ends to the line text the editor asks about, and otherwise
   falls back to the inline run tokens. Fence lines and
   Mermaid diagram lines are not code-token overrides. The code line's monospace `LineStyle`
   stays as before. Tokens are painted by the editor's default theme, so light/dark colors
   follow the window appearance with no app-level palette.
4. **Source-first invariants.** Highlighting is pure derived state from the authoritative
   buffer; no source bytes are rewritten, fence hide/reveal, selection stepping, undo/redo,
   save/reload and copy semantics are unchanged. Code tokens are discarded and recomputed on
   each `Apply`, so edits, language changes and undo are always current; stale state cannot
   survive because it is derived from the current buffer.

## Alternatives considered

- **Call MyGo's built-in Markdown highlighter for the whole document** — rejected: the document
  is not source code; its inline reveal projection and CJK/container behavior are app-specific,
  and the app already owns token mapping (ADR 0005).
- **Add a third-party highlighter dependency (Chroma, etc.)** — rejected: violates minimal
  dependencies and duplicates the pinned platform's own `ui/syntax`; its theme colors would
  also diverge from the editor palette.
- **Parse code block lines ad hoc in the shell** — rejected: container prefix stripping is the
  Markdown parser's concern; duplicating it risks mismatches for quotes/lists/tabs. Recording
  parser offsets in `internal/markdown` keeps the boundary clean.
- **Copy stripped code text into every Node** — rejected: large code blocks would be duplicated
  on every parse; only offsets are stored and the source slice is read on demand.
- **Custom syntax colors or a background box** — out of scope for this ADR; MyGo's default theme
  tokens already color the fixture's token families. A code block background would need a
  separate layout/style decision.

## Consequences

- Recognized fenced code blocks show syntax colors in light and dark themes; symbols align with
  source text inside quotes/lists because prefixes stay in the source offsets.
- Unknown/missing/Mermaid language blocks remain plain monospace; unsupported syntax degrades to
  plain text. No new module dependency; boundary tests keep `markdown` parser-only and
  `projection` UI-free.
- Tokenization is synchronous in `Apply` for all recognized code blocks (no background worker),
  proportional to total code content in the document. This keeps highlighting immediate and
  deterministic. Measured on AMD Ryzen 5 5600 (6 cores): `BenchmarkCodeLineTokens1MB`
  (`go test ./internal/shell -run '^$' -bench BenchmarkCodeLineTokens1MB -benchmem -benchtime=3x`)
  = 26.5 ms/op, 13,870,581 B/op, 68,393 allocs/op for ~1 MB of Go code in one fence. The parse of
  that code-only fixture measured ~6.9 ms (M3's 1 MB typical-document Parse is ~42.8 ms, ADR 0016).
  Because caret/selection changes run `Apply` too, large code blocks are re-tokenized on those
  frames; ordinary code blocks are proportionally cheaper. No persistent cache or incremental
  reuse is introduced; revisit if large-code editing latency becomes a problem. The tokenizer's
  per-line text comes from the source slice; MyGo owns the language grammars and their
  fidelity/limits.
- Token colors are limited to MyGo's `TokenKind` palette and the default editor theme (no
  per-user customization or code block background in this slice).
- A line or block whose parser lines cannot be mapped exactly to source offsets (tab padding)
  stays plain monospace instead of risking shifted token colors.

## Review fixes (2026-12-19)

Independent reviewer found no blocking code defect; requested documentation/performance records
and raised minor hardening/test gaps, all addressed:

- `faces.Tokens` clamps cached/derived code token ends to the requested line text and fills any
  remaining tail with `TokenText`, matching `tokenRuns`' safety.
- Mermaid source lines are explicitly excluded from code tokens so a future MyGo language
  registration cannot color diagram source.
- The unreachable blank-line nil branch was removed; `make` already yields the required non-nil
  empty slice.
- Added tests for the padded-tab fallback, CRLF/CR normalized snapshots at the shell layer,
  malformed bytes/NUL/long lines, open fences, TypeScript/alias tokens, reveal-time colors,
  corpus plain fences, and `BenchmarkCodeLineTokens1MB`.

## Verification plan

- `internal/markdown` unit tests for `CodeLines`: plain, quote, nested quote, list-indented
  and quote+list fences, blank lines, open fences, CJK offsets, fence lines excluded.
- `internal/shell` internal tests for token kinds: Go/Rust/Python/JS/TS/JSON/TOML/YAML/Shell/
  SQL/CSS/HTML/XML representative tokens, aliases and case, unknown/empty/Mermaid plain,
  multi-line state (block comment, template/multiline string), CJK byte offsets, prefix
  offsets, edits/undo/reveal and byte-exact source.
- Headless `ui.Tester` render/screenshot evidence for visible token colors; full suite,
  `gofmt`, `vet`, `go mod tidy -diff`, focused `-race`; large-code measurement recorded in
  the handoff/state.
- Manual real-window light/dark check remains optional visual verification (documented as
  headless coverage, not claimed as human-checked).

## Verification results (2026-12-19)

Ran and passed on `feat/code-syntax-highlighting`: `gofmt -l .`, `go build ./...`,
`go vet ./...`, `go mod tidy -diff`, `go test -count=1 ./...` (all 10 packages),
`go test -race -count=1 ./internal/markdown ./internal/shell ./internal/projection ./internal/boundary`,
repeated highlight tests, `go test ./internal/shell -run '^$' -bench BenchmarkCodeLineTokens1MB -benchmem -benchtime=3x`
(26.5 ms/op, 13.87 MB/op, 68,393 allocs/op), and the gated screenshot test writing
`docs/images/code-syntax-highlighting.png`. Real-window manual checks were not performed.

## Amendment (ADR 0022, 2026-12-19)

`feat/kernel-completion` extended this decision without changing the source-first token
pipeline:

- `App` now owns a bounded `codeTokenCache` (64 entries / 32 MiB LRU, keyed by language, each
  content line's prefix length and source bytes through a self-delimiting SHA-256 key; single
  blocks over budget are not cached). Unchanged/moved blocks reuse tokens across selection/caret
  `Apply`, and cached token slices are still never mutated. The "no persistent cache" limit above
  is resolved for the per-App lifetime; rebuilding a changed block remains synchronous.
- Code block rows now get a surface background through `editor.LineBackgrounds`
  (`s.Palette.Surface`, Mermaid rows excluded), in addition to the default editor-theme token
  colors; the "no code block background" limit above is resolved. Custom themes and languages
  outside MyGo `ui/syntax` remain unsupported.
