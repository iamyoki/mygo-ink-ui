package vfx

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// DefaultShadowCellSize is the fine sub-DIP dot size for overlay IGN Bloom shadows.
const DefaultShadowCellSize float32 = 0.85

// ShadowVariant selects the rendering style for DrawShadow.
type ShadowVariant uint8

const (
	// ShadowHalftone uses IGN-smoothed Radial Bloom quadratic fade + micro-dot breathing halo (v2.0 default).
	ShadowHalftone ShadowVariant = iota
	// ShadowBayer fills the exact offset rectangle uniformly with ordered Bayer dots.
	ShadowBayer
)

// ShadowOptions configures the unified vfx.Shadow primitive.
type ShadowOptions struct {
	Variant    ShadowVariant
	OffsetY    float32
	Spread     float32 // Expands the cast silhouette outward on every side (CSS box-shadow spread)
	Blur       float32 // Soft falloff width outside the silhouette (CSS box-shadow blur; default 12)
	CellSize   float32 // Default 0.85 (sub-DIP crispness on HiDPI)
	Density    float32 // Core threshold coverage (0..1)
	Color      ui.Color
	MicroColor ui.Color // Outer delicate micro-dot halo color (ShadowHalftone)
	Opacity    float32  // 0..1 override for Color / MicroColor alpha (default 1)
}

const shadowSrc = `package main

var CellSize float
var Density float
var Ink vec4
var MicroInk vec4
var Fade float
var Blur float
var ShadowCenter vec2
var ShadowHalf vec2
` + inkScreenPreamble + `
func sdBox(p vec2, b vec2) float {
	d := abs(p) - b
	return length(max(d, vec2(0.0))) + min(max(d.x, d.y), 0.0)
}

func Fragment(dst vec4, pos vec2) vec4 {
	cell := max(CellSize, 0.5)
	gid := floor(pos / cell)
	local := fract(pos / cell)
	if Density <= 0.015 {
		return vec4(0.0)
	}
	cellCenter := (gid + vec2(0.5)) * cell
	dist := sdBox(cellCenter - ShadowCenter, ShadowHalf)
	blur := max(Blur, 0.001)
	t := clamp(dist / blur, 0.0, 1.0)
	f := 1.0 - smoothstep(0.0, 1.0, t)
	dens := Density * f * f
	if dens <= 0.015 {
		return vec4(0.0)
	}
	thBayer := bayer4(gid.x, gid.y)
	if Fade > 0.5 {
		thIGN := ign(gid)
		ignMix := 1.0 - smoothstep(6.0, 22.0, blur)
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
	if dens > thBayer {
		half := mix(0.18, 0.43, clamp(dens*1.05, 0.0, 1.0))
		if abs(local.x-0.5) <= half && abs(local.y-0.5) <= half {
			a := Ink.a * mix(0.58, 1.0, clamp(dens*1.22, 0.0, 1.0))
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
	uSBlur       = shadowShader.Uniform("Blur")
	uSCenter     = shadowShader.Uniform("ShadowCenter")
	uSHalf       = shadowShader.Uniform("ShadowHalf")
)

// DrawShadow renders a vertical cast shadow behind cardRect using the configured variant.
func DrawShadow(p *ui.Painter, cardRect ui.Rect, opts ShadowOptions) {
	if opts.Opacity > 0 && opts.Opacity < 1 {
		opts.Color.A = uint8(float32(opts.Color.A) * opts.Opacity)
		if opts.MicroColor.A > 0 {
			opts.MicroColor.A = uint8(float32(opts.MicroColor.A) * opts.Opacity)
		}
	}
	if opts.Color.A == 0 || opts.Density <= 0 {
		return
	}
	cell := opts.CellSize
	if cell <= 0 {
		cell = DefaultShadowCellSize
	}
	spread := opts.Spread
	if spread < 0 {
		spread = 0
	}
	blur := opts.Blur
	if blur <= 0 {
		blur = 12
	}
	margin := cell*2 + 4
	pad := spread + blur + margin
	env := ui.Rect{
		X: cardRect.X - pad,
		Y: cardRect.Y + opts.OffsetY - pad,
		W: cardRect.W + pad*2,
		H: cardRect.H + pad*2,
	}
	cx := cardRect.X + cardRect.W*0.5
	cy := cardRect.Y + cardRect.H*0.5 + opts.OffsetY
	fade := float32(0)
	if opts.Variant != ShadowBayer {
		fade = 1
	}
	v := shadowShader.NewValues().
		Float(uSCell, cell).
		Float(uSDensity, opts.Density).
		Color(uSInk, opts.Color).
		Float(uSFade, fade).
		Float(uSBlur, blur).
		Vec2(uSCenter, cx-env.X, cy-env.Y).
		Vec2(uSHalf, cardRect.W*0.5+spread, cardRect.H*0.5+spread)
	if fade > 0.5 {
		micro := opts.MicroColor
		if micro.A == 0 {
			micro = opts.Color
			micro.A = uint8(float32(micro.A) * 0.45)
		}
		v.Color(uSMicroInk, micro)
	}
	shadowShader.Draw(p, env, shader.Options{Values: v})
}
