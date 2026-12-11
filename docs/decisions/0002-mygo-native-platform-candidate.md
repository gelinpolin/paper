# ADR 0002: MyGo Native UI as Initial Platform Candidate

- Status: Accepted as candidate; capability audit required
- Date: 2026-12-11

## Context

The project is intended to be a native Go desktop application. MyGo provides a Go Native UI framework and an editor package with candidate primitives for text buffers, selections, replacements, blocks, line styles and viewport-oriented editing.

## Decision

Use MyGo Native UI as the initial platform candidate. Reuse its existing editor capabilities where verified. Keep Markdown parsing and source-projection logic independent of MyGo packages.

## Consequences

- The first milestone must validate MyGo's real cursor, selection, IME, undo/redo and replacement behavior.
- Do not fork or patch MyGo speculatively.
- If a necessary capability is missing, document an adapter, upstream contribution or replacement option in a new ADR.
- The architecture must avoid leaking MyGo types through the Markdown parser API.
