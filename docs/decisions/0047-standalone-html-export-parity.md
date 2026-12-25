# ADR 0047: Standalone HTML Export Rendering Parity

- Status: Accepted (2026-12-25)
- Date: 2026-12-25
- Related: ADR 0001 (Markdown source is authoritative), ADR 0018 (Mermaid
  preview), ADR 0024 (Mermaid interaction), ADR 0028 (math rendering),
  ADR 0032 (native HTML/CSS rendering), ADR 0038 (HTML export UI),
  `internal/export`, `internal/htmlcss`, `internal/math`,
  `internal/mermaid`, MyGo `v1.0.0-beta.14` `ui/syntax`

## Context

`internal/export` produced a safe standalone HTML document with embedded CSS
and no JavaScript, but its rendering lagged behind the editor and PDF export:
raw HTML blocks and inline tags were escaped as text, math and Mermaid fences
were emitted as `pre/code`, and fenced code had no syntax highlighting. The
export must stay self-contained and offline (no JavaScript, WebView, external
CSS/fonts/images or network), preserve the existing safe URL/escaping policy,
never modify Markdown source beyond ADR 0038's normal pending active-cell flush before snapshotting, and keep the atomic writer/menu/status behavior
from ADR 0038.

## Decision

1. **Raw HTML/CSS blocks and inline HTML reuse `internal/htmlcss`.**
   `export.HTML` collects `<style>` rules from every raw HTML block in
   document order (the same `StyleTexts`/`ParseStylesheet` path as the
   editor/PDF, keeping duplicate stylesheets so a repeated identical rule
   after an intervening rule wins the cascade as in the editor), parses each
   block with `htmlcss.ParseFragment`, computes styles with
   `htmlcss.Compute`, and serializes only a whitelist of safe
   structural/text tags with computed styles inline (`style="..."`). Only
   `id`, `title`, safe `href`/`src`, `alt`, and numeric
   `colspan`/`rowspan` attributes are emitted; event handlers, `class`,
   original `style` text and all other attributes are dropped. `<style>`
   blocks are consumed for computed styles and never emitted as content.
   Style-only blocks disappear; blocks containing only `<script>`/metadata
   or unsupported/active tags (`script`, `iframe`, `object`, `embed`,
   `form`, `input`, `svg`, `audio`, `video`, ...) degrade to escaped
   raw source in `pre.raw-html`. `<script>`/`<style>`/metadata elements
   inside a renderable block are skipped like the editor. Paired inline HTML
   tags with a style attribute or matching CSS rule emit a wrapper with
   computed inline style, except the editor-excluded tags `mark`, `sup`,
   `sub`, `u` and `ins` (matching `projection.excludedInlineTag`), which
   keep their semantic/underline/script path without computed CSS; unstyled
   semantic tags (`strong`, `em`, `mark`, `kbd`, `code`, `del`,
   `u`, `ins`, `sup`, `sub`, safe `a`, ...) emit their semantic
   element; other paired tags hide their markers like the editor. Inner
   Markdown is rendered recursively, so nested emphasis/links/HTML inside a
   styled span work. Unpaired/source-only tags stay escaped text. Raw inline
   `<img>` uses the same safe URL policy and computed style; an explicit
   `align` attribute (or explicit `text-align` style) maps to effective
   block alignment (`display: block` plus auto margins) instead of a useless
   `text-align` on the image itself.
   The existing URL policy is unchanged: relative/fragment/query URLs and
   `http`/`https`/`mailto`/`tel`/`ftp` are allowed; `javascript:`,
   `vbscript:`, `data:` and other schemes produce no `href`/`src`.
   CSS unsafe values (`url()`, `expression()`, `javascript:`, `@import`,
   behavior) remain ignored by `htmlcss`.

