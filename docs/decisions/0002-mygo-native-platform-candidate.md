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

## Verification (2026-12-12; re-evaluated 2026-12-13 for v1.0.0-beta.12)

The audit required by this ADR was performed: `docs/research/MYGO_EDITOR_AUDIT.md`.

- **Version: pin `github.com/egoist/mygo v1.0.0-beta.12` for M0, and move to `v1.0.0` when it
  ships.** The first pass chose `v0.11.1` as the newest stable release with `SetBlocks`; beta.12,
  published 2026-12-12, replaces the immediate-mode UI engine with the retained, signal-based
  1.0 engine (`docs/ui/migration.md`, plus `mygo migrate-ui`). The editor primitives are
  unchanged — `Buffer` API identical plus `EditWithLineEndings`, same `Replacement`/`Block`/
  `LineStyle` semantics (their `Content` callbacks lose the `*ui.Context` argument), same
  live-preview example logic, same test results on this host — while the shell API differs.
  Since the repository has no code, starting on the engine that 1.0 keeps is cheaper than
  writing a shell that 1.0 removes.
- **Constraint that keeps the beta safe:** only the app-shell package may import `ui`, `style` or
  `editor.View`; `markdown` and `projection` stay independent of the UI generation. A bump, or a
  fallback to v0.11.1, then touches one file.
- `v0.10.0` has no `SetBlocks`/`Block`, so it remains unusable for this product.
- Verified as usable primitives: `editor.Buffer` (UTF-8 byte offsets, per-line line endings,
  undo/redo, `Transact`), `Selection`, IME composition with undo grouping,
  `SetReplacements`, `SetBlocks`, `SetLineStyles`, viewport-bounded layout, and headless
  `ui.Render`.
- New in beta.12 and relevant: `EditWithLineEndings`, which lets an edit carry the line ending of
  the lines it inserts or replaces — direct support for the "never silently rewrite" invariant.
- Remaining unknowns are interaction-level, not API-level: reveal granularity, copy semantics,
  and composition inside a replacement. They are listed in the audit (§8) and are the subject of
  the M0 spike, not a reason to reopen this decision.
