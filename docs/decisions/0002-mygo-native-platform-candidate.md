# ADR 0002: MyGo Native UI as Initial Platform Candidate

- Status: Accepted — capability audit completed 2026-12-12 against MyGo v0.11.1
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

## Verification (2026-12-12)

The audit required by this ADR was performed: `docs/research/MYGO_EDITOR_AUDIT.md`.

- **Chosen version, to be pinned in `go.mod`: `github.com/egoist/mygo v0.11.1`**
  (module `go` directive `1.27.3`).
  `v0.10.0` has no `SetBlocks`/`Block`; `v1.0.0-beta.11` changes `Block.Content` and other
  APIs. `v0.11.1` is the newest stable release with the block primitive the product needs.
- Verified as usable primitives: `editor.Buffer` (UTF-8 byte offsets, per-line line endings,
  undo/redo, `Transact`), `Selection`, IME composition with undo grouping,
  `SetReplacements`, `SetBlocks`, `SetLineStyles`, viewport-bounded layout, and headless
  `ui.Render`.
- Remaining unknowns are interaction-level, not API-level: reveal granularity, copy semantics,
  and composition inside a replacement. They are listed in the audit (§8) and are the subject of
  the M0 spike, not a reason to reopen this decision.
