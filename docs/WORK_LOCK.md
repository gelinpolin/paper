# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: LOCKED
- Owner Session / Agent: autonomous headless UI CI session
- Issue: docs/issues/0014-headless-ui-ci.md
- Branch: ci/headless-ui-tests
- Worktree path: /home/nikki/Documents/go/paper
- Scope: Add headless UI test job to CI and document it
- Started at: 2026-12-20 00:10 (Asia/Shanghai)
- Expected handoff: tested and merged into main

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
