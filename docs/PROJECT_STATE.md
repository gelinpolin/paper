# Project State — Canonical Snapshot

> This file is the durable handoff point between sessions. Keep it concise, factual and current. Update it at the end of every meaningful work session.

## Identity

- Project: Native Source-First Markdown editor (working title TBD)
- Product model: Typora-style Live Preview; Markdown source is the only authoritative document.
- UI platform: MyGo Native UI candidate; exact compatibility still needs repository audit.
- Last verified: 2026-12-11 (initial planning kit; no repository implementation has been verified by this document).

## Current Status

- Overall phase: Project setup / feasibility research
- Active milestone: M0 — Feasibility and editor spike
- Active GitHub Issue: None confirmed
- Active branch: Unknown — verify with `git status --short --branch`
- Working tree: Unknown — verify before work
- Current work owner: None

## Confirmed Decisions

1. Markdown source is the single source of truth.
2. The product follows Typora-style Live Preview, not a Notion-style canonical rich-text model.
3. MyGo Native is the initial platform candidate; its actual editor APIs must be audited before committing to implementation details.
4. AI work is coordinated through Issues, repository documents and handoffs, not chat history alone.

## Next Action

Run the MyGo Native Editor Capability Audit. Verify the exact dependency version and inspect Buffer, selections, IME, undo/redo, replacements, blocks, line styles, viewport layout and update semantics. Write findings to `docs/research/MYGO_EDITOR_AUDIT.md` and update this file only after evidence is collected.

## Blockers / Unknowns

- Repository URL and default branch: not recorded.
- Exact MyGo version: not verified.
- DSH profile / UI mode: user-specific; use the installed version's help and selected Workspace.
- GitHub access method (`gh` CLI or connector): not verified.
- MyGo hidden-range cursor/selection/IME behavior: not yet proven.

## Last Session Handoff

See `docs/HANDOFF.md`. Replace its template after the first real work session.
