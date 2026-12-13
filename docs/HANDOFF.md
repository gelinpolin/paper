# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-13 23:05 (Asia/Shanghai)
- Agent role: Lead/architect orchestration; Developer and Reviewer subagents implemented and
  reviewed Markdown kernel K1 in an isolated worktree
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `main`
- Related Issue / PR: no new GitHub issue; the owner chose the kernel scope in chat. #2 is closed;
  #9 remains open only for its manual crash-recovery check.

## Outcome

- Completed:
  - **Markdown kernel K1 (block structure)**: quotes, nested lists, task items, setext headings
    and thematic breaks are parsed into the local `markdown` nodes and projected without touching
    the source.
  - Quotes hide their `>` prefixes outside and draw `│ ` per nesting level; reveal is block-level
    (ADR 0011). Nested unordered lists keep bullets and indentation; ordered markers stay source.
  - Task items draw `☐`/`☑`; ordered tasks keep their number (`1. ☐ x`); no toggling yet. Setext
    underlines hide/reveal while the heading style stays. Thematic breaks become a 17 DIP rule
    block.
  - CRLF is treated as a line ending for setext, tasks, ATX closing hashes and definitions; a
    whole-line marker wins over a bullet/task/quote marker on the same line, so `- ***`,
    `- [ ] ***` and `> ***` render one rule with no leftover source.
  - The corpus test reads `all-features.md`, checks the constructs, marker bounds, no overlapping
    replacements and an unchanged source.
  - Review verdict after the fix round: **Approve**.
- Not started: kernel K2 (images, HTML, hard breaks), then M2 find/replace and outline.

## Evidence

- Commit `1f3cd79` merges `feat/markdown-kernel-1`; its commits are `39bb74b` (implementation and
  tests), `4a94d4a` (ADR 0011) and `c9ab5aa` (CRLF, overlap, ordered tasks, definitions).
- Files changed:
  - `internal/markdown/markdown.go`, `quote.go`, `task.go`, `rule.go`, `definition.go`
  - `internal/projection/projection.go`
  - `internal/shell/shell.go` (rule blocks)
  - `internal/editing/copy.go` (task/quote fills, whole-line copy)
  - tests: `quote_test.go`, `task_test.go`, `setext_test.go`, `rule_test.go`, `list_test.go`,
    `crlf_test.go`, `corpus_test.go`, `definition_test.go`, `projection/blocks_test.go`,
    `shell/blocks_test.go`, `shell/copy_test.go`, updated copy tests
  - ADR 0007 (copy), ADR 0010 (definitions), ADR 0011 (block quote reveal)
  - `docs/PROJECT_STATE.md`, `docs/ROADMAP.md`, `docs/HANDOFF.md`
- Commands run (results):
  - `gofmt -l .` → clean
  - `go build ./...` → clean
  - `go vet ./...` → clean
  - `go test -count=1 ./...` → all 8 packages ok (including the owner's local `all-features.md`
    edit)
  - `go test -race -count=1 ./...` → all 8 packages ok
  - The K1 worktree also passed `-count=5` on the new tests and a headless `ui.Tester` render
    (`/tmp/k1-review2.png`).
- Test results: all packages pass; no assertion depends on host fonts or pixels. The owner's
  uncommitted `all-features.md` edit was preserved.

## Working Tree

- `git status --short --branch` after the merge: `## main` plus `M all-features.md` (the owner's
  local edit; not touched).
- Pushed: pending; `main` is ahead of the remote by the K1 merge and the docs commit.
- Untracked files: none; `paper` is ignored.
- Preserved: the owner's `all-features.md` edit.

## Decisions and Risks

- New decision: ADR 0011 — block quote reveal is block-level, and the quote bar is a `│ ` text run,
  not a continuous border.
- ADR 0007 now records the rendered copy for tasks, quotes and hidden setext/rule lines; ADR 0010
  records definitions inside quotes.
- Known limitations: lazy quote lines and rules inside quotes have no bar; task boxes are glyphs
  and do not toggle; a definition on a list item's first line is not detected; a fence/table as an
  item's first block loses that item's bullet/box because the whole-line marker wins.
- Risks: the overlap filter drops contained replacements by design; the corpus and projection tests
  pin the current behavior.

## Exact Next Action

Kernel K2, inline/media: project images (`![alt](src)` is parsed but not projected), HTML
blocks/inline, hard breaks and the remaining inline gaps; add the image block (a `ui.Image` under
the image line, relative path resolved against the document directory, decoded off the main thread
and cached by path). Keep the source-first contract and extend the `all-features.md` corpus. Then
return to M2's find/replace and outline.

## Work Lock

- Owner: none
- Issue: #9 (manual check only)
- Branch/worktree: `main`
- Lock released? Yes (free)
