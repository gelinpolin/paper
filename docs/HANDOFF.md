# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-14 06:10 (Asia/Shanghai)
- Agent role: Lead orchestration; Developer and Reviewer subagents for M4's audit, clipboard and
  accessibility fixes; the lead added the pure CI workflow and manual test matrix
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `main`
- Related Issue / PR: no new GitHub issue; #2 is closed and #9 remains open only for its manual
  crash-recovery check.

## Outcome

- Merged **M4**:
  - M3 cache/async audit: no projection/layout cache; the image loader's cache is keyed by the
    resolved path/data digest and its coalesced post refreshes the latest source. Held-decode
    moved/deleted/destination-changed and one-refresh tests.
  - Rich clipboard: a whole table copies as TSV (header/body, tabs, rows, CRLF/CR, empty/CJK
    cells, quote/list prefix excluded); partial selection keeps source; Cmd+Shift+C is
    byte-exact; a block image keeps its Markdown syntax.
  - Accessibility: outline tree named "Outline", rows carry levels 1–6; task names include their
    source text and state; image alt; find bar fields/buttons; tests.
  - Recovery fault injection: keeper write/clear failures, store failure, corrupt/stale copy,
    removed-file clean-exit refusal; no sleeps or permission tricks.
  - `.github/workflows/ci.yml` pure-package matrix (Ubuntu/macOS/Windows, Linux race) and
    `docs/TESTING.md` full UI/manual matrix.
- Review: M4 audit approved; clipboard fixes went through Request changes on the coalescing proof
  and table CRLF/EOF, then Approve. The coalescing test was mutation-proven against removing the
  posting guard.
- Math/Mermaid remain deferred by decision (no native renderer; ADR 0017). The source stays
  editable and valid.

## Evidence

- Commits merged into `main`:
  - `029f07b` test: audit M4 async images, clipboard, accessibility and recovery
  - `afa70fa` Merge branch `feat/m4-polish`
  - `b524c1d` fix: copy whole tables as TSV and name tasks by their text
  - `40e26e6` fix: prove refresh coalescing and keep table line endings
  - `64ad9f8` Merge branch `feat/m4-clipboard`
  - the lead's CI/manual docs follow in the next docs commit
- Files: `internal/editing/copy.go` + tests, `internal/shell/{shell.go,images_async_test.go,
  accessibility_test.go,rich_copy_test.go,task_internal_test.go}`, `internal/recovery/fault_test.go`,
  `main_test.go`, ADR 0017, `.github/workflows/ci.yml`, `docs/TESTING.md`.
- Commands: gofmt/build/vet clean; `go test -count=1 ./...` all 9 packages ok; `-race` all ok;
  changed tests `-count=5`; coalescing `-race -count=20`; pure CI commands pass locally; no
  main.go/go.mod/recovery production changes; owner fixture untouched.

## Working Tree

- `git status --short --branch`: `## main` plus the owner's `M all-features.md` (the `asdasdas`
  line; backup at `/tmp/owner-all-features.patch`, preserved and not committed).
- Pushed: yes (`64ad9f8`; docs/CI next).
- Untracked files: none; `paper` is ignored.

## Decisions and Risks

- ADR 0017: no cache; latest-source image refresh; TSV table copy; task names; recovery tests;
  math/Mermaid and full-UI CI deferred.
- ADR 0016: full parse per Apply; incremental parsing deferred until a versioned cache/guard.
- **Deferred MyGo visual gaps** remain (soft-wrap quote indent, quote text color; ADR 0011).
- Manual checks: real OS Ctrl/Cmd+click, IME, OS clipboard, crash recovery (#9), accessibility and
  the UI matrix on Linux/macOS/Windows; a full-UI CI runner is not set up.
- Risk: preserve the owner's uncommitted `all-features.md`; verify after every merge.

## Exact Next Action

The source-first native scope is complete. Run the two human checks (real Ctrl/Cmd+click and the
#9 crash-recovery pass) and the `docs/TESTING.md` matrix on the available desktop. A future goal can
take math/Mermaid (native renderer/dependency decision) or a full-UI CI runner; the pure CI matrix
is already in `.github/workflows/ci.yml`.

## Work Lock

- Owner: none
- Issue: #9 (manual check only)
- Branch/worktree: `main`
- Lock released? Yes (free)
