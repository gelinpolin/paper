# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session
- Issue: direct owner UX request (no GitHub issue created)
- Branch: main
- Worktree path: /home/nikki/Documents/go/paper
- Scope: ADR 0043 UX polish — local file links, link label colour, default-expanded tables,
  right-floated raw HTML images, and aligned document tab close/new icons. Code/tests commit
  `46589c6`; documentation commit follows and both are pushed to `main/main` on 2026-12-24.
- Released at: 2026-12-24 (Asia/Shanghai); real-window manual checks and the existing manual
  matrix remain pending.

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
