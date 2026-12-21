package icon

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// Func renders a crisp geometric vector stroke icon inside r.
// All icons in mygo-ink share a single stroke discipline — zero emoji or Unicode substitutes.
type Func func(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color)

// Check draws a sharp mitered check mark.
func Check(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color) {
	path := new(ui.Path).
		Cap(ui.SquareCap).
		Join(ui.MiterJoin).
		MoveTo(r.X+r.W*0.20, r.Y+r.H*0.52).
		LineTo(r.X+r.W*0.42, r.Y+r.H*0.74).
		LineTo(r.X+r.W*0.80, r.Y+r.H*0.28)
	p.StrokePath(path, stroke, c)
}

// Close draws a square-capped cross.
func Close(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color) {
	pad := r.W * 0.25
	path := new(ui.Path).
		Cap(ui.SquareCap).
		MoveTo(r.X+pad, r.Y+pad).
		LineTo(r.X+r.W-pad, r.Y+r.H-pad).
		MoveTo(r.X+r.W-pad, r.Y+pad).
		LineTo(r.X+pad, r.Y+r.H-pad)
	p.StrokePath(path, stroke, c)
}

// Search draws a geometric lens icon.
func Search(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color) {
	cx := r.X + r.W*0.44
	cy := r.Y + r.H*0.44
	rad := r.W * 0.28
	p.StrokePath(new(ui.Path).Circle(cx, cy, rad), stroke, c)
	handle := new(ui.Path).
		Cap(ui.SquareCap).
		MoveTo(cx+rad*0.72, cy+rad*0.72).
		LineTo(r.X+r.W*0.84, r.Y+r.H*0.84)
	p.StrokePath(handle, stroke, c)
}

// Sun draws the daytime polarity icon.
func Sun(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color) {
	cx := r.X + r.W*0.5
	cy := r.Y + r.H*0.5
	rad := r.W * 0.21
	p.StrokePath(new(ui.Path).Circle(cx, cy, rad), stroke, c)
	rays := new(ui.Path).Cap(ui.SquareCap)
	for i := 0; i < 8; i++ {
		ang := float64(i) * math.Pi / 4
		cos, sin := float32(math.Cos(ang)), float32(math.Sin(ang))
		r0 := r.W * 0.34
		r1 := r.W * 0.45
		rays.MoveTo(cx+cos*r0, cy+sin*r0).LineTo(cx+cos*r1, cy+sin*r1)
	}
	p.StrokePath(rays, stroke, c)
}

// Moon draws the dark charcoal polarity icon.
func Moon(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color) {
	cx := r.X + r.W*0.5
	cy := r.Y + r.H*0.5
	rad := r.W * 0.34
	path := new(ui.Path).
		Join(ui.RoundJoin).
		MoveTo(cx+rad*0.18, cy-rad*0.95).
		CubeTo(cx-rad*0.72, cy-rad*0.82, cx-rad*0.92, cy+rad*0.25, cx-rad*0.25, cy+rad*0.78).
		CubeTo(cx+rad*0.22, cy+rad*1.08, cx+rad*0.85, cy+rad*0.78, cx+rad*0.92, cy+rad*0.25).
		CubeTo(cx+rad*0.30, cy+rad*0.50, cx-rad*0.25, cy+rad*0.10, cx+rad*0.18, cy-rad*0.95).
		Close()
	p.StrokePath(path, stroke, c)
}

// Bookmark returns an icon.Func drawing a crisp bookmark silhouette.
func Bookmark(filled bool) Func {
	return func(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color) {
		path := new(ui.Path).
			Join(ui.MiterJoin).
			MoveTo(r.X+r.W*0.26, r.Y+r.H*0.16).
			LineTo(r.X+r.W*0.74, r.Y+r.H*0.16).
			LineTo(r.X+r.W*0.74, r.Y+r.H*0.84).
			LineTo(r.X+r.W*0.50, r.Y+r.H*0.64).
			LineTo(r.X+r.W*0.26, r.Y+r.H*0.84).
			Close()
		if filled {
			p.FillPath(path, c)
		}
		p.StrokePath(path, stroke, c)
	}
}

