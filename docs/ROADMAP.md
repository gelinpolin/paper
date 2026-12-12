# Roadmap

Status values: `Proposed`, `Ready`, `In Progress`, `Review`, `Done`, `Blocked`. Change a status only when repository evidence supports it.

## M0 — Feasibility and editor spike

Status: Ready — tracked as [gelinpolin/paper#1](https://github.com/gelinpolin/paper/issues/1)
(draft: `docs/issues/0001-m0-live-preview-spike.md`); no implementation session has started.

- [x] Audit the exact MyGo `ui/editor` version and APIs (v0.11.1, re-checked at v1.0.0-beta.12).
  Evidence: `docs/research/MYGO_EDITOR_AUDIT.md`.
- [x] Audit Markdown parser options and fix the parser boundary (ADR 0003).
  Evidence: `docs/research/MARKDOWN_ENGINE_RESEARCH.md`.
- [ ] Create `go.mod` pinning `github.com/egoist/mygo v1.0.0-beta.12`; no other direct
      dependencies. Re-check for `v1.0.0` at the end of M0 and bump if it has shipped.
- [ ] Build a minimal Native window with a Markdown source buffer opened from a file path.
- [ ] Prove heading, bold/italic, inline-code and link marker projection from parser spans.
- [ ] Record the reveal-granularity decision and the copy-semantics decision in ADRs.
- [ ] Verify caret reveal/hide, selection mapping and deletion next to hidden markers.
- [ ] Verify typing, deletion, undo/redo and CJK IME, including composition next to a marker.
- [ ] Verify save/reopen byte fidelity for LF, CRLF, mixed endings, missing final newline, CJK,
      emoji/ZWJ and combining marks.
- [ ] Record limitations and decide whether MyGo needs an upstream extension or local adapter.

Exit condition: a small, tested end-to-end slice works without a second authoritative rich-text
model, and the two open interaction decisions are written down.

## M1 — Core Markdown editing

Status: Proposed

- [ ] Paragraphs and headings.
- [ ] Bold, italic, strike and inline code.
- [ ] Links and basic lists.
- [ ] Source mapping and robust selection behavior.
- [ ] Basic save, external modification warning and recovery baseline.

## M2 — Structural Markdown

Status: Proposed

- [ ] Block quotes and nested lists.
- [ ] Task lists.
- [ ] Fenced code blocks and language labels.
- [ ] Images and relative assets.
- [ ] Tables.
- [ ] Find/replace and outline.

## M3 — Parser and performance

Status: Proposed

- [ ] Correctness corpus and fuzz/property tests.
- [ ] Incremental parsing with conservative fallback.
- [ ] Projection and layout cache invalidation.
- [ ] Large-document profiling and benchmarks.
- [ ] Stale async-result rejection.

## M4 — Advanced features and polish

Status: Proposed

- [ ] Math and Mermaid extensions.
- [ ] Rich clipboard behavior.
- [ ] Accessibility and keyboard polish.
- [ ] Recovery and fault-injection testing.
- [ ] Cross-platform CI and manual test matrix.

## Current execution rule

Only one milestone should be actively driven at a time. The canonical immediate task is recorded in `docs/PROJECT_STATE.md`. Do not infer progress from this roadmap's unchecked boxes alone; update it together with project state and the relevant Issue.
