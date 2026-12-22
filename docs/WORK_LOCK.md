# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root session (production-readiness batch; docs worker finished documentation update in parallel worktree)
- Issue: none (owner request: production-readiness batch; docs/project update delegated to worker)
- Branch: feat/docs-project (based on local main c182105)
- Worktree path: /home/nikki/Documents/go/paper-wt/docs-project
- Scope: README.md, docs/INSTALL.md, mygo.json, THIRD_PARTY_NOTICES.md, docs/TESTING.md, docs/PROJECT_STATE.md, docs/ROADMAP.md, docs/HANDOFF.md, docs/WORK_LOCK.md; completed and verified
- Parallel worktrees used: feat/file-lifecycle, feat/filetree-settings, feat/image-management, feat/table-keyboard, feat/export-eof, feat/htmlcss-more, feat/packaging (merged into local main through c182105); feat/docs-manual and feat/export-menu remain pending root integration
- Released at: 2026-12-22 (Asia/Shanghai)
- Expected handoff: root reviews/merges feat/docs-project with feat/docs-manual and feat/export-menu, runs the pending real-window manual matrix and finalizes release/push if approved

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
