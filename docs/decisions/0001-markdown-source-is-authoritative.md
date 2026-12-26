# ADR 0001: Markdown Source Is the Single Source of Truth

- Status: Accepted
- Date: 2026-12-11

## Context

The product aims for a source-first Live Preview. Users expect ordinary Markdown files, visible syntax markers while editing, and reliable round-trip behavior. A canonical rich-text document model would risk discarding source-level choices such as delimiter spelling, whitespace and exact syntax form.

## Decision

The Markdown source buffer is the only authoritative document representation. Parser trees, syntax ranges, decorations, visual projections, layout and widgets are derived state. All editing commands modify the source buffer.

## Consequences

- Rendering cannot rewrite the source.
- Formatting actions must be translated into source edits.
- Source-to-visual mapping and hidden-marker navigation are core editor responsibilities.
- The parser may need CST/token/trivia information or side tables to preserve source details.
- Derived state must be rebuildable from source.

## Rejected Alternative

A rich-text AST as canonical storage with Markdown import/export. This is easier for some editing operations but does not satisfy the chosen source-first product requirement.
