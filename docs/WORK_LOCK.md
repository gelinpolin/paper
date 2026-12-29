# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (free-distribution signing policy, MyGo Updater integration, release workflow, docs and Linux acceptance)
- Issue: owner natural-language request for unsigned cross-platform releases with MyGo Updater and real install/update acceptance (no GitHub Issue filed)
- Branch: main (base `858800d`; all current changes are uncommitted in the working tree)
- Worktree path: /path/to/paper
- Scope: `mygo.json`, `CHANGELOG.md`, `go.mod`, `go.sum`, `main.go`, `menu.go`, `menu_test.go`, `internal/i18n/zh.go`, `.github/workflows/release.yml`, `README.md`, `README.en.md`, `SECURITY.md`, `CONTRIBUTING.md`, `docs/{INSTALL,RELEASE,TESTING,PROJECT_STATE,HANDOFF,USER_MANUAL,ROADMAP,WORK_LOCK}.md`.
- Released at: 2026-12-29 (Asia/Shanghai); no active writer. All uncommitted changes must be preserved; do not reset/clean/overwrite without owner approval. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
