# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root session (HTML/CSS rendering extension, 2026-12-22)
- Issue: none (owner direct task: extend HTML inline/block with basic CSS)
- Branch: main
- Worktree path: /home/nikki/Documents/go/paper
- Scope: released after implementation, tests and docs (ADR 0032, PROJECT_STATE, HANDOFF); all changes remain uncommitted on main
- Released at: 2026-12-22 (Asia/Shanghai)
- Expected handoff: claim this lock before the next edit session

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
