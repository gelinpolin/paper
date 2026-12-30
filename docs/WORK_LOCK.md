# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (heading Backspace prefix fix, reviewer rounds, tests and docs)
- Issue: owner-reported fatal bug: clearing heading text left hidden `#` markers unreachable by Backspace; Typora at-content-start Backspace clears all hashes (no GitHub Issue filed)
- Branch: main (base `e06ac72`; all current changes are uncommitted in the working tree)
- Worktree path: /path/to/paper
- Scope: `internal/editing/commands.go` + tests, `internal/markdown/markdown.go` + test (heading opening marker includes tab separator), `internal/projection/projection.go` + test (empty/tab heading reveal on line), `internal/shell/input.go` + `internal/shell/shell_test.go` (single-caret live-preview Backspace interception, multi-cursor/source-mode guards, container/CRLF/undo tests), and state docs (`CHANGELOG.md`, `docs/{PROJECT_STATE,HANDOFF,TESTING,WORK_LOCK}.md`).
- Released at: 2026-12-30 (Asia/Shanghai); no active writer. All uncommitted changes must be preserved; do not reset/clean/overwrite without owner approval. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
