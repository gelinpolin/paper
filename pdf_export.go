package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/export"
	"github.com/gelinpolin/paper/internal/mermaid"
	"github.com/gelinpolin/paper/internal/shell"
)

const (
	exportPDFMenuItemID    = "file.export-pdf"
	exportPDFMenuItemLabel = "Export to PDF…"
	exportPDFDialogTitle   = "Export to PDF"
)

// exportPDFDialogOptions builds the native Save dialog options for a PDF
// export.
func exportPDFDialogOptions(parent *mygo.Window, snap shell.ExportData, documentsDir string) mygo.SaveDialogOptions {
	return mygo.SaveDialogOptions{
		Parent:      parent,
		Title:       tr(exportPDFDialogTitle),
		DefaultPath: exportDefaultPathExt(snap.Path, documentsDir, ".pdf"),
		Filters: []mygo.FileFilter{{
			Name:       tr("PDF"),
			Extensions: []string{"pdf"},
		}},
	}
}

// pdfExportAction is the PDF export flow with its dialog, writer and status
// sink injected for tests.
type pdfExportAction struct {
	source       func() shell.ExportData
	parent       *mygo.Window
	documentsDir string
	save         func(mygo.SaveDialogOptions) (string, error)
	write        func(dest string, snap shell.ExportData) (string, error)
	setStatus    func(string)
}

func runPDFExportAction(a pdfExportAction) string {
	if a.source == nil || a.save == nil || a.write == nil {
		return ""
	}
	snap := a.source()
	dest, err := a.save(exportPDFDialogOptions(a.parent, snap, a.documentsDir))
	if err != nil {
		log.Printf("paper: export pdf: %v", err)
		if a.setStatus != nil {
			a.setStatus(trf("Export failed: %s", err.Error()))
		}
		return ""
	}
	if dest == "" {
		return ""
	}
	written, err := a.write(dest, snap)
	if err != nil {
		log.Printf("paper: export pdf: %v", err)
		if a.setStatus != nil {
			a.setStatus(trf("Export failed: %s", err.Error()))
		}
		return ""
	}
	if a.setStatus != nil {
		a.setStatus(trf("Exported to %s", filepath.Base(written)))
	}
	return written
}

// writePDFForDocument renders a document into a PDF and atomically writes it
// to dest. Mermaid diagrams are rendered through Pele and MyGo's SVG
// rasterizer with a shared engine/cache for this export.
func writePDFForDocument(dest string, snap shell.ExportData) (string, error) {
	var mr *pdfMermaidRenderer
	mermaidFn := func(source string) (export.PDFImage, error) {
		if mr == nil {
			r, err := newPDFMermaidRenderer()
			if err != nil {
				return export.PDFImage{}, err
			}
			mr = r
		}
		return mr.Render(source)
	}
	baseDir := ""
	if snap.Path != "" {
		baseDir = filepath.Dir(snap.Path)
	}
	data, err := export.PDF(snap.Source, export.PDFOptions{
		Title:   snap.Title,
		BaseDir: baseDir,
		Mermaid: mermaidFn,
		Code:    highlightCodeForPDF,
	})
	if mr != nil {
		mr.Close()
	}
	if err != nil {
		return "", err
	}
	return export.WriteFileBytes(dest, ".pdf", data)
}

// startPDFExportAction runs the save dialog synchronously on the caller's
// thread, then hands PDF rendering and writing to launch so a large document
// or many diagrams do not freeze the window. Completion status goes through
// a.setStatus; launch must invoke the function exactly once.
func startPDFExportAction(a pdfExportAction, launch func(func())) {
	if a.source == nil || a.save == nil || a.write == nil {
		return
	}
	snap := a.source()
	dest, err := a.save(exportPDFDialogOptions(a.parent, snap, a.documentsDir))
	if err != nil {
		log.Printf("paper: export pdf: %v", err)
		if a.setStatus != nil {
			a.setStatus(trf("Export failed: %s", err.Error()))
		}
		return
	}
	if dest == "" {
		return
	}
	work := func() {
		written, err := a.write(dest, snap)
		if err != nil {
			log.Printf("paper: export pdf: %v", err)
		}
		if a.setStatus == nil {
			return
		}
		if err != nil {
			a.setStatus(trf("Export failed: %s", err.Error()))
			return
		}
		a.setStatus(trf("Exported to %s", filepath.Base(written)))
	}
	if launch == nil {
		work()
		return
	}
	launch(work)
}

func runExportPDFWindow(win *mygo.Window, app *shell.App) {
	if app == nil {
		return
	}
	setStatus := func(msg string) {
		if win == nil {
			app.SetStatus(msg)
			return
		}
		win.Update(func() { app.SetStatus(msg) })
	}
	startPDFExportAction(pdfExportAction{
		source:       app.ExportSource,
		parent:       win,
		documentsDir: exportDocumentsDir(),
		save:         mygo.Dialog.Save,
		write:        writePDFForDocument,
		setStatus:    setStatus,
	}, func(fn func()) { go fn() })
}

// pdfMermaidRenderer renders Mermaid source to a crisp PNG for PDF output. It
// uses the light Mermaid theme unconditionally so printed pages stay legible.
type pdfMermaidRenderer struct {
	engine mermaid.Engine
	cache  map[string]export.PDFImage
}

