# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-13 (Asia/Shanghai)
- Agent role: Developer, implementing issue #1 (the Architect sessions before it planned M0)
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `main`
- Remote: `main` → `https://github.com/gelinpolin/paper.git` (private)
- Related Issue / PR: [gelinpolin/paper#1](https://github.com/gelinpolin/paper/issues/1)

## Outcome

- Completed: the M0 spike end to end.
  - `go.mod` pinning `github.com/egoist/mygo v1.0.0-beta.12`, no other direct dependency.
  - `internal/markdown`: MyGo parser → nodes with delimiter-inclusive byte ranges (headings,
    strong, emphasis, code, links, bullets). No MyGo type escapes the package.
  - `internal/projection`: pure `Build(doc, selections, mode)`; three reveal modes.
  - `internal/document`: open/save/edit; per-line line endings kept; atomic save.
  - `internal/editing`: `ToggleEmphasis` as one undo step.
  - `internal/shell`: the only package importing `ui`/`style`/`editor.View`; Effect-driven
    projection, Cmd+S, Cmd+B, status bar.
  - `main.go`: one window, one file from `os.Args`.
  - Tests: span precision, round-trip fidelity, save, undo, caret stepping, reveal comparison,
    and a boundary test that fails if the UI boundary is crossed.
- Partially completed: AC-7's "vertical movement across a hidden line" cannot arise in M0,
  because nothing hides a whole line yet (no blocks); it belongs with M2 tables/images.
- Verified by the human on 2026-12-13: composing 你好 before and after a `**` marker, then
  undoing, drops no characters — AC-9. **M0 is complete: 11 of 11 criteria.**
- Not started: M1; its first slice is drafted at `docs/issues/0002-m1-inline-runs.md`.

## Evidence

- Files changed:
  - `go.mod`, `go.sum`, `main.go`
  - `internal/markdown/markdown.go` (+ test)
  - `internal/projection/projection.go` (+ test)
  - `internal/document/document.go` (+ test)
  - `internal/editing/emphasis.go` (+ test)
  - `internal/shell/shell.go` (+ test)
  - `internal/boundary/boundary_test.go`
  - `docs/decisions/0004-live-preview-reveal.md` (new)
  - `docs/ARCHITECTURE.md`, `docs/PROJECT_STATE.md`, `docs/ROADMAP.md`, `docs/HANDOFF.md`
- Commands actually run (and results):
  - `go mod tidy` → added MyGo's indirect dependencies only
  - `go build ./...` → clean
  - `go vet ./...` → clean
  - `gofmt -l .` → clean
  - `go test ./...` → `ok` for boundary, document, editing, markdown, projection, shell
  - `go build -o /tmp/paper-app . && timeout 6 /tmp/paper-app /tmp/paper-smoke.md` → the window
    ran until the timeout killed it (`exit=124`), with no stderr
  - window screenshot of `# Smoke` + `A **bold** word.` + `- item`: heading shown large with its
    `# ` visible while the caret was on it, bold and bullet markers hidden on the other lines
- Test results: all packages pass; no test asserts row counts or pixel metrics, so host fonts do
  not affect the suite.
- Manual checks done: AC-9, composing `你好` before and after a `**` marker with a real Chinese
  IME then undoing it — no dropped characters (reported by the owner, 2026-12-13).

## Working Tree

- `git status --short --branch` after the session commit: `## main`, clean.
- Committed: the tip of `main`; not pushed.
- Untracked files: none.
- Any user changes that must be preserved: none observed before this session.

## Decisions and Risks

- New decisions: ADR 0004 — inline syntax reveals span by span; line and block reveal implemented
  and rejected; copy keeps source markers for now.
- Known limitations:
  - Copy includes Markdown markers (M1 decision).
  - Images are parsed but not projected.
  - Trailing ATX hashes are hidden, but a heading's inner content gets no inline styling (M1).
- Risks:
  - The pin is a beta; the shell boundary keeps a bump to `v1.0.0` to one package.
  - The IME path in the window is untested; the editor's composition behaviour is only covered
    upstream, headlessly.

## Exact Next Action

Approve `docs/issues/0002-m1-inline-runs.md`, create it on GitHub as `enhancement`, close issue #1
(M0), and implement the new issue in a Developer session.

## Work Lock

- Owner: none
- Issue: #1
- Branch/worktree: `main`
- Lock released? Yes (free)
