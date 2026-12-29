# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (free-distribution signing policy, MyGo Updater integration, release workflow, docs and Linux acceptance)
- Issue: owner natural-language request for unsigned cross-platform releases with MyGo Updater and real install/update acceptance (no GitHub Issue filed)
- Branch: main (base `858800d`; all current changes are uncommitted in the working tree)
- Worktree path: /path/to/paper
- Scope: `.github/workflows/release.yml`, `scripts/release-checksums.sh`, `scripts/prepare-release-assets.py`, `mygo.json`, `README.md`, `README.en.md`, `SECURITY.md`, `CHANGELOG.md`, and release/testing/state docs (`docs/{RELEASE,INSTALL,TESTING,PROJECT_STATE,HANDOFF,ROADMAP,USER_MANUAL,WORK_LOCK}.md`) for the 2026-12-29 release asset layout follow-up (remove install scripts from Release assets; restore grouped platform/distro asset names by rewriting manifest URLs on draft releases; base commit `11b4e64`).
- Released at: 2026-12-29 (Asia/Shanghai); no active writer. All uncommitted changes must be preserved; do not reset/clean/overwrite without owner approval. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
