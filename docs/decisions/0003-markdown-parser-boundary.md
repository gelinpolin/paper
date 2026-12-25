# ADR 0003: Markdown Parsing Uses MyGo's Source-Preserving Parser Behind a Local Boundary

- Status: Accepted (M0 confirmed reveal/IME behaviour; implemented as the `internal/markdown` wrapper)
- Date: 2026-12-12
- Supersedes: nothing. Clarifies the parser strategy left open in `docs/ARCHITECTURE.md` §5.

## Context

ADR 0001 makes the Markdown source buffer authoritative, so the parser exists to describe the
source, not to become a document model. The projection layer needs, for every construct it
decorates:

1. the exact byte range **including delimiters**, so `# `, `**`, `` ` `` and `](url)` can be
   hidden or revealed without re-scanning text;
2. the decoded text or destination, for rendering;
3. a tolerant reading of incomplete input while the user types;
4. byte offsets, matching `editor.Buffer`.

The prior baseline (`docs/ARCHITECTURE.md` §5) proposed evaluating Goldmark. The audit
(`docs/research/MARKDOWN_ENGINE_RESEARCH.md` §4) shows Goldmark cannot satisfy (1): `ast.Emphasis`
exposes only a level, `ast.CodeSpan` has no span, `ast.Link` exposes a decoded destination, and
`ast.String` values have no source range. Ranges would have to be re-derived by re-scanning the
source around partially known children — an error-prone second parser.

MyGo already contains a parser that satisfies all four (`ui/markdown/parser`; audited in v0.11.1
and unchanged in v1.0.0-beta.12):
`Block.Start/End` and `Inline.Start/End` are byte ranges that include delimiters, `Inline.Text`
and `Dest` are decoded, `Block.Open`/`Inline.Pending` describe incomplete input, and the package
imports only the standard library. Its tests include the CommonMark 0.31.2 and GFM spec examples
and pass (`go test github.com/egoist/mygo/ui/markdown/parser` → `ok … 5.626s`, 2026-12-12).

## Decision

1. The `markdown` package parses with `github.com/egoist/mygo/ui/markdown/parser` at the MyGo
   version pinned by `go.mod`.
2. The package exposes **its own** node types and API. No MyGo parser type, and no MyGo
   `ui`/`editor` type, crosses the `markdown` boundary.
3. Nodes carry **UTF-8 byte ranges** and are rebuilt from a `Buffer.Snapshot`; they are derived
   state that may be discarded at any time.
4. Goldmark is **not** a runtime dependency. If differential testing is ever wanted, it lives in
   a separate tool/test module under an explicit decision.
5. Incremental parsing (`Document.Edit`) is adopted only when a measured need appears; the
   boundary must allow switching between full parse and incremental parse without touching the
   projection layer.

## Consequences

- No coordinate conversion: parser offsets, buffer offsets and replacement ranges are all UTF-8
  bytes.
- We inherit MyGo's parser bug surface and its release cadence. Mitigation: the local boundary
  plus the conformance fixtures; a parser defect is reported upstream, and a fork is a last
  resort with its own ADR.
- A MyGo upgrade can break the parser API (it changed between `v0.10.0` and `v0.11.1`, and
  `Block.Content` changed again in `v1.0.0-beta.11`). The boundary keeps the blast radius to one
  adapter file.
- The project depends on a package under `ui/` for a non-UI concern. Accepted because the
  package is UI-free (stdlib-only imports) and because a second Markdown dependency would add a
  second, divergent notion of source ranges.

## Rejected alternatives

- **Goldmark now**: mature and conformant, but no delimiter ranges, no open/incomplete state, no
  incremental path. Would force a shadow scanner for exactly the data the editor needs.
- **Own CST parser now**: full control, but several thousand lines of CommonMark/GFM conformance
  work before the first pixel is projected. Deferred until evidence shows the MyGo parser cannot
  hold the boundary.
- **Cindermark via FFI**: Rust dependency and UTF-16 coordinates for a problem solved in Go.

## Evidence

- `docs/research/MARKDOWN_ENGINE_RESEARCH.md` §3–§4 (probe output, API, imports, test run).
- `docs/research/MYGO_EDITOR_AUDIT.md` §2, §4.
