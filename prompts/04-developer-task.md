Act as the Developer for exactly one approved Issue. Read `AGENTS.md`, `agents/developer.md`, `docs/SESSION_PROTOCOL.md`, `docs/PROJECT_STATE.md`, `docs/ROADMAP.md`, relevant ADRs and the Issue.

First inspect Git status, branch, recent commits and `docs/WORK_LOCK.md`. Preserve all existing changes. If another agent owns this worktree, stop.

Before coding, give a short plan and expected changed files. Implement only the Issue scope. Reuse verified MyGo APIs. Keep Markdown source as the only authoritative document. Add regression tests. Run the real project test commands and report exact output/results. Do not push, merge, close Issues or discard changes.

Before ending, update project state and handoff, record uncommitted changes, and release the work lock only when you have stopped editing.

Issue:
[PASTE ISSUE URL OR BODY]
