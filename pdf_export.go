package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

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
		Title:       exportPDFDialogTitle,
		DefaultPath: exportDefaultPathExt(snap.Path, documentsDir, ".pdf"),
		Filters: []mygo.FileFilter{{
			Name:       "PDF",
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
		if a.setStatus != nil {
			a.setStatus("Export failed: " + err.Error())
		}
		return ""
	}
	if dest == "" {
		return ""
	}
	written, err := a.write(dest, snap)
	if err != nil {
		if a.setStatus != nil {
			a.setStatus("Export failed: " + err.Error())
		}
		return ""
	}
	if a.setStatus != nil {
		a.setStatus("Exported to " + filepath.Base(written))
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
	})
	if mr != nil {
		mr.Close()
	}
	if err != nil {
		return "", err
	}
	return export.WriteFileBytes(dest, ".pdf", data)
}

func runExportPDFWindow(win *mygo.Window, app *shell.App) {
	if app == nil {
		return
	}
	runPDFExportAction(pdfExportAction{
		source:       app.ExportSource,
		parent:       win,
		documentsDir: exportDocumentsDir(),
		save:         mygo.Dialog.Save,
		write:        writePDFForDocument,
		setStatus:    app.SetStatus,
	})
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
	scale := 3.0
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
