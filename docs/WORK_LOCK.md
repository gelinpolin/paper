# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: none
- Issue: none (deferred cleanup batch 1 resolved; docs/issues/0009-deferred-items.md)
- Branch: main (feat/deferred-items merged)
- Worktree path: /home/nikki/Documents/go/paper
- Scope: deferred cleanup batch 2 may be claimed by the next session
- Released at: 2026-12-19 (Asia/Shanghai)
- Last owner: autonomous deferred-items session

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
