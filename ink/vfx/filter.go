package vfx

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

const layerFilterSrc = `package main

var Mode float
var CellSize float
var Strength float
var Levels float
var Saturation float
var Contrast float
var AngleRad float
var DarkColor vec4
var LightColor vec4

func fmod(x float, y float) float { return x - y*floor(x/y) }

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

func adjust(c vec3) vec3 {
	cc := clamp((c-vec3(0.5))*Contrast+vec3(0.5), vec3(0.0), vec3(1.0))
	lum := dot(cc, vec3(0.299, 0.587, 0.114))
	return clamp(mix(vec3(lum), cc, Saturation), vec3(0.0), vec3(1.0))
}

func LayerEffect(pos vec2) vec4 {
	raw := layerAt(pos)
	if raw.a <= 0.002 {
		return raw
	}
	baseRGB := adjust(raw.rgb / max(raw.a, 0.002))
	if Mode < 0.5 || Strength <= 0.005 {
		return vec4(baseRGB*raw.a, raw.a)
	}
	cell := max(CellSize, 1.0)
	steps := max(Levels-1.0, 1.0)
	if Mode < 1.5 {
		gid := floor(pos / cell)
		sp := (gid + vec2(0.5)) * cell
		s := layerSample(sp)
		if s.a <= 0.002 {
			return raw
		}
		sc := adjust(s.rgb / max(s.a, 0.002))
		th := bayer4(gid.x, gid.y)
		bias := (th - 0.5) * 0.90
		q := clamp(floor(sc*steps+0.5+bias)/steps, vec3(0.0), vec3(1.0))
		out := mix(baseRGB, q, clamp(Strength, 0.0, 1.0))
		return vec4(out*raw.a, raw.a)
	}
	if Mode < 2.5 {
		pitch := max(cell*2.0, 2.6)
		ca := cos(AngleRad)
		sa := sin(AngleRad)
		rx := pos.x*ca - pos.y*sa
		ry := pos.x*sa + pos.y*ca
		cx := rx - pitch*floor(rx/pitch) - pitch*0.5
		cy := ry - pitch*floor(ry/pitch) - pitch*0.5
		cellX := (rx - cx)*ca + (ry - cy)*sa
		cellY := -(rx - cx)*sa + (ry - cy)*ca
		s := layerSample(vec2(cellX, cellY))
		sc := baseRGB
		if s.a > 0.002 {
			sc = adjust(s.rgb / max(s.a, 0.002))
		}
		lum := dot(sc, vec3(0.299, 0.587, 0.114))
		cov := clamp(1.0-lum, 0.0, 1.0)
		r := (pitch * 0.65) * sqrt(cov)
		aa := 0.55 / max(pixelScale(), 1.0)
		mask := 1.0 - smoothstep(r-aa, r+aa, sqrt(cx*cx+cy*cy))
		tint := clamp(floor(sc*steps+0.5)/steps, vec3(0.0), vec3(1.0))
		dotInk := mix(DarkColor.rgb, tint, 0.60)
		fx := mix(LightColor.rgb, dotInk, mask)
		out := mix(baseRGB, fx, clamp(Strength, 0.0, 1.0))
		return vec4(out*raw.a, raw.a)
	}
	pitch := max(cell*2.2, 3.0)
	gid := floor(pos / pitch)
	center := (gid + vec2(0.5)) * pitch
	s := layerSample(center)
	sc := vec3(0.0)
	if s.a > 0.002 {
		sc = adjust(s.rgb / max(s.a, 0.002))
	}
	lum := dot(sc, vec3(0.299, 0.587, 0.114))
	lScaled := clamp((lum-0.12)/0.80, 0.0, 1.0)
	r := (pitch * 0.45) * sqrt(lScaled)
	aa := 0.55 / max(pixelScale(), 1.0)
	mask := 0.0
	if lScaled > 0.03 {
		mask = 1.0 - smoothstep(r-aa, r+aa, length(pos-center))
	}
	dotCol := mix(LightColor.rgb, sc, clamp(Saturation*0.40, 0.0, 0.50))
	fx := mix(DarkColor.rgb, dotCol, mask)
	out := mix(baseRGB, fx, clamp(Strength, 0.0, 1.0))
	return vec4(out*raw.a, raw.a)
}
`

var (
	filterShader = shader.MustCompile(layerFilterSrc)
	uFlMode      = filterShader.Uniform("Mode")
	uFlCell      = filterShader.Uniform("CellSize")
	uFlStrength  = filterShader.Uniform("Strength")
	uFlLevels    = filterShader.Uniform("Levels")
	uFlSat       = filterShader.Uniform("Saturation")
	uFlContrast  = filterShader.Uniform("Contrast")
	uFlAngle     = filterShader.Uniform("AngleRad")
	uFlDark      = filterShader.Uniform("DarkColor")
	uFlLight     = filterShader.Uniform("LightColor")
)

// FilterOptions configures NewFilterEffect, which post-processes an entire UI subtree
// via MyGo's native shader.LayerEffect. Reserve for targeted hero cards, posters,
// media frames, or root-level monochrome filters — avoid wrapping large lists.
type FilterOptions struct {
	Mode       StylizeMode
	CellSize   float32
	Strength   float32
	Levels     float32
	Saturation float32
	Contrast   float32
	AngleDeg   float32
	DarkColor  ui.Color
	LightColor ui.Color
}

// NewFilterEffect builds a reusable MyGo ui.Effect for Element.Effect(...).
func NewFilterEffect(opts FilterOptions) ui.Effect {
	cell := opts.CellSize
	if cell <= 0 {
		cell = DefaultCellSize
	}
	levels := opts.Levels
	if levels < 2 {
		levels = 2
	}
	contrast := opts.Contrast
	if contrast <= 0 {
		contrast = 1.0
	}
	deg := opts.AngleDeg
	if deg == 0 {
		deg = 10
	}
	rad := float32(float64(deg) * math.Pi / 180.0)
	v := filterShader.NewValues().
		Float(uFlMode, float32(opts.Mode)).
		Float(uFlCell, cell).
		Float(uFlStrength, opts.Strength).
		Float(uFlLevels, levels).
		Float(uFlSat, opts.Saturation).
		Float(uFlContrast, contrast).
		Float(uFlAngle, rad).
		Color(uFlDark, opts.DarkColor).
		Color(uFlLight, opts.LightColor)
	return filterShader.Effect(shader.Options{
		Values:          v,
		MaxSampleOffset: ui.Point{X: cell * 3, Y: cell * 3},
	})
}
