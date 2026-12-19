# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: none
- Issue: none (kernel completion resolved; docs/issues/0008-kernel-completion.md)
- Branch: main (feat/kernel-completion merged)
- Worktree path: /home/nikki/Documents/go/paper
- Scope: kernel completion follow-ups may be claimed by the next session
- Released at: 2026-12-19 (Asia/Shanghai)
- Last owner: autonomous kernel completion session

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
