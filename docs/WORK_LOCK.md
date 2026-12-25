# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (sidebar mouse resize fix); lock released after verification
- Issue: user report — sidebar cannot be resized with the mouse (no GitHub Issue filed; natural-language bug report)
- Branch: main (code commit `de9e300`, followed by state/docs commit)
- Worktree path: /home/nikki/Documents/go/paper
- Scope: resizable sidebar width handle (`internal/shell/shell.go`, `preferences.go`), persisted `sidebarWidth` (`internal/settings`, root `preferences.go`/`workbench.go`), i18n key, tests, ADR 0042 2026-12-26 amendment and canonical docs updates.
- Released at: 2026-12-26 (Asia/Shanghai); real-window pointer/hover/cursor/OS-resize manual checks remain pending.
- Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
