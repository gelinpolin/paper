# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-14 04:40 (Asia/Shanghai)
- Agent role: Lead orchestration; Developer and Reviewer subagents for M2's outline/find/replace
  slice; the lead merged after three review rounds
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `main`
- Related Issue / PR: no new GitHub issue; #2 is closed and #9 remains open only for its manual
  crash-recovery check.

## Outcome

- Completed **M2's final slice**:
  - Outline sidebar (220 DIP, surface, right border) listing ATX/setext/CJK headings with level
    indentation and an empty state; hidden by default, status switch + Cmd+Shift+O.
  - Labels come from the parsed heading nodes: syntax marker ranges masked, image alt, entities
    decoded, bare URLs/emails kept; no source writes.
  - Click scrolls the heading to the top, highlights it, keeps the caret/selection/buffer/modified
    state and focuses the editor; keyboard browsing keeps the sidebar focused; hiding returns the
    keyboard; same-frame updates after edits.
  - The editor's built-in find/replace bar is verified: Cmd+F/Cmd+Alt+F (Ctrl+H fallback), query and
    matches, one replace and Replace All as one undo, Escape closes/refocuses.
  - Screenshot `docs/images/m2-outline.png`; ADR 0015.
- Review rounds: label masking (byte-count heuristic deleted real text), markerless bare links
  (deleted), hide-focus edge; final Approve.

## Evidence

- Commits merged into `main`:
  - `7c739ff` feat: add the outline sidebar and the find/replace check
  - `cfa2c4f` fix: address the M2 outline review
  - `0a59409` fix: keep bare links in the outline and return the keyboard on hide
  - `1f47b3d` Merge branch `feat/m2-outline`
- Files: `internal/markdown/outline.go` + test, `internal/shell/shell.go`,
  `outline_test.go`, `find_test.go`, `docs/decisions/0015-outline-and-find-replace.md`,
  `docs/images/m2-outline.png`.
- Commands: gofmt clean; build; vet; `go test -count=1 ./...` all 8 packages ok; `-race` all ok;
  new tests `-count=5` ok; screenshot reproducible; no `main.go`/`recovery`/`go.mod`/fixture changes.

## Working Tree

- `git status --short --branch`: `## main` plus the owner's `M all-features.md` (the `asdasdas`
  line; backup at `/tmp/owner-all-features.patch`, preserved and not committed).
- Pushed: yes (`1f47b3d`).
- Untracked files: none; `paper` is ignored.

## Decisions and Risks

- ADR 0015: outline derivation/labels, scroll/selection, default hidden, toggle, find/replace, and
  the limits (repeat-click equal-signal guard, line-keyed rows, session-only visibility, flat
  accessibility, hide-focus with the find bar open, narrow status elision).
- **Deferred MyGo visual gaps** (owner-marked 2026-12-14, not blocking): soft-wrap quote indent and
  quote text color; both need a MyGo change/fork, recorded in ROADMAP and ADR 0011.
- **K2 limits** remain as recorded in ADRs 0013/0014 (no image title, narrow clipping, raw HTML
  blocks, no HTML images, no mark highlight).
- Risk: preserve the owner's uncommitted `all-features.md`; verify it after every merge.

## Exact Next Action

M3: correctness corpus and fuzz/property tests, incremental-parsing evaluation with a conservative
fallback, projection/layout cache invalidation, and large-document benchmarks. Then audit the
remaining M4 items (math/Mermaid, accessibility depth, CI) and either implement or explicitly defer
them.

## Work Lock

- Owner: none
- Issue: #9 (manual check only)
- Branch/worktree: `main`
- Lock released? Yes (free)
