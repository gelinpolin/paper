# Project State — Canonical Snapshot

> This file is the durable handoff point between sessions. Keep it concise, factual and current.
> Update it at the end of every meaningful work session.

## Identity

- Project: Native Source-First Markdown editor (working title TBD)
- Product model: Typora-style Live Preview; Markdown source is the only authoritative document.
- UI platform: **MyGo Native UI, pinned `github.com/egoist/mygo v1.0.0-beta.12`** for M0, to be
  moved to `v1.0.0` when it ships (audited; the 1.0 retained/signal engine).
- Parser: **MyGo `ui/markdown/parser`, behind the local `markdown` package** (ADR 0003).
- Last verified: 2026-12-13, bootstrap/architecture audit and the v1.0.0-beta.12 re-evaluation.

## Current Status

- Overall phase: Bootstrap complete → first spike not started.
- Active milestone: M0 — Feasibility and editor spike.
- Active GitHub Issue: **none created**; draft ready at `docs/issues/0001-m0-live-preview-spike.md`
  and awaiting approval.
- Active branch: `main`.
- Working tree: clean; this session's documentation is the tip commit of `main` (not pushed).
- Current work owner: none. `docs/WORK_LOCK.md` is free.
- Code: **no `go.mod`, no Go source yet.** The repository contains only process documents.

## Confirmed Decisions

1. Markdown source is the single source of truth (ADR 0001).
2. Typora-style Live Preview, not a canonical rich-text model (ADR 0001, `docs/PRODUCT.md`).
3. MyGo Native UI is the platform; verified against v0.11.1 and v1.0.0-beta.12 (ADR 0002
   verification section). The M0 pin is beta.12 because 1.0 replaces the UI engine and we have no
   code to migrate; the product baseline waits for `v1.0.0`.
4. Exactly one package (the app shell) may import `ui`, `style` or `editor.View`; `markdown` and
   `projection` stay independent of the UI generation.
5. Markdown parsing uses MyGo's source-preserving parser behind a local boundary; Goldmark is not
   a runtime dependency (ADR 0003, proposed — accepted after the M0 spike).
6. Canonical coordinate is the UTF-8 byte offset; the only other coordinate the app owns is the
   line index (`docs/ARCHITECTURE.md` §4).
7. AI work is coordinated through Issues, repository documents and handoffs, not chat history.

## What the audit established (do not re-litigate without new evidence)

- MyGo supplies every primitive M0 needs: `Buffer` (byte offsets, per-line endings,
  undo/redo/`Transact`, `Snapshot`/`Version`), `Selection`, IME composition with undo grouping,
  `SetReplacements`, `SetBlocks`, `SetLineStyles`, viewport-bounded layout, headless `ui.Render`.
- `SetBlocks` exists only from v0.11.1; v0.10.0 lacks it.
- v1.0.0-beta.12 replaces the immediate-mode `ui` engine with a retained, signal-based one. The
  editor API is unchanged (Buffer identical plus `EditWithLineEndings`; same `Replacement`,
  `Block`, `LineStyle` semantics; same editor test results on this host). Only the shell API moved.
- `go list -m …@latest` still resolves to v0.11.1, because a pre-release sorts below stable —
  pin the beta explicitly.
- Replacements keep the source bytes; carets step over them as one character; an empty range costs
  no step. `Content` is one row high; anything taller must be a `Block`.
- MyGo's parser returns byte ranges **including delimiters**, decoded text, and `Open`/`Pending`
  for incomplete input. Its CommonMark 0.31.2 and GFM spec tests pass on this host.
- Goldmark cannot provide delimiter ranges, so it cannot drive projection.

Evidence: `docs/research/MYGO_EDITOR_AUDIT.md`, `docs/research/MARKDOWN_ENGINE_RESEARCH.md`.

## Next Action

Get approval for `docs/issues/0001-m0-live-preview-spike.md`, then run it as written: create
`go.mod` pinning `github.com/egoist/mygo v1.0.0-beta.12`, build the single-file Live Preview
window, and record the reveal-granularity and copy-semantics observations in an ADR.

## Blockers / Unknowns

- **Module path**: `github.com/gelinpolin/paper`, derived from the git remote
  (`https://github.com/gelinpolin/paper.git`, private, issues enabled, no issues, no milestones).
  Record it in `go.mod` when the spike starts; confirm before any push.
- **Reveal granularity** (Typora-block vs caret-line vs span-adjacent) is unverified: M0 decides.
- **Copy semantics** (source with markers vs rendered text) is undecided: decide before M1.
- **Composition inside a replacement** has no upstream test: M0 must try it with a real IME.
- **Beta churn**: beta.12 is one day old at the time of writing and betas land near-daily. The
  shell-adapter boundary is what makes a bump cheap; the product baseline waits for `v1.0.0`.
- **GTK 3 at runtime**: this Linux host has a display but no GTK 3 development headers;
  `go build`/tests work, but running the window is unverified here.
- GitHub: `gh` is installed and authenticated as `gelinpolin`. The repository exists and is
  private. No issue has been created, per project rules.

## Last Session Handoff

See `docs/HANDOFF.md`.
