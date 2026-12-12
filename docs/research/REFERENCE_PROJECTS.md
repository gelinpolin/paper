# Reference Projects and How to Use Them

These projects are references with different roles. Do not add all of them as dependencies.

## MyGo

- Repository: https://github.com/egoist/mygo
- Editor docs: https://mygo.run/docs/ui/code-editor
- Go package docs: https://pkg.go.dev/github.com/egoist/mygo/ui/editor
- Role: actual Go Native UI/editor candidate.
- Study: Buffer, selections, replacements, blocks, line styles, IME, undo/redo, viewport layout, event/update semantics.
- Rule: verify against the exact version pinned by this repository. Documentation or demos do not prove behavior in every editing edge case.

## Silkdown / CodeMirror 6

- Repository: https://github.com/magarcia/silkdown
- Role: close interaction/architecture reference for Typora-like source-first live preview.
- Study: syntax decorations, active-line marker reveal, atomic ranges, GFM basics, IME pitfalls and source-document preservation.
- Rule: use as a design reference, not as a Go runtime dependency.

## CodeMirror 6

- Guide: https://codemirror.net/docs/guide/
- Role: mature reference for immutable editor state, transactions, decorations, syntax tree, mappings and incremental update design.
- Rule: port concepts, not TypeScript implementation wholesale.

## Goldmark

- Repository: https://github.com/yuin/goldmark
- Role: Go Markdown parser candidate and syntax-correctness reference.
- Study: AST, parser extensions, source positions, parser behavior and CommonMark/GFM compatibility.
- Rule: verify exact version and source-position support. AST output alone may not preserve every source spelling or trivia needed for faithful editing.

## Cindermark

- Crate: https://crates.io/crates/cindermark
- Docs: https://docs.rs/cindermark/latest/cindermark/
- Role: research reference for incremental Markdown parsing, dirty block ranges, UTF-8/UTF-16 coordinate handling and conservative full-parse fallback.
- Rule: Rust project with Apple/Swift-oriented integration. Do not add Rust FFI to the first milestone without a measured need and an accepted ADR.

## Typora

- Website: https://typora.io/
- Role: product experience reference for Live Preview, editing behavior, keyboard interactions, tables, images and document navigation.
- Rule: do not claim to know Typora's internals. Reproduce desired observable behavior through our own architecture.

## Research Discipline

When an agent studies a reference project, it must record:

1. Exact version/commit/date inspected.
2. Relevant files and symbols.
3. What is reusable as a concept.
4. What cannot be reused directly and why.
5. License and dependency implications if code reuse is proposed.
6. Tests or a spike needed to validate the idea locally.

## Audit Log

| Date | Reference | Version inspected | Output |
|---|---|---|---|
| 2026-12-12/13 | MyGo | `v0.11.1` (also `v0.10.0`, `v1.0.0-beta.11`, `v1.0.0-beta.12`) | `MYGO_EDITOR_AUDIT.md` |
| 2026-12-12/13 | MyGo Markdown parser | `v0.11.1`, identical in `v1.0.0-beta.12`, `ui/markdown/parser` | `MARKDOWN_ENGINE_RESEARCH.md` §3 |
| 2026-12-12 | Goldmark | `v1.8.7` | `MARKDOWN_ENGINE_RESEARCH.md` §4 |
| 2026-12-12 | Cindermark | `0.3.0` (docs.rs / crates.io) | `MARKDOWN_ENGINE_RESEARCH.md` §5 |
| 2026-12-12 | CodeMirror 6 / Silkdown | current docs and repo sources | `MARKDOWN_ENGINE_RESEARCH.md` §6 |

Notes recorded during the audit:

- Silkdown is a CodeMirror 6 live-preview extension for Typora/Obsidian-style editing, not a
  ProseMirror editor; it explicitly exists to keep the Markdown source as the document.
- CodeMirror offsets are UTF-16 code units. Do not port any offset arithmetic; only concepts.
- Cindermark's declared GitHub repository returned 404 during the audit, so its claims rest on
  Rustdoc and the crate-hosted README.
