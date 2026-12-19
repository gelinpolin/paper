# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: LOCKED
- Owner Session / Agent: autonomous image revalidation session
- Issue: docs/issues/0012-image-revalidation.md
- Branch: feat/image-revalidation
- Worktree path: /home/nikki/Documents/go/paper
- Scope: Image loader off-UI stat and same-size/same-mtime content revalidation
- Started at: 2026-12-19 23:35 (Asia/Shanghai)
- Expected handoff: tested and merged into main

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
