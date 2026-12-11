# Roadmap

Status values: `Proposed`, `Ready`, `In Progress`, `Review`, `Done`, `Blocked`. Change a status only when repository evidence supports it.

## M0 — Feasibility and editor spike

Status: Proposed

- [ ] Audit the exact MyGo `ui/editor` version and APIs.
- [ ] Build a minimal Native window with a Markdown source buffer.
- [ ] Prove heading and bold marker projection.
- [ ] Verify caret reveal/hide and selection mapping.
- [ ] Verify typing, deletion, undo/redo and CJK IME.
- [ ] Verify save/reopen source fidelity.
- [ ] Record limitations and decide whether MyGo needs an upstream extension or local adapter.

Exit condition: a small, tested end-to-end slice works without a second authoritative rich-text model.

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
