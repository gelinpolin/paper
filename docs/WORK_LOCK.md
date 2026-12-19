# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: LOCKED
- Owner Session / Agent: autonomous table drag/scroll session
- Issue: docs/issues/0011-table-drag-scroll.md
- Branch: feat/table-drag-scroll
- Worktree path: /home/nikki/Documents/go/paper
- Scope: Table row/column drag reorder, column resize, horizontal inner scroll
- Started at: 2026-12-19 23:05 (Asia/Shanghai)
- Expected handoff: tested and merged into main

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
