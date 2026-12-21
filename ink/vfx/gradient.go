package vfx

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

const gradientSrc = `package main

var CellSize float
var Mode float
var ColorA vec4
var ColorB vec4
var Center vec2
var Radius float
var Levels float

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

func Fragment(dst vec4, pos vec2) vec4 {
	sz := max(rectSize(), vec2(1.0))
	cell := max(CellSize, 1.0)
	gid := floor(pos / cell)
	uv := clamp((gid*cell + vec2(cell*0.5))/sz, vec2(0.0), vec2(1.0))

	t := uv.x
	if Mode == 1.0 {
		t = uv.y
	} else if Mode == 2.0 {
		t = clamp(uv.x*0.65+uv.y*0.35, 0.0, 1.0)
	} else if Mode == 3.0 {
		c := uv - Center
		c.x = c.x * (sz.x / max(sz.y, 1.0))
		rad := max(Radius, 0.1)
		t = clamp(length(c)/rad, 0.0, 1.0)
	}

	th := bayer4(gid.x, gid.y)
	steps := max(Levels-1.0, 1.0)
	qt := clamp(floor(t*steps+th)/steps, 0.0, 1.0)
	col := mix(ColorA, ColorB, qt)
	return vec4(col.rgb*col.a, col.a)
}
`

// scanProgressSrc paints a clean solid theme-colored fill with a purely vertical,
// 100% Bayer-dithered scanning glow beam (no flat white cutout slab).
const scanProgressSrc = `package main

var Progress float
var Phase float
var CellSize float
var FillColor vec4
var GlowColor vec4
var TrackColor vec4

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

func Fragment(dst vec4, pos vec2) vec4 {
	sz := max(rectSize(), vec2(1.0))
	u := clamp(pos.x/sz.x, 0.0, 1.0)
	if u > Progress {
		return vec4(TrackColor.rgb*TrackColor.a, TrackColor.a)
	}
	col := FillColor.rgb
	a := FillColor.a
	if Phase >= 0.0 && Progress > 0.02 {
		cell := max(CellSize, 1.0)
		gid := floor(pos / cell)
		local := fract(pos / cell)
		cellU := clamp(((gid.x+0.5)*cell)/sz.x, 0.0, 1.0)
		beamW := max(min(Progress*0.28, 0.16), 0.06)
		t := Phase - floor(Phase)
		head := t*(Progress+beamW*1.6) - beamW*0.8
		d := abs(cellU - head)
		glow := 1.0 - smoothstep(0.0, beamW*0.5, d)
		edge := smoothstep(0.0, 0.02, cellU) * smoothstep(Progress, Progress-0.015, cellU)
		dens := glow * glow * edge * 0.84
		th := bayer4(gid.x, gid.y)
		if dens > th*0.96 && dens > 0.04 {
			half := mix(0.20, 0.44, clamp(dens*1.15, 0.0, 1.0))
			if abs(local.x-0.5) <= half && abs(local.y-0.5) <= half {
				col = mix(col, GlowColor.rgb, mix(0.32, 0.72, dens))
			}
		}
	}
	return vec4(col*a, a)
}
`

var (
	gradShader = shader.MustCompile(gradientSrc)
	uGCell     = gradShader.Uniform("CellSize")
	uGMode     = gradShader.Uniform("Mode")
	uGColorA   = gradShader.Uniform("ColorA")
	uGColorB   = gradShader.Uniform("ColorB")
	uGCenter   = gradShader.Uniform("Center")
	uGRadius   = gradShader.Uniform("Radius")
	uGLevels   = gradShader.Uniform("Levels")

	scanProgShader = shader.MustCompile(scanProgressSrc)
	uSPProg        = scanProgShader.Uniform("Progress")
	uSPPhase       = scanProgShader.Uniform("Phase")
	uSPCell        = scanProgShader.Uniform("CellSize")
	uSPFill        = scanProgShader.Uniform("FillColor")
	uSPGlow        = scanProgShader.Uniform("GlowColor")
	uSPTrack       = scanProgShader.Uniform("TrackColor")
)

// GradientMode selects the direction/geometry of DrawGradient.
type GradientMode float32

const (
	GradientLinearRight    GradientMode = 0
	GradientLinearDown     GradientMode = 1
	GradientLinearDiagonal GradientMode = 2
	GradientRadial         GradientMode = 3
)

// DrawGradient paints a Bayer 4×4 ordered-dither gradient between colorA and colorB.
func DrawGradient(p *ui.Painter, r ui.Rect, mode GradientMode, colorA, colorB ui.Color, cellSize, levels float32) {
	DrawGradientAt(p, r, mode, colorA, colorB, r.W*0.5, r.H*0.5, 0.72, cellSize, levels)
}

// DrawGradientAt paints a Bayer dither gradient with custom radial center (element-local) & radiusNorm.
func DrawGradientAt(p *ui.Painter, r ui.Rect, mode GradientMode, colorA, colorB ui.Color, cx, cy, radiusNorm, cellSize, levels float32) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	if cellSize <= 0 {
		cellSize = DefaultCellSize
	}
	if levels < 2 {
		levels = 2
	}
	if radiusNorm <= 0 {
		radiusNorm = 0.72
	}
	v := gradShader.NewValues().
		Float(uGCell, cellSize).
		Float(uGMode, float32(mode)).
		Color(uGColorA, colorA).
		Color(uGColorB, colorB).
		Vec2(uGCenter, cx/r.W, cy/r.H).
		Float(uGRadius, radiusNorm).
		Float(uGLevels, levels)
	gradShader.Draw(p, r, shader.Options{Values: v})
}

// DrawScanProgress paints a solid fill with a vertical, Bayer-dithered scanning glow beam.
// Pass phase < 0 for a static fill.
func DrawScanProgress(p *ui.Painter, r ui.Rect, progress, phase, cellSize float32, fill, glow, track ui.Color) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}
	if cellSize <= 0 {
		cellSize = DefaultCellSize
	}
	v := scanProgShader.NewValues().
		Float(uSPProg, progress).
		Float(uSPPhase, phase).
		Float(uSPCell, cellSize).
		Color(uSPFill, fill).
		Color(uSPGlow, glow).
		Color(uSPTrack, track)
	scanProgShader.Draw(p, r, shader.Options{Values: v})
}
