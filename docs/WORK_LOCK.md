# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: LOCKED
- Owner Session / Agent: autonomous inline HTML baseline session
- Issue: docs/issues/0013-inline-html-script.md
- Branch: feat/inline-html-script
- Worktree path: /home/nikki/Documents/go/paper
- Scope: Native sup/sub baseline rendering for simple inline pairs
- Started at: 2026-12-19 23:55 (Asia/Shanghai)
- Expected handoff: tested and merged into main

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
