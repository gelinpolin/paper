# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (heading Backspace source-edit correction, tests and docs)
- Issue: owner-reported bug: clearing heading text left hidden `#` markers unreachable; after implementing one-Backspace prefix removal, owner rejected it because Paper has no parsed heading block tags — Backspace must delete source characters one at a time (no GitHub Issue filed)
- Branch: main (base `c789b6f`; all current changes are uncommitted in the working tree)
- Worktree path: /path/to/paper
- Scope: keep `markdown.go` tab separator markers, `projection.go` empty/tab heading reveal, projection/markdown tests; remove `editing.BackspaceHeadingPrefix`, shell Backspace interception and their tests; update `internal/shell/shell_test.go` for character-by-character deletion; sync state docs (`CHANGELOG.md`, `docs/{PROJECT_STATE,HANDOFF,TESTING,WORK_LOCK}.md`).
- Released at: 2026-12-30 (Asia/Shanghai); no active writer. All uncommitted changes must be preserved; do not reset/clean/overwrite without owner approval. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
