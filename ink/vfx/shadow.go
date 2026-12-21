package vfx

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// DefaultShadowCellSize is the fine sub-DIP dot size for overlay IGN Bloom shadows.
const DefaultShadowCellSize float32 = 0.85

// ShadowVariant selects the rendering style for DrawShadow.
type ShadowVariant uint8

const (
	// ShadowBloom uses IGN-smoothed Radial Bloom quadratic fade + micro-dot breathing halo (v2.0 default).
	ShadowBloom ShadowVariant = iota
	// ShadowCrispBayer fills the exact offset rectangle uniformly with ordered Bayer dots.
	ShadowCrispBayer
	// ShadowSolid fills the exact offset rectangle with solid translucent ink.
	ShadowSolid
)

// ShadowOptions configures the unified vfx.Shadow primitive.
type ShadowOptions struct {
	Variant    ShadowVariant
	OffsetX    float32
	OffsetY    float32
	Spread     float32
	CellSize   float32 // Default 0.85 (sub-DIP crispness on HiDPI)
	Density    float32 // Core threshold coverage (0..1)
	Color      ui.Color
	MicroColor ui.Color // Outer delicate micro-dot halo color (ShadowBloom)
}

const shadowSrc = `package main

var CellSize float
var Density float
var Ink vec4
var MicroInk vec4
var Fade float
var Spread float
var ShadowInset vec2
var ShadowCardSize vec2

func fmod(x float, y float) float {
	return x - y*floor(x/y)
}

func bayer4(x float, y float) float {
	xi := int(fmod(floor(x), 4.0))
	yi := int(fmod(floor(y), 4.0))
	if xi < 0 { xi = xi + 4 }
	if yi < 0 { yi = yi + 4 }
	idx := yi*4 + xi
	if idx == 0 { return 0.5 / 16.0 }
	if idx == 1 { return 8.5 / 16.0 }
	if idx == 2 { return 2.5 / 16.0 }
	if idx == 3 { return 10.5 / 16.0 }
	if idx == 4 { return 12.5 / 16.0 }
	if idx == 5 { return 4.5 / 16.0 }
	if idx == 6 { return 14.5 / 16.0 }
	if idx == 7 { return 6.5 / 16.0 }
	if idx == 8 { return 3.5 / 16.0 }
	if idx == 9 { return 11.5 / 16.0 }
	if idx == 10 { return 1.5 / 16.0 }
	if idx == 11 { return 9.5 / 16.0 }
	if idx == 12 { return 15.5 / 16.0 }
	if idx == 13 { return 7.5 / 16.0 }
	if idx == 14 { return 13.5 / 16.0 }
	return 5.5 / 16.0
}

func sdBox(p vec2, b vec2) float {
	d := abs(p) - b
	return length(max(d, vec2(0.0))) + min(max(d.x, d.y), 0.0)
}

func ign(gid vec2) float {
	return fract(52.9829189 * fract(dot(gid, vec2(0.06711056, 0.00583715))))
}

func Fragment(dst vec4, pos vec2) vec4 {
	cell := max(CellSize, 0.5)
	gid := floor(pos / cell)
	local := fract(pos / cell)
	thBayer := bayer4(gid.x, gid.y)
	thIGN := ign(gid)

	if Fade > 0.5 {
		center := ShadowInset + ShadowCardSize*0.5
		cellCenter := (gid + vec2(0.5)) * cell
		dist := sdBox(cellCenter-center, ShadowCardSize*0.5)
		falloff := max(Spread, 2.0)
		t := clamp(dist/falloff, 0.0, 1.0)
		if t >= 0.995 {
			return vec4(0.0)
		}
		f := 1.0 - smoothstep(0.0, 1.0, t)
		dens := Density * f * f
		if dens <= 0.015 {
			return vec4(0.0)
		}
		ignMix := 1.0 - smoothstep(6.0, 22.0, falloff)
		th := mix(thBayer, thIGN, ignMix*0.88)
		if dens < th*0.90 {
			if dens > 0.030 && MicroInk.a > 0.001 && abs(local.x-0.5) < 0.14 && abs(local.y-0.5) < 0.14 {
				a := MicroInk.a * clamp(dens*2.4, 0.22, 1.0)
				return vec4(MicroInk.rgb*a, a)
			}
			return vec4(0.0)
		}
		half := mix(0.15, 0.44, clamp(dens*1.20, 0.0, 1.0))
		if abs(local.x-0.5) <= half && abs(local.y-0.5) <= half {
			a := Ink.a * mix(0.58, 1.0, clamp(dens*1.22, 0.0, 1.0))
			return vec4(Ink.rgb*a, a)
		}
		return vec4(0.0)
	}

	if Density <= 0.015 {
		return vec4(0.0)
	}
	if Density > thBayer {
		half := mix(0.18, 0.43, clamp(Density*1.05, 0.0, 1.0))
		if abs(local.x-0.5) <= half && abs(local.y-0.5) <= half {
			a := Ink.a
			return vec4(Ink.rgb*a, a)
		}
	}
	return vec4(0.0)
}
`

