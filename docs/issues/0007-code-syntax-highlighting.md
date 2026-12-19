# Code syntax highlighting for fenced code blocks

- Status: **Approved by independent verifier review on 2026-12-19; implemented on
  `feat/code-syntax-highlighting` (docs `227ae01`, feature `3b3cf69`, docs `dc05d1d`);
  awaiting owner merge. GitHub Issue not created yet (needs owner approval).**
- Milestone: M2 follow-up / post-M5 syntax polish (ROADMAP has no separate milestone for it yet)
- Type: Feature
- Decision: ADR 0021
- Related: PRODUCT.md Later Scope "Code syntax highlighting"; `all-features.md` section 7
  (fenced code block expectations); issue #7 (fenced code blocks, closed); ADR 0005 (inline
  tokens/faces), ADR 0018 (Mermaid preview, which owns `mermaid` fences).

## Context

Fenced code blocks are already rendered as source in a monospace line style with their fences
hidden (issue #7), but every code token is drawn in the plain text color. `all-features.md`
expects comment/string/number/keyword/type/function colors and HTML tag/attribute colors for
common fence languages, while unknown languages stay plain. The pinned MyGo `v1.0.0-beta.12`
already ships `ui/syntax` line tokenizers for ~30 languages (Go, JavaScript, TypeScript, JSON,
Python, Rust, C/C++, Java, C#, Shell, YAML, TOML, SQL, CSS, HTML, XML, Markdown, Diff, ...)
with alias lookup (`golang`, `js`, `ts`, `py`, `sh`, `yml`, ...), and its editor theme
already colors `editor.TokenKind` colors in both light and dark appearances.

The editor's existing token pipeline (`internal/shell` `faces` highlighter) already maps
projection runs to `editor.Token` kinds and paints them with MyGo's default editor theme.
Only fenced code blocks have no token kinds today.

## Desired outcome

Opening a Markdown document with fenced code blocks whose language MyGo's syntax package knows
shows syntax colors in the rendered block (outside/inside the active reveal as before), with no
change to Markdown source bytes. Unknown or missing language fences stay monospace plain text.
Editing, scrolling, undo/redo, save/reload and reveal keep working as before.

## Expected behavior

- A ```go / ```rust / ```python / ```javascript / ```json / ```sql / ```bash /
  ```yaml / ```toml / ```css / ```html (and aliases/case variants) block colors its
  tokens with the editor's theme (keywords, strings, numbers, comments, types/functions, HTML
  tags/attributes, etc.).
- A fence with no language, an unknown language (`text`, `mermaid`, ...), or an indented code
  block stays plain monospace; no errors or source changes.
- Multi-line token state (block comments, template literals, multi-line strings) persists across
  code lines; fence lines themselves are not highlighted; information strings are unchanged.
- Code inside quotes/lists keeps its hidden container prefixes and positions, and highlighted
  tokens align with the source text after prefixes, including CJK/emoji byte offsets.
- Editing a code line or its language recomputes highlighting; undo/redo/restore/save keep the
  buffer byte-identical.

## Acceptance Criteria

- [x] AC-1 Syntax colors render for recognized fenced code languages through MyGo's theme
      token styles; comments/strings/numbers/keywords/types/functions and HTML tag/attribute
      tokens have the expected token kinds; language lookup is case-insensitive and accepts
      MyGo's aliases; a language plus extra info words uses the first word.
- [x] AC-2 Unknown/empty languages, indented code blocks and Mermaid diagram blocks remain
      plain monospace / existing behavior; no tokenization errors or panics on malformed or
      incomplete input.
- [x] AC-3 Token positions are UTF-8 byte offsets relative to the source line and stay aligned
      for plain, quoted, nested-container, list-indented, blank-line, open-fence and CJK cases;
      hidden container prefixes are preserved; source bytes never change (save/load/undo).
- [x] AC-4 Multi-line tokenizer state and edits work: block comments/strings span lines,
      editing or changing a language updates tokens, undo/redo restores highlighting.
- [x] AC-5 Architecture/dependencies hold: `internal/markdown` still imports only MyGo's
      Markdown parser and no MyGo types escape; syntax adaptation stays in the shell (or a
      boundary-tested adapter); no new module dependency; boundary tests pass.
- [x] AC-6 Tests cover token kinds across representative languages, aliases/unknown/empty,
      container prefixes, CJK, state across lines, edits/undo and source fidelity; full
      `gofmt -l .`, `go build ./...`, `go vet ./...`, `go mod tidy -diff`, `go test
      ./...`, focused race; optional headless screenshot evidence.
- [x] AC-7 Docs updated: ADR 0021, PROJECT_STATE/ROADMAP/HANDOFF and any TESTING notes.

## Scope

### In scope

- Fenced code blocks in Markdown documents rendered by the shell.
- Using MyGo `ui/syntax` languages/tokenizers via the existing `editor` API boundary and the
  existing `faces` token pipeline.
- Recording per-line code content offsets in `internal/markdown` for exact source mapping.
- Tests, benchmark/measurement and screenshot evidence.

### Out of scope

- A custom highlighter engine or new syntax dependency (tree-sitter, Chroma, syntect, etc.).
- Custom user themes or per-language color settings; token colors follow MyGo's editor theme.
- Code block background styling, copy buttons, line numbers or language labels.
- Highlighting inline code differently from today, tables/HTML fallback content, math, or
  Mermaid semantics (Mermaid keeps its own preview path).
- Automatic language detection from code content.

## Technical Notes (verified in MyGo `v1.0.0-beta.12` source)

- `github.com/egoist/mygo/ui/editor/syntax.go` aliases `ui/syntax`: `editor.LanguageNamed`,
  `editor.Language`, `editor.Tokenizer.Tokenize(line, state, tokens)`, `editor.Token{End, Kind}`,
  `editor.TokenKind` constants; aliases include `golang`, `js/node/mjs/cjs`, `ts`, `py`,
  `sh/bash/zsh`, `yml`, `md`, `rs`, `cpp`, `cs`, `kt`, `rb`, etc.
- `ui/editor/theme.go` `DefaultTheme` colors token kinds (GitHub light/dark palettes) and
  `editor.State.Theme` defaults to it when nil; our app leaves `State.Theme` nil, so colors
  apply automatically for the active window appearance.
- `ui/markdown/parser.Document.Line(i,k)` returns a code block content line and its source
  offset with container prefixes/fence indentation stripped; `LineCount(i)` gives the count;
  `Block.Language()` is the first info word. Probe confirmed quote/list offsets (e.g.
  `> // c` -> offset of `/`; `  x := 1` -> offset of `x`).
- `internal/markdown.Node` already carries `Kind`, `Lang`, `InnerStart/InnerEnd`; fenced code
  nodes can add per-line content offsets without copying code bytes. `internal/shell` owns
  the `faces` highlighter and currently consumes `projection.Run` only; code lines are marked
  monospace through `projection.CodeSpan`.

## Validation

- Automated tests: markdown/CodeLines, shell tokenization/internal + external tests, render/source
  fidelity, full suite + race, fuzz seeds if relevant, benchmark measurement for large code.
- Manual checks: optional real-window light/dark visual check; headless `ui.Tester` screenshot if
  generated (gated by `PAPER_SCREENSHOT=1`).
- Performance: measure Apply/tokenization on a large code block before finalizing; record result.

## Implementation evidence (2026-12-19)

- `internal/markdown/markdown.go` (`Node.CodeLines`) and `internal/markdown/code.go`
  (`codeBlock`) record one source byte offset per fenced content line using the parser's
  `LineCount`/`Line` offsets; the slice is left nil when a line cannot be mapped exactly
  (partly consumed tab padding).
- `internal/shell/highlight.go` (`codeLineTokens`) resolves `Node.Lang` through
  `editor.LanguageNamed` and runs MyGo's `Tokenizer.Tokenize` across content lines with carried
  state, shifting token ends by the hidden container prefix into source-line byte offsets. It
  explicitly skips Mermaid, empty, unknown and indented code; fence lines get no override.
- `internal/shell/shell.go` derives `codeTokens` in `Apply` and `faces.Tokens` prefers/clamps
  them against the line text before falling back to `tokenRuns`. Monospace `LineStyle` is
  unchanged; colors come from MyGo's default editor theme.
- Tests: `internal/markdown/code_lines_test.go` (plain/tilde/quote/list/quote+list/blank/open
  fence/CJK-offset mapping and padded-tab fallback); `internal/shell/highlight_internal_test.go`
  (Go/Rust/Python/JS/TS/JSON/HTML/CSS/SQL/YAML/TOML/Bash token kinds, aliases/case/unknown/
  Mermaid/indented/fence lines, multi-line state, container prefixes/CJK/emoji, open fences,
  malformed input, CRLF/CR normalized snapshots, blank-line override, padded-tab fallback, full
  fixture corpus); `internal/shell/highlight_bench_test.go` (`BenchmarkCodeLineTokens1MB`).
- `internal/shell/highlight_test.go`: headless render color increase vs unknown language,
  edit/language-change + undo restoring source and pixels, exact bytes for Go/quote/list/CRLF,
  colors while the fence is revealed, and gated screenshot `docs/images/code-syntax-highlighting.png`.
- Independent verifier review: no blocking code defect; requested documentation/performance
  measurement and noted minor hardening/test gaps — all addressed:
  `faces.Tokens` clamps token ends to the requested line text, Mermaid skip is explicit, the
  unreachable blank-line nil branch was removed, and the missing edge tests/benchmark were added.
- Benchmark (AMD Ryzen 5 5600, 6 cores): `BenchmarkCodeLineTokens1MB` = 26.5 ms/op,
  13,870,581 B/op, 68,393 allocs/op for ~1 MB of Go code in one fence; selection/caret `Apply`
  runs it again because no persistent cache is introduced in this slice.
- Verification actually run (all clean): `gofmt -l .`, `go build ./...`, `go vet ./...`,
  `go mod tidy -diff`, `go test -count=1 ./...` (10 packages), focused `-race`, repeated
  highlight tests, and the screenshot test with `PAPER_SCREENSHOT=1`. Real-window light/dark
  visual check not claimed.

## Labels / Milestone

Suggested label: `enhancement` (exists in the repository). No milestone matches exactly; leave
milestone unset unless the owner decides. **Not created on GitHub.**
