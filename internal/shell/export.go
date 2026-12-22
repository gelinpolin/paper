package shell

import (
	"path/filepath"
	"strings"
)

// ExportData is the authoritative input for an HTML export: the current
// Markdown source, the display title and the document's file path (empty
// while untitled). The source is read as the file writes it, keeping per-line
// endings; export.HTML folds line endings for parsing without changing them.
type ExportData struct {
	Source string
	Title  string
	Path   string
}

// ExportSource returns the current document for export without changing the
// source or its saved/undo state. An active table cell is flushed first, as
// Save does, so the export sees text the cell field has not committed yet.
// Source Code Mode is only a view, so the same source buffer is exported
// there. The source is read straight from the buffer, not from a saved file.
func (a *App) ExportSource() ExportData {
	a.flushCell()
	state := a.hostState.Get()
	path := a.doc.Path()
	if state.Path != "" {
		path = state.Path
	}
	return ExportData{
		Source: string(a.doc.Bytes()),
		Title:  exportTitle(state, path),
		Path:   path,
	}
}

// exportTitle is the bound file name minus its extension when the host has a
// name, else the document path's base name minus extension, else "Untitled".
func exportTitle(state FileState, docPath string) string {
	name := strings.TrimSpace(state.Name)
	if name == "" && docPath != "" {
		name = filepath.Base(docPath)
	}
	if name != "" {
		if ext := filepath.Ext(name); ext != "" {
			name = strings.TrimSuffix(name, ext)
		}
		name = strings.TrimSpace(name)
	}
	if name == "" {
		return "Untitled"
	}
	return name
}
