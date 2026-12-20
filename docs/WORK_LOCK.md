# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: none
- Issue: none (complete editing kernel and Typora shortcut alignment finished)
- Branch: main
- Worktree path: /home/nikki/Documents/go/paper
- Scope: none (full inline formatting, Typora shortcuts, Source Code Mode, editing commands, table clip fix, tests, docs and real-window screenshots committed locally)
- Released at: 2026-12-20 (Asia/Shanghai)
- Expected handoff: claim this lock before the next edit session

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
