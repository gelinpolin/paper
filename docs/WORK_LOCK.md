# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: LOCKED
- Owner Session / Agent: autonomous deferred-items session
- Issue: docs/issues/0009-deferred-items.md
- Branch: feat/deferred-items
- Worktree path: /home/nikki/Documents/go/paper
- Scope: first batch of deferred item removal (parse reuse, table interactions, raw HTML img)
- Started at: 2026-12-19 21:30 (Asia/Shanghai)
- Expected handoff: reviewed, tested and merged into main

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
