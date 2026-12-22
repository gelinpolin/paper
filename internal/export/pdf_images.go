package export

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-pdf/fpdf"

	"github.com/gelinpolin/paper/internal/markdown"
)

func (p *pdfEngine) imageFallback(alt string, ctx pdfCtx) {
	alt = strings.TrimSpace(alt)
	if alt == "" {
		alt = "image"
	}
	runs := p.plainRuns("[image: "+alt+"]", styleMuted)
	p.renderRuns(runs, ctx, pdfBodyPt, "C", pdfColorMuted, false)
}

func (p *pdfEngine) resolveLocalImage(dest string) (string, error) {
	dest = strings.TrimSpace(dest)
	if dest == "" {
		return "", errors.New("empty image path")
	}
	if strings.HasPrefix(dest, "//") {
		return "", errors.New("network image paths are not loaded")
	}
	if filepath.IsAbs(dest) || filepath.VolumeName(dest) != "" {
		return dest, nil
	}
	u, err := url.Parse(dest)
	if err != nil {
		return "", err
	}
	if u.Scheme != "" {
		return "", fmt.Errorf("unsupported image URL scheme %q", u.Scheme)
	}
	if p.opts.BaseDir == "" {
		return "", errors.New("document has no folder")
	}
	rel := u.Path
	if rel == "" {
		rel = dest
	}
	return filepath.Join(p.opts.BaseDir, filepath.FromSlash(rel)), nil
}

func (p *pdfEngine) renderImageBlock(n markdown.Node, ctx pdfCtx) {
	path, err := p.resolveLocalImage(n.Dest)
	if err != nil {
		p.imageFallback(n.Alt, ctx)
		return
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > pdfMaxImageBytes {
		p.imageFallback(n.Alt, ctx)
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		p.imageFallback(n.Alt, ctx)
		return
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		p.imageFallback(n.Alt, ctx)
		return
	}
	if err := p.drawImageBytes(data, float64(cfg.Width), float64(cfg.Height), ctx, 1.0); err != nil {
		p.imageFallback(n.Alt, ctx)
	}
}

// drawImageBytes registers an image and draws it centered within the current
// content width, scaled to fit page bounds. naturalW/naturalH are expressed
// in 96-DPI pixels (Mermaid DIPs use the same conversion).
func (p *pdfEngine) drawImageBytes(data []byte, naturalW, naturalH float64, ctx pdfCtx, maxScale float64) error {
	if len(data) == 0 {
		return errors.New("empty image")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return err
	}
	if format == "gif" {
		img, _, derr := image.Decode(bytes.NewReader(data))
		if derr != nil {
			return derr
		}
		var out bytes.Buffer
		if eerr := png.Encode(&out, img); eerr != nil {
			return eerr
		}
		data = out.Bytes()
		format = "png"
	}
	typ := ""
	switch format {
	case "png":
		typ = "PNG"
	case "jpeg":
		typ = "JPG"
	default:
		return fmt.Errorf("unsupported image format %q", format)
	}
	if naturalW <= 0 {
		naturalW = float64(cfg.Width)
	}
	if naturalH <= 0 {
		naturalH = float64(cfg.Height)
	}
	p.imageSeq++
	name := fmt.Sprintf("pdfimg%d", p.imageSeq)
	info := p.f.RegisterImageOptionsReader(name, fpdf.ImageOptions{ImageType: typ}, bytes.NewReader(data))
	if info == nil || p.f.Error() != nil {
		return errors.New("image could not be embedded")
	}
	natWmm := naturalW * 25.4 / 96.0
	natHmm := naturalH * 25.4 / 96.0
	if natWmm <= 0 || natHmm <= 0 {
		return errors.New("image has no size")
	}
	maxW := p.avail(ctx)
	maxH := p.contentBottom - p.marginTop - 2
	if maxW <= 1 || maxH <= 1 {
		return errors.New("no room for image")
	}
	scale := math.Min(maxW/natWmm, maxH/natHmm)
	if maxScale > 0 && scale > maxScale {
		scale = maxScale
	}
	if scale <= 0 {
		return errors.New("image scale is invalid")
	}
	w := natWmm * scale
	h := natHmm * scale
	p.ensureSpace(h + 0.5)
	if p.y+h > p.contentBottom {
		// A diagram barely exceeding the remaining area moves to a fresh page.
		if p.y > p.marginTop+0.01 {
			p.newPage()
		}
	}
	x := p.marginL + ctx.indent + (maxW-w)/2
	if x < p.marginL {
		x = p.marginL
	}
	yTop := p.y
	p.drawBars(ctx, yTop, h)
	p.f.ImageOptions(name, x, yTop, w, h, false, fpdf.ImageOptions{}, 0, "")
	p.y = yTop + h
	return nil
}

func (p *pdfEngine) renderMermaid(code string, ctx pdfCtx) {
	if p.opts.Mermaid == nil {
		p.renderCodeText(code, ctx)
		return
	}
	res, ok := p.diagramCache[code]
	if !ok {
		res.img, res.err = p.opts.Mermaid(code)
		p.diagramCache[code] = res
	}
	if res.err != nil || len(res.img.Data) == 0 || res.img.Width <= 0 || res.img.Height <= 0 {
		p.renderCodeText(code, ctx)
		return
	}
	if err := p.drawImageBytes(res.img.Data, float64(res.img.Width), float64(res.img.Height), ctx, 2.5); err != nil {
		p.renderCodeText(code, ctx)
	}
}
