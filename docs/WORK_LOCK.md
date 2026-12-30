# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (`a15ab5a` heading Backspace review follow-up, marker dedupe, regression tests and docs)
- Issue: owner-requested `agents/reviewer.md` re-review of commit `a15ab5a` (source-exact heading Backspace behavior; no GitHub Issue filed)
- Branch: main (base `a15ab5a`; reviewer follow-up changes just committed on `main`)
- Worktree path: /path/to/paper
- Scope: `internal/markdown/markdown.go` + test (unique empty-heading markers; no duplicate closing detection from opening prefix), `internal/projection/projection_test.go` (`TestEmptyHeadingRevealsAcrossContainers`), `internal/shell/shell_test.go` (`TestHeadingBackspaceContainerAndTabFlow`), and state docs (`docs/{HANDOFF,PROJECT_STATE,TESTING,WORK_LOCK}.md`).
- Released at: 2026-12-31 (Asia/Shanghai); no active writer. Worktree clean after commit. Do not reset/clean/overwrite without owner approval. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
