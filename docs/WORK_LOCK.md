# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (issues #18–#22)
- Issue: #18, #19, #20, #21, #22
- Branch: main
- Worktree path: /home/nikki/Documents/go/paper
- Scope: image rendering polish — HTML img attributes/alignment and HTML-block images (#18),
  inactive table-cell images (#19), inline mixed Markdown/HTML images (#20), and verifier
  review fixes (#21, #22). Parallel workers used separate worktrees under
  /home/nikki/Documents/go/paper-wt/issue-{18,19,20,21,22}; integrated commits e65a34f,
  1e0a437, 098bd3a, a411fa6, 519168a pushed to main/main on 2026-12-24; issues #18–#22 closed.
- Released at: 2026-12-24 (Asia/Shanghai); real-window manual verification and optional
  branch/worktree cleanup remain.

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
