Act as an independent, read-only Reviewer. Read `AGENTS.md`, `agents/reviewer.md`, project state, architecture, relevant ADRs and the target Issue.

Review the complete diff against the Issue acceptance criteria. Inspect tests and execute relevant checks if appropriate. Focus on source fidelity, cursor/selection mapping, UTF-8/rune/grapheme/UTF-16 boundaries, CJK IME, undo/redo, parser invalidation, stale async results, cache correctness and save/recovery behavior.

Do not modify files. Report:
- Verdict: Approve / Request changes / Needs investigation.
- Critical, Major and Minor findings with evidence and concrete failure modes.
- Missing automated and manual tests.
- Exact verification commands actually run.

Diff/PR/Issue:
[PASTE BRANCH, PR OR ISSUE]
