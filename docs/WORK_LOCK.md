# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root session (commit and push ADR 0033 Phase 1)
- Issue: none (owner request: commit and push)
- Branch: main
- Worktree path: /home/nikki/Documents/go/paper
- Scope: released after Phase 1 implementation, tests, docs and verification were committed and pushed to main/main (2026-12-22)
- Released at: 2026-12-22 (Asia/Shanghai)
- Expected handoff: claim this lock before the next edit session; real-window Linux visual check pending

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
