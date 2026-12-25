# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root orchestrator/reviewer session (architect-style dispatch of worker + independent verifier); lock released after verification
- Issue: #24/#25 i18n review fixes (commit `3036150` on `main`, followed by state/docs commit)
- Branch: main
- Worktree path: /home/nikki/Documents/go/paper
- Scope: `internal/shell/{shell,preferences,filetree,image_viewer,images,float_image,extensions}.go`, `internal/i18n/{zh.go,catalog_test.go,copy_test.go}`, `internal/shell/i18n_live_fixes_internal_test.go`, `i18n_workbench_test.go`, ADR 0052 amendment and canonical docs updates (`docs/PROJECT_STATE.md`, `docs/HANDOFF.md`, `docs/TESTING.md`, `docs/ROADMAP.md`, `docs/USER_MANUAL.md`, `CHANGELOG.md`).
- Released at: 2026-12-25 (Asia/Shanghai); real-window language/manual checks and owner review/closing of issues #24/#25 remain pending. Review probe worktree /tmp/paper-review was temporary and is not part of the repository.
- Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
