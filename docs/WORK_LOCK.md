# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (free-distribution signing policy, MyGo Updater integration, release workflow, docs and Linux acceptance)
- Issue: owner natural-language request for unsigned cross-platform releases with MyGo Updater and real install/update acceptance (no GitHub Issue filed)
- Branch: main (base `858800d`; all current changes are uncommitted in the working tree)
- Worktree path: /path/to/paper
- Scope: `.github/workflows/release.yml`, `scripts/release-checksums.sh`, `scripts/merge-release-checksums.sh`, `CHANGELOG.md`, and release/testing/state docs (`docs/{RELEASE,INSTALL,TESTING,PROJECT_STATE,HANDOFF,ROADMAP,WORK_LOCK}.md`) for the 2026-12-29 release workflow optimization (previous committed changes `418ecb3`/`b7915d3` already include the MyGo Updater and free-distribution policy work).
- Released at: 2026-12-29 (Asia/Shanghai); no active writer. All uncommitted changes must be preserved; do not reset/clean/overwrite without owner approval. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
