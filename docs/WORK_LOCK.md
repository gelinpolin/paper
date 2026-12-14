# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: none
- Issue: none
- Branch: `feat/mermaid-preview`
- Worktree path: `/home/nikki/Documents/go/paper-mermaid-preview`
- Scope: M5b/M5c and the integration-review fixes are committed; re-review and the M5d real-window
  matrix are next.
- Started at: —
- Expected handoff: re-review the fix commit, run the M5d manual checks, then merge into `main`.

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
