# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: none
- Issue: none (owner requests: table multi-line/auto-height/TSV clipboard + table move source preservation + ragged/EOL/selection-routing + second/third editing-round and second shell-round fixes + final Source Code Mode selection and EOF-delete fixes + documentation sync, ADR 0030/0031)
- Branch: main
- Worktree path: /home/nikki/Documents/go/paper
- Scope: released after the serial multi-subagent code fixes (multiple editing rounds, multiple shell rounds, multiple read-only review rounds) and the final documentation sync; all changes remain uncommitted on main
- Released at: 2026-12-21 (Asia/Shanghai)
- Expected handoff: claim this lock before the next edit session

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