var (
	shadowShader = shader.MustCompile(shadowSrc)
	uSCell       = shadowShader.Uniform("CellSize")
	uSDensity    = shadowShader.Uniform("Density")
	uSInk        = shadowShader.Uniform("Ink")
	uSMicroInk   = shadowShader.Uniform("MicroInk")
	uSFade       = shadowShader.Uniform("Fade")
	uSSpread     = shadowShader.Uniform("Spread")
	uSInset      = shadowShader.Uniform("ShadowInset")
	uSCardSize   = shadowShader.Uniform("ShadowCardSize")
)

// DrawShadow renders a cast shadow behind cardRect using the configured variant.
func DrawShadow(p *ui.Painter, cardRect ui.Rect, opts ShadowOptions) {
	if opts.Color.A == 0 {
		return
	}
	if opts.Variant == ShadowSolid {
		p.Fill(ui.Rect{
			X: cardRect.X + opts.OffsetX,
			Y: cardRect.Y + opts.OffsetY,
			W: cardRect.W,
			H: cardRect.H,
		}, opts.Color, 0)
		return
	}
	if opts.Density <= 0 {
		return
	}
	cell := opts.CellSize
	if cell <= 0 {
		cell = DefaultShadowCellSize
	}
	if opts.Variant == ShadowCrispBayer {
		sh := ui.Rect{
			X: cardRect.X + opts.OffsetX,
			Y: cardRect.Y + opts.OffsetY,
			W: cardRect.W,
			H: cardRect.H,
		}
		v := shadowShader.NewValues().
			Float(uSCell, cell).
			Float(uSDensity, opts.Density).
			Color(uSInk, opts.Color).
			Float(uSFade, 0)
		shadowShader.Draw(p, sh, shader.Options{Values: v})
		return
	}

	spread := opts.Spread
	if spread <= 0 {
		spread = 12
	}
	pad := spread + cell*2 + 6
	env := ui.Rect{
		X: cardRect.X + opts.OffsetX - pad,
		Y: cardRect.Y + opts.OffsetY - pad,
		W: cardRect.W + pad*2,
		H: cardRect.H + pad*2,
	}
	micro := opts.MicroColor
	if micro.A == 0 {
		micro = opts.Color
		micro.A = uint8(float32(micro.A) * 0.45)
	}
	v := shadowShader.NewValues().
		Float(uSCell, cell).
		Float(uSDensity, opts.Density).
		Color(uSInk, opts.Color).
		Color(uSMicroInk, micro).
		Float(uSFade, 1).
		Float(uSSpread, spread).
		Vec2(uSInset, pad, pad).
		Vec2(uSCardSize, cardRect.W, cardRect.H)
	shadowShader.Draw(p, env, shader.Options{Values: v})
}

// DrawElevationShadow renders the v2.0 3-tier overlay-only vertical IGN Bloom shadow.
// ElevationNone draws nothing (standard cards, buttons, and inputs stay flat).
func DrawElevationShadow(p *ui.Painter, cardRect ui.Rect, elev theme.Elevation, t theme.Tokens) {
	if elev == theme.ElevationNone {
		return
	}
	pal := t.Palette
	dx, dy := t.ShadowOffset(elev)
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
	DrawShadow(p, cardRect, ShadowOptions{
		Variant:    ShadowBloom,
		OffsetX:    dx,
		OffsetY:    dy,
		Spread:     spread,
		CellSize:   t.Metrics.ShadowCellSize,
		Density:    density,
		Color:      col,
		MicroColor: micro,
	})
}
