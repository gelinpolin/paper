# Roadmap

Status values: `Proposed`, `Ready`, `In Progress`, `Review`, `Done`, `Blocked`. Change a status only when repository evidence supports it.

## M0 — Feasibility and editor spike

Status: Done — tracked as [gelinpolin/paper#1](https://github.com/gelinpolin/paper/issues/1);
all 11 acceptance criteria are verified, the last one (CJK IME in the real window) by a human on
2026-12-13.

- [x] Audit the exact MyGo `ui/editor` version and APIs (v0.11.1, re-checked at v1.0.0-beta.12).
  Evidence: `docs/research/MYGO_EDITOR_AUDIT.md`.
- [x] Audit Markdown parser options and fix the parser boundary (ADR 0003).
  Evidence: `docs/research/MARKDOWN_ENGINE_RESEARCH.md`.
- [x] Create `go.mod` pinning `github.com/egoist/mygo v1.0.0-beta.12`; no other direct
      dependencies. Re-check for `v1.0.0` before M1 and bump if it has shipped.
- [x] Build a minimal Native window with a Markdown source buffer opened from a file path.
- [x] Prove heading, bold/italic, inline-code and link marker projection from parser spans.
- [x] Record the reveal-granularity decision in an ADR (0004); copy semantics recorded there
      for M1.
- [x] Verify caret reveal/hide, selection mapping and deletion next to hidden markers.
- [x] Verify typing, deletion, undo/redo and CJK IME, including composition next to a marker.
      CJK IME verified by hand on 2026-12-13: composing 你好 before and after a `**` marker then
      undoing drops no characters.
- [x] Verify save/reopen byte fidelity for LF, CRLF, mixed endings, missing final newline, CJK,
      emoji/ZWJ and combining marks.
- [x] Record limitations and decide whether MyGo needs an upstream extension or local adapter:
      no upstream work needed for the M0 scope.

Exit condition: a small, tested end-to-end slice works without a second authoritative rich-text
model, and the two open interaction decisions are written down.

## M1 — Core Markdown editing

Status: Done — [gelinpolin/paper#2](https://github.com/gelinpolin/paper/issues/2) closed after its
review fixes; the M1d recovery race ([#9](https://github.com/gelinpolin/paper/issues/9)) is fixed
and merged. Only the manual crash-recovery check remains for #9.

- [x] Paragraphs and headings (headings styled by line, paragraphs plain).
- [x] Bold, italic and inline code rendered as faces (ADR 0005). Strike is **not** expressible
      in this MyGo generation: `TokenStyle` has no strikethrough, so `~~x~~` stays source.
- [x] Links open on Cmd+click for http/https/mailto, in every form Markdown writes them — inline,
      titled, reference, angle autolink, mail address and bare URL (ADR 0009), proven with
      `ui.Tester` over section 10 of `all-features.md`.
- [x] Ordered lists keep their markers, bullets drawn as `•`, task items left alone until M2
      (issue #3).
- [x] List continuation on Enter comes from the editor itself; paper only names its language
      "Markdown" (ADR 0006). Tab/Shift+Tab move an item by two spaces (issue #4).
- [x] Source mapping and robust selection behavior (byte offsets, hidden-marker stepping).
- [x] Basic save, external modification warning, and a crash-recovery sidecar (issue #5); the
      keeper's Save race is fixed (issue #9).

## M2 — Structural Markdown

Status: In Progress — M2a (fenced code blocks, `docs/images/m2a-code-block.png`), M2b
(tables, `docs/images/m2b-table.png`) and Markdown kernel K1 (quotes, nested lists, task items,
setext headings, thematic breaks) are done. K2 (inline/media: images, HTML, hard breaks) next.

- [x] Block quotes and nested lists (K1).
- [x] Task lists (K1; check boxes render, toggling is later).
- [x] Fenced code blocks and language labels (M2a).
- [ ] Images and relative assets (K2/M2c next).
- [x] Tables (M2b).
- [x] Setext headings and thematic breaks (K1).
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
