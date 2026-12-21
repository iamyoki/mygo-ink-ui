package vfx

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// DrawHRule paints an axis-aligned horizontal rule snapped to whole DIPs so 1px
// internal dividers never shimmer or vary in apparent thickness while scrolling.
func DrawHRule(p *ui.Painter, x, y, w, thickness float32, c ui.Color) {
	if w <= 0 || thickness <= 0 || c.A == 0 {
		return
	}
	sx := float32(math.Round(float64(x)))
	sy := float32(math.Floor(float64(y)))
	sw := float32(math.Round(float64(w)))
	sh := float32(math.Max(1, math.Round(float64(thickness))))
	p.Fill(ui.Rect{X: sx, Y: sy, W: sw, H: sh}, c, 0)
}

// DrawVRule paints an axis-aligned vertical rule snapped to whole DIPs so 1px
// internal dividers stay razor-uniform across fractional layouts and scrolling.
func DrawVRule(p *ui.Painter, x, y, h, thickness float32, c ui.Color) {
	if h <= 0 || thickness <= 0 || c.A == 0 {
		return
	}
	sx := float32(math.Floor(float64(x)))
	sy := float32(math.Round(float64(y)))
	sw := float32(math.Max(1, math.Round(float64(thickness))))
	sh := float32(math.Round(float64(h)))
	p.Fill(ui.Rect{X: sx, Y: sy, W: sw, H: sh}, c, 0)
}
