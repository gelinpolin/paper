# Project Instructions

## Project Identity

A high-performance, reliable, native Markdown WYSIWYG editor
built with Go and MyGo Native UI.

The editing experience should follow a source-first Live Preview model: rendered by default, with syntax revealed by the source range under the caret.

## Non-negotiable Principles

1. Markdown source is the single source of truth.
2. The document must always remain valid ordinary Markdown source.
3. AST, syntax information, decorations and rendered elements
   are derived state and may be discarded and rebuilt.
4. Never introduce a separate rich-text document model as
   the authoritative document representation.
5. Never silently rewrite Markdown source during rendering.
6. All editing operations must modify the source buffer.
7. Native UI only. Do not introduce WebView, HTML or JavaScript
   as the primary editor implementation.

## Technology Constraints

- Language: Go.
- UI: MyGo Native UI.
- Reuse MyGo ui/editor before implementing custom text editing.
- Reuse existing buffer, selection, undo/redo, IME and layout
  functionality whenever possible.
- Do not fork MyGo unless an actual upstream limitation
  requires it.
- Avoid unnecessary dependencies.

## Source Coordinates

- Source ranges use UTF-8 byte offsets.
- Follow the coordinate conventions of MyGo ui/editor.
- Never mix byte offsets, rune offsets, grapheme positions
  and UTF-16 offsets implicitly.
- Add tests for Unicode and CJK behavior.

## Architecture

- document: source buffer and document lifecycle.
- markdown: parsing and syntax tree.
- projection: Markdown syntax to visual replacements.
- editor: editing commands and interaction.
- layout: additional layout behavior, only where needed.
- storage: loading, saving and recovery.

Keep Markdown parsing independent from MyGo UI.

## Engineering Rules

- Read existing implementation before writing new code.
- Do not invent APIs. Verify them in the actual source.
- Prefer small, isolated changes.
- Avoid unrelated refactoring.
- Every bug fix must include a regression test.
- Every new syntax feature must include Markdown fixtures.
- Run gofmt and relevant tests before completing a task.
- Report commands executed and their actual results.
- Never claim a test passed unless it was executed.
- Do not change architecture decisions without documenting
  the reason in docs/decisions/.

## Agent Workflow

Before implementing a task:

1. Read this file and relevant architecture documents.
2. Inspect existing code and dependencies.
3. Explain the implementation approach.
4. Identify potential regressions.
5. Implement only the requested scope.
6. Add or update tests.
7. Report changed files, tests and known limitations.

Do not perform large architectural rewrites without approval.

# Long-running Project Continuity

## Durable Project State

- Treat `docs/PROJECT_STATE.md` as the canonical current project snapshot.
- Treat `docs/ROADMAP.md` as the canonical milestone plan.
- Treat `docs/HANDOFF.md` as the latest session handoff, not as a substitute for source code or Git history.
- Treat Git history, the current working tree, tests, and checked-in ADRs as evidence. Never rely only on prior chat messages.
- At the beginning of every new or resumed session, read `docs/SESSION_PROTOCOL.md`, the role file under `agents/`, `docs/PROJECT_STATE.md`, `docs/ROADMAP.md`, and the latest handoff relevant to the task.
- Verify the handoff against `git status`, recent commits, current files, and actual test results before continuing.

## Session Boundaries

- Every task must have a bounded scope and a written acceptance checklist.
- Before ending a session, update project state and write a concise handoff with the exact next action.
- Never claim work is complete without actual verification.
- Preserve uncommitted work. Never reset, clean, overwrite, or discard user changes without explicit approval.
- Do not let two coding agents write to the same Git working tree concurrently. Use separate Git worktrees/branches for parallel implementation.
- Reviewer sessions are read-only unless the user explicitly authorizes fixes.

## GitHub Issue Discipline

- Natural-language requests are requirements input, not automatic authorization to create GitHub Issues.
- Search existing Issues and PRs before proposing a new Issue.
- Present the proposed Issue and acceptance criteria for approval before creating it.
- Do not invent repository labels, milestones, assignees, or issue numbers. Inspect the repository first.
- Do not close Issues, merge PRs, push branches, or delete remote resources without explicit approval.

## Markdown Source-First Invariants

- Markdown source in the editor buffer is the sole authoritative document content.
- AST/CST, syntax nodes, decorations, projections, layout caches, and rendered widgets are derived and disposable.
- UI formatting commands must translate into source edits; do not mutate a separate authoritative rich-text document.
- Never silently normalize or rewrite Markdown merely because the document was parsed or rendered.
- Preserve source spelling, delimiters, whitespace, line endings, and other syntax details where the chosen format requires it.
