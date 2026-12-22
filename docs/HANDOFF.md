# Latest Session Handoff

## Session

- Date/time: 2026-12-22 (Asia/Shanghai)
- Agent role: root implementation session (Architect/Developer/Reviewer workflow combined for a
  bounded incremental task)
- Workspace / repository path: /home/nikki/Documents/go/paper
- Branch: main (all changes **uncommitted** in working tree; no commit, push, merge or PR)
- Related ADR: `docs/decisions/0032-html-css-native-rendering.md`

## Task

Extend existing HTML inline/block support with basic CSS while keeping Markdown source as the
only authoritative document, preserving source mapping, reveal, editing and Undo/Redo, and
rendering through MyGo native UI only.

## Issue 14 follow-up (2026-12-22)

- Fixed GitHub Issue #14 ("Fix HTML/CSS native rendering review defects"):
  1. HTML block height no longer double-counts text inside block children; `<p>Hi</p>` height is
     one line (23.2) + 16px top/bottom margins = 55.2 DIP; `htmlInlineContentHeight` estimates
     only direct inline content.
  2. Inline HTML CSS uses `htmlcss.ComputeInline` (no injected root 16px/400 defaults),
     `spanTextAttrs` emits only declared CSS typography plus surrounding Markdown context
     (`HeadingLevel`, bold/italic/strike/underline from covering runs), and explicit CSS still
     overrides it; inline width measurement uses the surrounding base font size.
  3. `<pre>` threads a pre flag through `emitHTMLChildren`/`emitInlineParagraph`/`collectSpans`
     and skips whitespace normalization, preserving repeated spaces and newlines.
- Added regression tests: `internal/shell/html_issue14_test.go`
  (`TestHTMLBlockHeightDoesNotDoubleCountText`, `TestHTMLPreRendersWhitespaceAndNewlines`),
  `internal/shell/html_internal_test.go`
  (`TestHTMLInlineAttrsRespectSurroundingTypography`, `TestHTMLPrePreservesWhitespaceAndNewlines`),
  `internal/projection/html_inline_test.go`
  (`TestHTMLCSSInlineSpanContextAndNoForcedTypography`).
- Verification executed after fixes (all exit 0): `gofmt -l .` (no output), `go build ./...`,
  `go vet ./...`, `go test -count=1 ./...` (all 12 packages ok),
  `go test -race -count=1 ./internal/htmlcss ./internal/projection ./internal/shell`,
  `git diff --check`, `go mod tidy -diff` (no diff). Issue #14 left open on GitHub for owner
  review/close; no commit/push.

## Outcome

- New pure-Go `internal/htmlcss` package: HTML fragment/tag parser, CSS stylesheet and
  declaration parser, supported selector parser/matcher (tag, class, id, compound, descendant,
  child, comma lists), specificity + source-order + inline cascade, inheritance, browser-like
  tag defaults, px/em/rem/percent resolution, named/hex/rgb/hsl colors, and safe rejection of
  `expression()`, `javascript:`, `url()`, `@import`, behavior. No MyGo dependency.
- `internal/projection`: `prepareHTMLBlocks` parses each raw HTML block once, collects all
  `<style>` rules in document order, computes styles and emits `HTMLBlock` descriptors.
  Renderable HTML blocks hide their source via existing replacements when the caret is outside
  and reveal on line touch; style-only blocks are never rendered as preview content; doctype and
  script-only blocks stay source. `prepareHTMLInlines` pairs inline HTML tags within a
  Markdown block; elements with an inline style or a matched rule emit `HTMLInline` descriptors
  rendered as a measured inline object while away, revealing ordinary inline tags/text on touch.
  Existing inline HTML without CSS keeps its previous behavior.
- `internal/shell`: maps computed CSS to native MyGo `ui.Spans`/`ui.RichText` runs and
  `ui.Column`/`ui.Row` boxes. Supported CSS properties: color, font-size, font-weight,
  font-style, text-decoration, text-align, background-color, width, height, margin, padding,
  border, border-radius, display, flex-direction, justify-content, align-items, gap.
- Old raw-HTML-block tests were updated to the new projection contract (doctype still stays
  source). No new dependencies; no WebView/HTML/JS renderer.

## Verification (actually executed)

- `gofmt -l .` -> no output (exit 0)
- `go build ./...` -> exit 0
- `go vet ./...` -> exit 0
- `go test -count=1 ./...` -> all 12 packages ok (including new `internal/htmlcss`)
- `go test -race -count=1 ./internal/htmlcss ./internal/projection ./internal/shell` -> all ok
- `git diff --check` -> no output
- `go mod tidy -diff` -> no diff (exit 0)

## Known limitations

- No pseudo-classes/pseudo-elements, attribute/universal/sibling selectors, media queries,
  external CSS files, full CSS grid/flex engine, `font-family`, `!important` priority,
  inline border/width/height/flex, or line-wrapping inside a styled inline HTML object.
- Percentage padding/margin/radius resolve against editor content width; percentage width/height
  use MyGo native percent lengths. Named color set is common keywords, not all 148 CSS names.
- HTML blocks at EOF without a trailing line ending stay source (same limitation as Mermaid
  blocks) because MyGo cannot hide an unterminated final line.

## Exact next action

If continuing: review the uncommitted diff, run the final full gates (`gofmt -l .`,
`go build ./...`, `go vet ./...`, `go test -count=1 ./...`, focused `-race`,
`git diff --check`, `go mod tidy -diff`), and decide whether to commit on `main`. No push or
merge without owner approval.