2. **Math is typeset statically to inline SVG.** Inline and display formulas
   use `internal/math` (Untie) through a lazy per-export engine with a 5 s
   context timeout and per-export result cache. The display list is converted
   to script-free SVG `path`/`rect` elements with numeric coordinates only;
   semantic paints use `currentColor`, `var(--danger)` and `var(--muted)`
   so formulas follow the document light/dark CSS variables, while explicit
   authored colors stay literal hex/rgba. Each SVG has `role="img"`,
   `aria-label` and an escaped `<title>` from `AltSpeech`/`AltText` (or
   the TeX source). No scripts, links, external references or raw TeX markup
   are emitted. Recoverable Untie diagnostics render as visible error/
   placeholder glyphs like the editor; engine/layout failure or an empty
   formula falls back to escaped TeX in `code.math-inline.math-error` or
   `pre.math-display.math-error > code`. Display blocks that are open,
   empty, or end at EOF without a trailing newline stay ordinary source
   (escaped in `pre.math-display.math-error`; empty formulas emit an empty
   code fallback) instead of typesetting recovery glyphs, matching ADR 0028
   and the editor projection.

3. **Closed Mermaid fences render to static inline SVG.** A Mermaid fence is
   rendered only when it is closed, non-empty and followed by a line ending
   (an open fence or a closing fence at EOF without a trailing newline stays
   escaped fenced code, matching the editor/projection fallback). The existing
   `internal/mermaid` engine (Pele in goja, default source/edge/output/pixel
   limits and 2 s timeout) renders with a light theme matching the export
   palette; results are cached per export and deterministic. The opaque SVG
   is parsed with strict `encoding/xml` and rebuilt from a strict allowlist
   rather than a blocklist: only an `<svg>` root in the SVG namespace and
   allowlisted SVG geometry/text/paint/filter elements are accepted; every
   element has an attribute allowlist (no `on*`, `href`/`xlink:href`
   except local `#id` references, no `srcset`/`action`/`formaction`/
   `ping`/`content`/`http-equiv`, no foreign namespaces). Comments and
   processing instructions (including `xml-stylesheet`) are dropped and
   never emitted; CDATA, doctypes/directives, foreign/MathML/HTML integration
   elements (`math`, `mtext`, `annotation-xml`, `foreignObject`, `img`,
   `meta`, `form`, `input`, `base`, ...), active/embedded elements
   (`script`, `style`, `iframe`, `object`, `embed`, `image`, ...),
   relative/external URLs, CSS escape vectors (backslashes/control chars) and
   unsafe CSS are rejected. `url(...)` is allowed only for local
   `#fragment` references; `style` attributes reject `url()` non-local,
   `expression()`, `@import`, backslashes, control chars and unknown CSS
   functions. Safe `color-mix(in <space>, <color> [percent], <color>
   [percent])` paints/functions (used by Pele subgraph title strokes) are
   accepted only for the supported interpolation spaces `srgb`,
   `srgb-linear` and `hsl`, with component colors restricted to
   hex/named/`rgb()`/`rgba()`/`hsl()`/`hsla()`/`var(--x)` (safe
   fallback) or nested `color-mix` and exactly one color token plus an
   optional `%` percentage token (either order). URL references, unsupported
   color functions/spaces, comments, escapes, control chars and
   extra/malformed tokens are rejected. The default `xmlns` is stripped for inline HTML embedding and
   an escaped `<title>Mermaid diagram (<kind>)</title>` plus `aria-label`
   are added when absent. Any engine load error, timeout, syntax error,
   unsupported diagram, limit failure or unsafe SVG falls back to escaped
   `pre > code.language-mermaid`. Mermaid inside quotes/list items renders
   for normal closed fences; child renderers preserve whether the original
   final line had a line ending, so an EOF-without-newline fence falls back
   inside containers too.

4. **Fenced code syntax highlighting uses MyGo's pure-Go lexer.** The
   exporter imports `github.com/egoist/mygo/ui/syntax` (which imports only
   `regexp` and does not depend on package `ui`) and maps token kinds to the
   same category palette as the editor's `codeTokenKind`: `hl-kw`,
   `hl-type`, `hl-fn`, `hl-prop`, `hl-str`, `hl-re`, `hl-com`,
   `hl-head`, `hl-del`, `hl-strong`, `hl-em`, with light/dark CSS
   variables matching MyGo's default GitHub-like colors. Tokenizer state
   carries across lines; unknown/empty languages and Mermaid fallbacks stay
   plain escaped `pre > code`. The boundary test is amended so
   `internal/export` may import only `ui/syntax` from MyGo (the projection
   and math packages still import no MyGo package).

