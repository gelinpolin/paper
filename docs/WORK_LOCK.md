# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: LOCKED
- Owner Session / Agent: autonomous kernel completion session
- Issue: docs/issues/0007-code-syntax-highlighting.md + kernel limit cleanup
- Branch: feat/kernel-completion
- Worktree path: /home/nikki/Documents/go/paper
- Scope: resolve documented Markdown kernel limitations and deferred polish
- Started at: 2026-12-19 18:36 (Asia/Shanghai)
- Expected handoff: reviewed and merged into main

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