func newPDFMermaidRenderer() (*pdfMermaidRenderer, error) {
	eng, err := mermaid.New()
	if err != nil {
		return nil, err
	}
	return &pdfMermaidRenderer{engine: eng, cache: make(map[string]export.PDFImage)}, nil
}

func (m *pdfMermaidRenderer) Close() {
	if m != nil && m.engine != nil {
		_ = m.engine.Close()
	}
}

func (m *pdfMermaidRenderer) Render(source string) (export.PDFImage, error) {
	if img, ok := m.cache[source]; ok {
		return img, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	res, err := m.engine.Render(ctx, mermaid.Request{
		Source:   source,
		Theme:    mermaid.Theme{},
		MaxWidth: 1200,
		Format:   mermaid.SVG,
	})
	if err != nil {
		return export.PDFImage{}, err
	}
	svg, err := ui.ParseSVG(res.Data)
	if err != nil {
		return export.PDFImage{}, fmt.Errorf("mermaid: parse SVG: %w", err)
	}
	if bad := svg.Unsupported(); len(bad) > 0 {
		return export.PDFImage{}, fmt.Errorf("mermaid: unsupported SVG elements: %s", strings.Join(bad, ", "))
	}
	w, h := svg.Size()
	if w <= 0 || h <= 0 {
		w, h = res.Width, res.Height
	}
	if w <= 0 || h <= 0 {
		return export.PDFImage{}, fmt.Errorf("mermaid: diagram has no size")
	}
	// 8x source pixels keep diagrams sharp at print size: even a diagram
	// enlarged to the renderer's 2.5x display cap lands around 300 DPI, and
	// the 3600 px per-side cap still yields >500 DPI when fitted to A4 width.
	scale := 8.0
	pxW := int(math.Ceil(float64(w) * scale))
	pxH := int(math.Ceil(float64(h) * scale))
	const maxPx = 3600
	if pxW > maxPx {
		f := float64(maxPx) / float64(pxW)
		pxW = maxPx
		pxH = int(math.Ceil(float64(pxH) * f))
	}
	if pxH > maxPx {
		f := float64(maxPx) / float64(pxH)
		pxH = maxPx
		pxW = int(math.Ceil(float64(pxW) * f))
	}
	if pxW < 1 {
		pxW = 1
	}
	if pxH < 1 {
		pxH = 1
	}
	img := svg.Image(pxW, pxH, color.White)
	// Composite onto an opaque white canvas: the page is white and this keeps
	// fpdf from depending on alpha-PNG handling.
	canvas := image.NewRGBA(img.Bounds())
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(canvas, canvas.Bounds(), img, img.Bounds().Min, draw.Over)
	var buf bytes.Buffer
	if err := png.Encode(&buf, canvas); err != nil {
		return export.PDFImage{}, err
	}
	out := export.PDFImage{Data: buf.Bytes(), Width: w, Height: h}
	m.cache[source] = out
	return out, nil
}

// highlightCodeForPDF tokenizes a fenced code block with MyGo's bundled
// language tokenizer and maps token kinds into print-safe colour tones. It
// returns one slice per code line; nil means no highlighting.
func highlightCodeForPDF(lang, code string) [][]export.PDFCodeToken {
	language := editor.LanguageNamed(lang)
	if language == nil || language.Tokenizer == nil {
		return nil
	}
	lines := strings.Split(code, "\n")
	out := make([][]export.PDFCodeToken, len(lines))
	var state uint64
	var scratch []editor.Token
	for i, line := range lines {
		scratch, state = language.Tokenizer.Tokenize(line, state, scratch[:0])
		toks := make([]export.PDFCodeToken, 0, len(scratch)+1)
		at := 0
		for _, tok := range scratch {
			end := tok.End
			if end > len(line) {
				end = len(line)
			}
			if end <= at {
				continue
			}
			toks = append(toks, export.PDFCodeToken{Start: at, End: end, Tone: pdfCodeTone(tok.Kind)})
			at = end
		}
		if at < len(line) {
			toks = append(toks, export.PDFCodeToken{Start: at, End: len(line), Tone: export.PDFCodeText})
		}
		out[i] = toks
	}
	return out
}

func pdfCodeTone(kind editor.TokenKind) export.PDFCodeTone {
	switch kind {
	case editor.TokenKeyword, editor.TokenOperator:
		return export.PDFCodeKeyword
	case editor.TokenType:
		return export.PDFCodeType
	case editor.TokenFunction, editor.TokenMeta:
		return export.PDFCodeFunction
	case editor.TokenProperty, editor.TokenConstant, editor.TokenNumber, editor.TokenAttribute, editor.TokenEscape:
		return export.PDFCodeProperty
	case editor.TokenString, editor.TokenLink, editor.TokenCode:
		return export.PDFCodeString
	case editor.TokenRegexp, editor.TokenTag, editor.TokenInserted:
		return export.PDFCodeRegexp
	case editor.TokenHeading:
		return export.PDFCodeHeading
	case editor.TokenComment:
		return export.PDFCodeComment
	case editor.TokenDeleted:
		return export.PDFCodeDeleted
	default:
		return export.PDFCodeText
	}
}
