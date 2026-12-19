# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: none
- Issue: none
- Branch: main
- Worktree path: /home/nikki/Documents/go/paper
- Scope: none (math rendering research merged into local main; recommendation awaits approval)
- Released at: 2026-12-19 23:58 (Asia/Shanghai)
- Expected handoff: claim this lock before the next edit session

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
