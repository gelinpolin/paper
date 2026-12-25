# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session
- Issue: Interface language i18n support (English / Simplified Chinese, ADR 0052)
- Branch: main (base `60ee624`; i18n changes committed on `main`)
- Worktree path: /home/nikki/Documents/go/paper
- Scope: `internal/i18n` catalog + tests, `settings`/`shell`/root language preference and live switching, Settings Language selector, Chinese/English UI localization, ADR 0052 and canonical docs updates (`docs/PROJECT_STATE.md`, `docs/HANDOFF.md`, `docs/ROADMAP.md`, `docs/WORK_LOCK.md`, README/USER_MANUAL/TESTING/ARCHITECTURE/CHANGELOG/all-features).
- Released at: 2026-12-25 (Asia/Shanghai); real-window language manual checks and further languages remain pending. Old merged worktrees/branches still await owner-approved cleanup.

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
