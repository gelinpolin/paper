package export

import (
	"bytes"
	"encoding/base64"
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
	_ "golang.org/x/image/webp"

	"github.com/gelinpolin/paper/internal/markdown"
)

// PDF raster embedding uses the same source dimension limits as the editor's
// image loader: a header claiming a huge picture falls back before any full
// decode or fpdf registration.
const (
	pdfImageMaxSide   = 16384
	pdfImageMaxPixels = 64_000_000
)

func pdfImageSizeAllowed(width, height int) bool {
	if width <= 0 || height <= 0 {
		return false
	}
	if width > pdfImageMaxSide || height > pdfImageMaxSide {
		return false
	}
	return int64(width)*int64(height) <= pdfImageMaxPixels
}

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

// decodeDataImageURL decodes a base64 data: URL carrying PNG, JPEG, GIF or
// WebP bytes. The bool reports whether dest is a data URL at all (even a
// malformed or unsupported one), so callers can distinguish it from local
// paths.
func decodeDataImageURL(dest string) ([]byte, bool, error) {
	if len(dest) < 5 || !strings.EqualFold(dest[:5], "data:") {
		return nil, false, nil
	}
	comma := strings.IndexByte(dest, ',')
	if comma < 0 {
		return nil, true, errors.New("malformed data URL")
	}
	meta := dest[5:comma]
	payload := dest[comma+1:]
	parts := strings.Split(meta, ";")
	mime := strings.ToLower(strings.TrimSpace(parts[0]))
	switch mime {
	case "image/png", "image/jpeg", "image/jpg", "image/gif", "image/webp":
	default:
		return nil, true, fmt.Errorf("unsupported image data type %q", mime)
	}
	isBase64 := false
	for _, part := range parts[1:] {
		if strings.EqualFold(strings.TrimSpace(part), "base64") {
			isBase64 = true
		}
	}
	if !isBase64 {
		return nil, true, errors.New("only base64 image data URLs are supported")
	}
	if len(payload) > (pdfMaxImageBytes/3+1)*4+8 {
		return nil, true, errors.New("image data URL too large")
	}
	payload = strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\n', '\r', '\t':
			return -1
		}
		return r
	}, payload)
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(payload, "="))
	}
	if err != nil {
		return nil, true, fmt.Errorf("decode image data URL: %w", err)
	}
	if len(data) == 0 || len(data) > pdfMaxImageBytes {
		return nil, true, errors.New("image data URL is empty or too large")
	}
	return data, true, nil
}

func (p *pdfEngine) renderImageBlock(n markdown.Node, ctx pdfCtx) {
	var data []byte
	if inline, isData, err := decodeDataImageURL(n.Dest); isData {
		if err != nil {
			p.imageFallback(n.Alt, ctx)
			return
		}
		data = inline
	} else {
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
		data, err = os.ReadFile(path)
		if err != nil {
			p.imageFallback(n.Alt, ctx)
			return
		}
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || !pdfImageSizeAllowed(cfg.Width, cfg.Height) {
		p.imageFallback(n.Alt, ctx)
		return
	}
	if err := p.drawImageBytes(data, float64(cfg.Width), float64(cfg.Height), ctx, 1.0); err != nil {
		p.imageFallback(n.Alt, ctx)
	}
}

// loadHTMLImage loads HTML <img src> bytes from a data: URL or a local path
// relative to the document folder, returning the raster bytes and natural
// pixel dimensions.
func (p *pdfEngine) loadHTMLImage(src string) ([]byte, int, int) {
	src = strings.TrimSpace(src)
	if src == "" {
		return nil, 0, 0
	}
	var data []byte
	if b, isData, err := decodeDataImageURL(src); isData {
		if err != nil {
			return nil, 0, 0
		}
		data = b
	} else {
		path, err := p.resolveLocalImage(src)
		if err != nil {
			return nil, 0, 0
		}
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > pdfMaxImageBytes {
			return nil, 0, 0
		}
		data, err = os.ReadFile(path)
		if err != nil {
			return nil, 0, 0
		}
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || !pdfImageSizeAllowed(cfg.Width, cfg.Height) {
		return nil, 0, 0
	}
	return data, cfg.Width, cfg.Height
}

// registerImageData registers PNG/JPEG bytes with fpdf. GIF (its first
// frame) and WebP are decoded by Go and re-encoded as PNG because fpdf embeds
// only PNG/JPEG directly. SVG is not embedded in PDF export; callers fall back
// to the alt placeholder.
func (p *pdfEngine) registerImageData(data []byte) (string, error) {
	if len(data) == 0 {
		return "", errors.New("empty image")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	if !pdfImageSizeAllowed(cfg.Width, cfg.Height) {
		return "", fmt.Errorf("image dimensions exceed limits (%dx%d)", cfg.Width, cfg.Height)
	}
	if format == "gif" || format == "webp" {
		img, _, derr := image.Decode(bytes.NewReader(data))
		if derr != nil {
			return "", derr
		}
		var out bytes.Buffer
		if eerr := png.Encode(&out, img); eerr != nil {
			return "", eerr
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
		return "", fmt.Errorf("unsupported image format %q", format)
	}
	p.imageSeq++
	name := fmt.Sprintf("pdfimg%d", p.imageSeq)
	info := p.f.RegisterImageOptionsReader(name, fpdf.ImageOptions{ImageType: typ}, bytes.NewReader(data))
	if info == nil || p.f.Error() != nil {
		return "", errors.New("image could not be embedded")
	}
	return name, nil
}

// drawImageBytes registers an image and draws it centered within the current
// content width, scaled to fit page bounds. naturalW/naturalH are expressed
// in 96-DPI pixels (Mermaid DIPs use the same conversion).
func (p *pdfEngine) drawImageBytes(data []byte, naturalW, naturalH float64, ctx pdfCtx, maxScale float64) error {
	if len(data) == 0 {
		return errors.New("empty image")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return err
	}
	if !pdfImageSizeAllowed(cfg.Width, cfg.Height) {
		return fmt.Errorf("image dimensions exceed limits (%dx%d)", cfg.Width, cfg.Height)
	}
	name, err := p.registerImageData(data)
	if err != nil {
		return err
	}
	if naturalW <= 0 {
		naturalW = float64(cfg.Width)
	}
	if naturalH <= 0 {
		naturalH = float64(cfg.Height)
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

// drawHTMLImageRect draws already-loaded image bytes stretched into the given
// millimetre rectangle (the HTML layout preserves aspect ratio itself).
func (p *pdfEngine) drawHTMLImageRect(data []byte, x, y, w, h float64) {
	if len(data) == 0 || w <= 0 || h <= 0 {
		return
	}
	name, err := p.registerImageData(data)
	if err != nil {
		return
	}
	p.f.ImageOptions(name, x, y, w, h, false, fpdf.ImageOptions{}, 0, "")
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
