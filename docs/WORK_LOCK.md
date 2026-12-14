# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: released by `mermaid-preview` after the M5b/M5c commit
- Issue: `docs/issues/0006-mermaid-preview.md` / gelinpolin/paper#10
- Branch: `feat/mermaid-preview`
- Worktree path: `/home/nikki/Documents/go/paper-mermaid-preview`
- Scope: M5b/M5c implemented and committed; review and the M5d real-window matrix are next.
- Started at: 2026-12-14T18:10:00+08:00
- Expected handoff: review the commit, run the M5d manual checks, then merge into `main`.

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
