# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: none
- Issue: none
- Branch: feat/code-syntax-highlighting
- Worktree path: /home/nikki/Documents/go/paper
- Scope: none
- Started at: -
- Expected handoff: -

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
