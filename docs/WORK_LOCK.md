# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (MyGo v1.0.0-beta.16 → beta.19 upgrade, compatibility fixes and docs)
- Issue: owner natural-language request to update MyGo to the latest version (no GitHub Issue filed)
- Branch: main (base `c3bc423`; all current changes are uncommitted in the working tree)
- Worktree path: /path/to/paper
- Scope: `go.mod`, `go.sum`, `internal/shell/settings.go` (stacked Settings fields for narrow dialogs), `internal/export/pdf_extensions_test.go`, `internal/markdown/extensions_test.go`, `docs/decisions/0048-settings-ui-theme-typography.md` (amendment), and current-state docs (`README*.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`, `THIRD_PARTY_NOTICES.md`, `docs/{ARCHITECTURE,INSTALL,RELEASE,TESTING,USER_MANUAL,PROJECT_STATE,HANDOFF,WORK_LOCK}.md`) for the MyGo beta.19 pin update.
- Released at: 2026-12-30 (Asia/Shanghai); no active writer. All uncommitted changes must be preserved; do not reset/clean/overwrite without owner approval. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
