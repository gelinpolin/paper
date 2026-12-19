# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: LOCKED
- Owner Session / Agent: lead session (code syntax highlighting)
- Issue: docs/issues/0007-code-syntax-highlighting.md (GitHub issue not created)
- Branch: feat/code-syntax-highlighting
- Worktree path: /home/nikki/Documents/go/paper
- Scope: implement code syntax highlighting for fenced code blocks, tests and docs
- Started at: 2026-12-19 18:10 (Asia/Shanghai)
- Expected handoff: independent review, then merge decision by owner

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