// Doc draws a page icon with three prose rules.
func Doc(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color) {
	box := new(ui.Path).
		Join(ui.MiterJoin).
		MoveTo(r.X+r.W*0.22, r.Y+r.H*0.14).
		LineTo(r.X+r.W*0.64, r.Y+r.H*0.14).
		LineTo(r.X+r.W*0.78, r.Y+r.H*0.28).
		LineTo(r.X+r.W*0.78, r.Y+r.H*0.86).
		LineTo(r.X+r.W*0.22, r.Y+r.H*0.86).
		Close()
	p.StrokePath(box, stroke, c)
	lines := new(ui.Path).
		MoveTo(r.X+r.W*0.34, r.Y+r.H*0.44).LineTo(r.X+r.W*0.66, r.Y+r.H*0.44).
		MoveTo(r.X+r.W*0.34, r.Y+r.H*0.60).LineTo(r.X+r.W*0.66, r.Y+r.H*0.60).
		MoveTo(r.X+r.W*0.34, r.Y+r.H*0.74).LineTo(r.X+r.W*0.54, r.Y+r.H*0.74)
	p.StrokePath(lines, stroke, c)
}

// Print draws a sharp geometric printer glyph.
func Print(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color) {
	p.Stroke(ui.Rect{X: r.X + r.W*0.28, Y: r.Y + r.H*0.16, W: r.W * 0.44, H: r.H * 0.24}, c, 0, stroke)
	p.Stroke(ui.Rect{X: r.X + r.W*0.16, Y: r.Y + r.H*0.38, W: r.W * 0.68, H: r.H * 0.30}, c, 0, stroke)
	p.Stroke(ui.Rect{X: r.X + r.W*0.28, Y: r.Y + r.H*0.56, W: r.W * 0.44, H: r.H * 0.28}, c, 0, stroke)
}

// Info draws a framed information symbol.
func Info(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color) {
	p.Stroke(ui.Rect{X: r.X + r.W*0.14, Y: r.Y + r.H*0.14, W: r.W * 0.72, H: r.H * 0.72}, c, 0, stroke)
	p.Fill(ui.Rect{X: r.X + r.W*0.44, Y: r.Y + r.H*0.28, W: r.W * 0.12, H: r.H * 0.12}, c, 0)
	p.Line(r.X+r.W*0.50, r.Y+r.H*0.48, r.X+r.W*0.50, r.Y+r.H*0.74, stroke, c)
}

// AlertTriangle draws a sharp geometric warning triangle.
func AlertTriangle(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color) {
	tri := new(ui.Path).
		Join(ui.MiterJoin).
		MoveTo(r.X+r.W*0.50, r.Y+r.H*0.14).
		LineTo(r.X+r.W*0.88, r.Y+r.H*0.84).
		LineTo(r.X+r.W*0.12, r.Y+r.H*0.84).
		Close()
	p.StrokePath(tri, stroke, c)
	p.Line(r.X+r.W*0.50, r.Y+r.H*0.38, r.X+r.W*0.50, r.Y+r.H*0.60, stroke, c)
	p.Fill(ui.Rect{X: r.X + r.W*0.44, Y: r.Y + r.H*0.66, W: r.W * 0.12, H: r.H * 0.10}, c, 0)
}

// Layers draws a stacked print sheet icon.
func Layers(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color) {
	p.Stroke(ui.Rect{X: r.X + r.W*0.16, Y: r.Y + r.H*0.18, W: r.W * 0.56, H: r.H * 0.50}, c, 0, stroke)
	path := new(ui.Path).
		MoveTo(r.X+r.W*0.32, r.Y+r.H*0.78).
		LineTo(r.X+r.W*0.84, r.Y+r.H*0.78).
		LineTo(r.X+r.W*0.84, r.Y+r.H*0.32)
	p.StrokePath(path, stroke, c)
}

// Sliders draws a geometric control-toggle icon.
func Sliders(p *ui.Painter, r ui.Rect, stroke float32, c ui.Color) {
	p.Line(r.X+r.W*0.14, r.Y+r.H*0.32, r.X+r.W*0.86, r.Y+r.H*0.32, stroke, c)
	p.Fill(ui.Rect{X: r.X + r.W*0.26, Y: r.Y + r.H*0.20, W: r.W * 0.18, H: r.H * 0.24}, c, 0)
	p.Line(r.X+r.W*0.14, r.Y+r.H*0.68, r.X+r.W*0.86, r.Y+r.H*0.68, stroke, c)
	p.Fill(ui.Rect{X: r.X + r.W*0.56, Y: r.Y + r.H*0.56, W: r.W * 0.18, H: r.H * 0.24}, c, 0)
}
