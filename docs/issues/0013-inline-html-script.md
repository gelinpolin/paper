# Inline HTML sup/sub baseline rendering

- Status: **Done — implemented, tested and merged into local `main` as merge commit `7f03c2b`
  (2026-12-19, feature commit `235a075` on `feat/inline-html-script`).** GitHub Issue not created
  (no owner approval for GitHub mutation).
- Milestone: post-M5 deferred cleanup batch 2
- Type: Feature
- Decision: ADR 0027
- Related: ADR 0014, ADR 0016, ADR 0026, `docs/PROJECT_STATE.md`.

## Context

Inline HTML tags hide but `<sup>/<sub>` content sits on the baseline because MyGo editor tokens
do not expose font size or baseline shift. The source-first editor must keep the exact bytes and
reveal them at the caret.

## Scope

- Pair simple inline `<sup>`/`<sub>` spans (no nested nodes/markup/line breaks/entities) in the
  Markdown parser as an additive `Script` node while keeping the existing InlineHTML tags.
- Project a `Script` descriptor + whole-span replacement outside selection; reveal ordinary
  inline HTML/source when the selection touches the span.
- Render with `editor.Replacement.Content` as measured, smaller, baseline-shifted text using
  MyGo `ui.Shape` and a label for accessibility; no source bytes change.
- Support active table cells via inner-text replacement and inactive cells via shifted RichText
  spans; unsupported forms fall back to existing behavior.
- Tests for parsing pairs/fallbacks, projection spans/reveal, shell replacement width/labels and
  reveal, table-cell projection/style; refreshed headless screenshot evidence.
- Docs: ADR 0027, issue/state/roadmap/testing/handoff/work lock.

Out of scope: raw HTML block `details/div` rendering, Math, Mermaid clickable/EOF, MyGo
soft-wrap quote border, real-window manual matrix.
