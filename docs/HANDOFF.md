# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-14 18:50 (Asia/Shanghai)
- Agent role: Developer (M5b/M5c), delegated by the lead
- Workspace / repository path: `/home/nikki/Documents/go/paper-mermaid-preview` (worktree)
- Branch: `feat/mermaid-preview`, based on `0a85b4b` plus the M5a renderer commit `d25d0f2`;
  this session's M5b/M5c commit is `e3315f3`
- Related Issue: [`docs/issues/0006-mermaid-preview.md`](issues/0006-mermaid-preview.md) /
  [#10](https://github.com/gelinpolin/paper/issues/10)

## Outcome

- Implemented the end-to-end Mermaid preview slice (M5b/M5c); Markdown source stays authoritative
  and byte-identical.
  - `markdown`: Mermaid language detection (trim/case-insensitive first info word),
    `Node.Code` with container prefixes stripped, `Node.Open`; an open fence's last line is code,
    not a closing fence.
  - `projection`: `projection.Diagram` (line, first/last, hidden range, inner range, language,
    renderer input, reveal state); the whole fence hides while no selection touches a block line
    and reveals exactly as written; a closing fence at EOF without a newline stays source-only.
  - `shell`: one lazily started worker, engine created off the UI thread, parsed `*ui.SVG` LRU
    cache (source hash + theme + font, entry-bound renderer name@version), coalesced queued
    renders and one coalesced posted refresh, stale-result guard, palette theme boundary, stacked
    `Above` block, conditional click shield while revealed, 640-DIP width cap, 55% viewport height
    clamp, 96-DIP placeholder, 64-DIP error card, editable-source fallback on renderer failure.
  - `editing`: rendered copy (Cmd/Ctrl+C) keeps a Mermaid block's full fenced source; source copy
    stays byte-exact.
  - `boundary`: a test that only `internal/mermaid` imports goja.
- Tests, screenshots and docs updated; the commit is `e3315f3` on `feat/mermaid-preview`; no push,
  merge or PR. M5d (real-window CJK IME, dark, narrow, large-diagram and screen-reader checks) remains open.

## Evidence

- Commands (all executed in the worktree):
  - `gofmt -l .` — no output
  - `go build ./...` — ok
  - `go vet ./...` — ok
  - `go test -count=1 ./...` — all packages ok (`mermaid` 1.3 s, `shell` 1.8 s)
  - `go test -race -count=1 ./internal/shell ./internal/projection` — both ok (12.9 s / 6.2 s)
  - `PAPER_SCREENSHOT=1 go test ./internal/shell -run TestMermaidScreenshot` — ok
- Headless evidence: `docs/images/m5-mermaid-block.png` (source hidden, CJK flowchart),
  `docs/images/m5-mermaid-revealed.png` (source below the still-visible diagram),
  `docs/images/m5-mermaid-dark.png` (dark palette).
- Measured layout: window 900×700, editor viewport 671 DIP; a 200×100 SVG shows at 200×100 DIP; a
  1000×2000 SVG fits to 184.5×369.05 DIP (55% clamp) with its aspect ratio kept; placeholder 96,
  error card 64.

## Working Tree

- `git status --short --branch`: `feat/mermaid-preview` plus the M5b/M5c commit; no unrelated
  changes, no untracked leftovers.
- Pushed: no. Merged: no. PR: none.
- The owner's `all-features.md` is unchanged in this worktree.

## Decisions and Risks

- ADR 0018 and `docs/research/MERMAID_BLOCK_SPIKE.md` were followed: `Above: true`, conditional
  click shield only while revealed, height clamp, and the EOF-without-newline source-only fallback.
- Live update is immediate and asynchronous; no debounce. The worker serializes renders, queued
  renders for the same block coalesce to the latest source, and the UI never waits. A debounce can
  be added in M5d only if profiling shows churn.
- Renderer failures that a card cannot explain reveal the source below the card; syntax errors keep
  the source one press away. Raw goja/Pele strings never reach a frame.
- `all-features.md` contains Mermaid blocks, so mounting the whole fixture now renders diagrams;
  `TestCtrlClickOpensEveryLinkInFixture` waits for them before measuring click geometry.
- Risk: Pele's mindmap/timeline layout quirks are inherited; Mermaid fidelity follows Pele's
  Mermaid 12.1.0 target. A narrow window letterboxes a wide diagram in the text column (the block height keeps the 640-DIP fit).

## Exact Next Action

Review the M5b/M5c commit against ADR 0018, the block spike and issue #10; then run the M5d
real-window matrix in `docs/TESTING.md` (CJK IME in a block, dark mode, narrow window, large
diagram, real pointer click/shield, screen-reader label). After review, merge
`feat/mermaid-preview` into `main`; do not push from this worktree.

## Work Lock

- Owner: `mermaid-preview` (Developer subagent)
- Issue: M5 / #10
- Branch/worktree: `feat/mermaid-preview` / `/home/nikki/Documents/go/paper-mermaid-preview`
- Lock released? No — the worktree is handed off with the commit; release when the next writer
  takes over.
