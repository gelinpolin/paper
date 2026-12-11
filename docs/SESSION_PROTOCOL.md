# Session Protocol — DSH and Long-Running Work

This project is designed to survive interrupted sessions, model changes and agent changes. Repository state is authoritative; DSH chat history is helpful context only.

## A. Start or Resume Any Session

1. Confirm the DSH Session's active working directory is the repository root. Do not assume the shell's current directory and Session workspace are identical.
2. Read `AGENTS.md` and the matching role file under `agents/`.
3. Read `docs/PROJECT_STATE.md`, `docs/ROADMAP.md`, `docs/HANDOFF.md` and relevant ADRs.
4. Run and inspect:

   ```bash
   pwd
   git status --short --branch
   git log -5 --oneline --decorate
   ```

5. Verify the handoff claims against the actual files, branch, diff and test outputs.
6. Inspect the target Issue and its acceptance criteria. If no Issue exists, ask Issue Manager to prepare one before implementation.
7. Check `docs/WORK_LOCK.md`. Do not edit if another agent owns this worktree.
8. State a short plan, scope and expected changed files before making changes.

## B. During Work

- Keep one active implementation Issue per Developer Session.
- Keep changes small and testable.
- Update the task checklist as acceptance criteria are satisfied.
- If scope changes, stop and ask Issue Manager to update the Issue; ask Architect if architecture changes are needed.
- Record durable technical decisions as ADRs. Do not rely on chat-only decisions.
- Do not allow two coding agents to write to the same checkout simultaneously.

## C. End a Session / Prepare for Interruption

Before stopping, even when work is incomplete:

1. Stop at a safe point. Do not leave a destructive operation running.
2. Record completed and incomplete work in the relevant Issue/task.
3. Update `docs/PROJECT_STATE.md` with the true phase, active Issue, branch, blockers and exact next action.
4. Update `docs/ROADMAP.md` if milestone status materially changed.
5. Replace `docs/HANDOFF.md` with the facts from this session.
6. Record exact test commands and results. Do not write “tests pass” without evidence.
7. Record uncommitted/untracked work. Never discard it for cleanliness.
8. Release `docs/WORK_LOCK.md` only when the worktree is no longer being edited by this session.
9. If appropriate, commit the state/documentation. Do not push or merge without approval.

## D. New Session vs Resume

- **Resume the same DSH Session** when you need the immediate conversational thread or to continue an unfinished operation.
- **Start a new Session** when changing role (for example, Developer to Reviewer), beginning an independent Issue, or when a clean context is valuable.
- In either case, use the same repository Workspace and follow the start protocol. A new Session must not depend on the old Session's chat transcript.
- If instruction files were edited outside the active Session, start a fresh Session or resume so DSH can reconcile project instructions. Do not assume external edits are loaded instantly into an already-running turn.

## E. Parallel Agents and Git Worktrees

Default: sequential work in one checkout.

If parallel implementation is truly needed:

1. Create a separate Git worktree and branch for each writer.
2. Give each DSH Session its own worktree directory as its working directory.
3. Keep one Issue per worktree.
4. Do not share mutable generated files or local state between writers.
5. Integrate changes through reviewed commits/PRs.

A read-only Reviewer may inspect a branch, but must not edit its checkout by default.

## F. Recovery When Handoff Is Missing or Stale

Do not guess. Reconstruct from:

1. `git status` and `git diff`.
2. `git log` and branch names.
3. Open GitHub Issues and PRs.
4. Current source and tests.
5. ADRs and the roadmap.

Then rewrite `PROJECT_STATE.md` and `HANDOFF.md` with verified facts and explicitly label remaining unknowns.