5. **Document language option.** `Options.Lang` sets `<html lang>` as a
   simple BCP 47-style tag (letters/digits/hyphen, max 35 bytes); empty or
   invalid values fall back to `en`, preserving the previous default and
   preventing attribute injection. The shell does not auto-detect language.

6. **Unchanged guarantees.** Output remains a single UTF-8 standalone HTML
   document with embedded constant CSS and no JavaScript; the atomic writer,
   default filename, menu/status messages, source/selection/undo behavior,
   title resolution, CRLF/CR normalization, HTML comment dropping and safe
   URL policy from ADR 0038 are unchanged.

## Consequences

- Standalone HTML export now matches the editor/PDF rendering for the
  supported HTML/CSS subset, math, Mermaid and fenced-code highlighting while
  remaining offline and script-free.
- Raw HTML is no longer always escaped: only whitelisted tags/attributes and
  computed styles are emitted, so unsafe/unsupported HTML degrades to escaped
  source instead of passing through.
- `internal/export` gains pure-Go dependencies on `internal/htmlcss`,
  `internal/math`, `internal/mermaid` and MyGo `ui/syntax`; it still does
  not import MyGo UI packages or Untie directly.

## Limits and known risks

- The exported Mermaid SVG uses a fixed light palette; it does not switch with
  `prefers-color-scheme` (the document CSS does). Math and code highlighting
  do follow the CSS variables.
- Raw HTML serialization emits computed inline styles rather than user CSS
  rules: descendant selectors that depend on ancestors outside a single
  inline HTML span are not matched for that span, block-level tags used
  inline are mapped to `span` when styled, and redundant default
  `display:block/inline` values are omitted to preserve browser layout for
  lists/tables/summaries. `data:` image URLs remain rejected by the existing
  URL policy; raw HTML images are not embedded. The existing URL policy still
  permits `http`/`https` link and image URLs; the exporter never fetches or
  embeds them, and a browser loads them only if the reader opens the file
  online.
- Math fallback covers engine/layout failure, empty formulas, and open or
  EOF-without-newline display blocks (which stay ordinary source); Untie's
  recoverable parse diagnostics are drawn as visible error/placeholder glyphs
  (matching the editor) rather than replaced by TeX source. No MathML output.
- Mermaid rendering is bounded by the engine's default limits/timeout; very
  large or slow diagrams fall back to escaped code. Output is static SVG (no
  zoom/pan interaction). Mermaid fences at EOF without a trailing newline
  remain escaped code by design, including inside quotes and list items.
  The strict SVG allowlist may reject unusual backend output that uses an
  element/attribute outside the safe SVG subset, in which case the fence
  falls back to escaped code.
- Syntax highlighting covers only languages MyGo's lexer knows; unknown
  languages are plain monospace. No footnotes/HTML lang auto-detection.

## Tests

- `internal/export/parity_test.go`: raw HTML/CSS computed styles, descendant
  rules, repeated-stylesheet cascade order, inline styled HTML with nested
  Markdown, editor-excluded inline tags (`mark`/`sup`/`sub`/`u`/`ins`),
  unsafe script/event/URL and unsupported-tag fallback, flex/image attributes
  and raw `<img align>` effective alignment, math SVG inline/display and
  malicious TeX safety, empty/open/EOF display math fallbacks, Mermaid SVG
  embed/determinism/safety and malformed/unsupported/empty/open/EOF fallbacks
  (including quote/list EOF-without-newline), real diagram families, code
  highlighting and unknown-language fallback, containers (quote/list),
  `Options.Lang`, self-contained output (no external URLs/scripts), CJK/CRLF
  fidelity.
- `internal/export/parity_internal_test.go`: math engine failure fallback,
  Mermaid timeout and engine-failure fallback, strict SVG sanitizer
  adversarial vectors (relative/external URLs, CSS escapes, MathML/HTML
  integration elements, CDATA/doctype, unsafe attributes/styles) and safe
  local-reference cases.
- Updated `internal/export/export_test.go` expectations for highlighted code,
  rendered raw HTML, math SVG and Mermaid embed while retaining the existing
  safety/escaping/URL/CRLF/atomic-writer tests.
- `internal/boundary/boundary_test.go`: export may import only
  `github.com/egoist/mygo/ui/syntax` from MyGo.
