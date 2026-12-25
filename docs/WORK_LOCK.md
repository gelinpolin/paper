# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (table grid insert + undo viewport jump fix); lock released after verification
- Issue: user report — after table "Insert column left" / "Insert row above/below" and undo, caret/viewport jumps to the top of the document (no GitHub Issue filed; natural-language bug report)
- Branch: main (code commit `85179b1`, followed by state/docs commit)
- Worktree path: /home/nikki/Documents/go/paper
- Scope: `internal/shell/table.go` grid table-op caret/viewport focus, `internal/shell/table_undo_jump_test.go`, and canonical docs updates.
- Released at: 2026-12-26 (Asia/Shanghai); real-window grid-insert undo scroll/caret manual checks remain pending.
- Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
