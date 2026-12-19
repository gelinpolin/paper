# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: LOCKED
- Owner Session / Agent: autonomous Mermaid interaction session
- Issue: docs/issues/0010-mermaid-interaction.md
- Branch: feat/mermaid-interaction
- Worktree path: /home/nikki/Documents/go/paper
- Scope: Mermaid responsive fit, inline zoom/pan controls and full-screen viewer
- Started at: 2026-12-19 22:40 (Asia/Shanghai)
- Expected handoff: tested and merged into main

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
