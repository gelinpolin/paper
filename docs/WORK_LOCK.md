# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (2027-01-02 lazy asynchronous workspace file tree fix; ADR 0053)
- Issue: owner-requested fix for slow startup with large workspace folders such as `~` (no GitHub Issue filed)
- Branch: main (base `c453eec`; working tree changes uncommitted)
- Worktree path: /path/to/paper
- Scope: `internal/shell/{filetree.go,shell.go,preferences.go}`, `internal/workspace/workspace.go`, related tests in `internal/shell`, `internal/workspace`, `workspace_watch_test.go` and `workbench_test.go`, plus docs (`docs/decisions/0053-lazy-async-file-tree.md`, ADR 0036/0041/0049 amendments, `CHANGELOG.md`, `docs/{ARCHITECTURE,TESTING,PROJECT_STATE,HANDOFF,WORK_LOCK}.md`).
- Released at: 2027-01-02 (Asia/Shanghai); no active writer. Worktree has uncommitted changes that must be preserved; do not reset/clean/overwrite without owner approval. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
