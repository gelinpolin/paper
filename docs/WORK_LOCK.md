# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (open-source readiness, README, MyGo multi-platform packaging/signing)
- Issue: owner request "把项目清理一下，准备开源...签名和打包也要做一下，支持多平台多架构..." (no GitHub Issue filed)
- Branch: main (base d8bc5ce; memory optimization + open-source/packaging changes uncommitted)
- Worktree path: /path/to/paper
- Scope: README.md, README.en.md, readme_screenshot_test.go, docs/images/readme-*.png, mygo.json, .gitignore, .github/workflows/release.yml, docs/{INSTALL,RELEASE,TESTING,PROJECT_STATE,HANDOFF,USER_MANUAL,WORK_LOCK,ROADMAP}.md, CONTRIBUTING.md, SECURITY.md, CHANGELOG.md, desensitized docs/handoffs|research|issues paths; earlier memory optimization files (internal/mermaid/engine.go, internal/shell/{mermaid,math}.go + tests).
- Released at: 2026-12-26 (Asia/Shanghai); no active writer. Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
