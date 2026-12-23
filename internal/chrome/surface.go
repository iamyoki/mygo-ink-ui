package chrome

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// DrawElevationShadow renders the v2.0 3-tier overlay-only vertical IGN Bloom shadow.
// ElevationNone draws nothing (standard cards, buttons, and inputs stay flat).
func DrawElevationShadow(p *ui.Painter, cardRect ui.Rect, elev theme.Elevation, t theme.Tokens) {
	if elev == theme.ElevationNone {
		return
	}
	pal := t.Palette
	_, dy := t.ShadowOffset(elev)
	micro := pal.Divider
	if pal.Dark {
		micro = pal.ShadowLG
	}
	var spread, density float32
	col := pal.ShadowSM
	switch elev {
	case theme.ElevationSM:
		spread = t.Metrics.ShadowSpreadSM
		density = 0.90
	case theme.ElevationMD:
		spread = t.Metrics.ShadowSpreadMD
		density = 0.84
	case theme.ElevationLG:
		spread = t.Metrics.ShadowSpreadLG
		density = 0.78
		col = pal.ShadowLG
	}
	vfx.DrawShadow(p, cardRect, vfx.ShadowOptions{
		Variant:    vfx.ShadowHalftone,
		OffsetY:    dy,
		Blur:       spread,
		CellSize:   t.Metrics.ShadowCellSize,
		Density:    density,
		Color:      col,
		MicroColor: micro,
	})
}

// FloatingOptions configures PaintFloating and ApplyFloating.
type FloatingOptions struct {
	Elevation   theme.Elevation
	Fill        ui.Color // Zero uses pal.Surface
	BorderColor ui.Color // Zero uses pal.Border
	BorderWidth float32  // Zero uses t.Metrics.BorderDefault
	SkipBorder  bool
	SkipDarkRim bool
}

// PaintFloating draws Shadow -> Fill -> dark BorderSubtle inner rim -> outer Stroke
// inside a single Painter pass so shadow dots never bleed over foreground fill.
func PaintFloating(p *ui.Painter, r ui.Rect, t theme.Tokens, opts FloatingOptions) {
	pal := t.Palette
	fill := opts.Fill
	if fill.A == 0 {
		fill = pal.Surface
	}
	border := opts.BorderColor
	if border.A == 0 {
		border = pal.Border
	}
	bw := opts.BorderWidth
	if bw <= 0 {
		bw = t.Metrics.BorderDefault
	}

	DrawElevationShadow(p, r, opts.Elevation, t)
	p.Fill(r, fill, 0)
	if pal.Dark && !opts.SkipDarkRim {
		inset := bw
		if inset < 1 {
			inset = 1
		}
		inner := ui.Rect{
			X: r.X + inset,
			Y: r.Y + inset,
			W: max(0, r.W-inset*2),
			H: max(0, r.H-inset*2),
		}
		p.Stroke(inner, pal.BorderSubtle, 0, 1)
	}
	if !opts.SkipBorder {
		p.Stroke(r, border, 0, bw)
	}
}

// ApplyFloating attaches PaintFloating to el's Draw callback.
// Callers must not chain .Background(...) on el before or after this call.
func ApplyFloating(el ui.Element, t theme.Tokens, opts FloatingOptions) ui.Element {
	return el.Draw(func(painter *ui.Painter, r ui.Rect) {
		PaintFloating(painter, r, t, opts)
	})
}

// DisabledInk returns the single canonical desaturated ink used for disabled
// glyphs, icons, and labels across ink components (pal.TextMuted mixed 35%
// toward pal.SurfaceSunken). It is shared so data and forms controls do not
// drift apart visually.
func DisabledInk(pal theme.Palette) ui.Color {
	return pal.TextMuted.Mix(pal.SurfaceSunken, 0.35)
}

// ApplyDarkInnerRim paints the unified 1px BorderSubtle inner rim inset by bw in dark mode.
func ApplyDarkInnerRim(el ui.Element, t theme.Tokens, bw float32) ui.Element {
	pal := t.Palette
	if !pal.Dark {
		return el
	}
	return el.DrawOver(func(painter *ui.Painter, r ui.Rect) {
		inner := ui.Rect{
			X: r.X + bw,
			Y: r.Y + bw,
			W: max(0, r.W-bw*2),
			H: max(0, r.H-bw*2),
		}
		painter.Stroke(inner, pal.BorderSubtle, 0, 1)
	})
}
