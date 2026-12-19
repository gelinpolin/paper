# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: LOCKED
- Owner Session / Agent: autonomous math rendering session
- Issue: docs/issues/0015-math-rendering.md
- Branch: feat/math-rendering
- Worktree path: /home/nikki/Documents/go/paper
- Scope: Untie-backed math rendering (display and inline formula support)
- Started at: 2026-12-20 00:15 (Asia/Shanghai)
- Expected handoff: tested and merged into main

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
