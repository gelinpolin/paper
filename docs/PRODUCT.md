# Product Definition

## Product

A high-quality native desktop Markdown editor written in Go, using MyGo Native UI as the initial UI platform candidate. The editing experience is built around a source-first Live Preview model.

The product is not a web editor wrapped in a desktop shell. The primary editor surface must be native.

## Core Product Principle

**Markdown source is the single source of truth.**

The user edits ordinary Markdown text. Syntax trees, decorations, visual projections, layout objects and rendered widgets are derived representations. They can be discarded and rebuilt from the source.

The editor must not silently convert the document into an independent rich-text model and later serialize it back as the authoritative content.

## Experience Goals

- Live Preview: syntax markers are visually subdued or hidden when appropriate and become visible around the active caret/selection.
- Direct editing: users can type, delete, select, copy, paste, undo and redo without losing source fidelity.
- Native feel: reliable keyboard, mouse, clipboard, font rendering, scrolling and IME behavior.
- Responsive editing: large documents should remain usable; expensive parsing/layout work should be incremental where correctness permits.
- Reliable files: saving, reopening and crash recovery must not silently lose source content.
- Familiar Markdown: preserve normal `.md` files and relative asset references.

## Initial Scope (M0)

- Open, edit and save one Markdown file.
- Paragraphs and ATX headings.
- Bold and italic inline syntax.
- Inline code.
- Basic links.
- Basic unordered/ordered lists if the MyGo editor audit confirms a safe implementation path.
- Live marker reveal near caret/selection.
- Correct cursor movement, selection, undo/redo and CJK IME behavior.
- Exact source persistence across save/reload.

M0 is a technical proof, not a claim of feature parity with other editors.

## Later Scope

- Full CommonMark and selected GFM behavior.
- Nested lists, block quotes, task lists, tables and fenced code blocks.
- Images and attachment management.
- Code syntax highlighting.
- Find/replace, outline and navigation.
- Math, Mermaid and other extensions only after core editing is reliable.
- Performance profiling, incremental parsing and robust recovery.

## Non-goals for the first milestone

- Real-time collaborative editing / CRDT.
- Cloud sync or proprietary document storage.
- A Notion/ProseMirror-style structured document as the canonical model.
- A WebView-based primary editor.
- Implementing every Markdown extension at once.

## Quality Philosophy

Correctness precedes optimization. The editor must remain usable on malformed or incomplete Markdown while the user types. Unsupported constructs should degrade transparently to editable source rather than corrupting content.
