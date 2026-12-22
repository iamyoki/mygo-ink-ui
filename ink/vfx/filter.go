package vfx

import (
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
var InkColor vec4
var PaperColor vec4
` + bayer4Preamble + `
func sampleAt(p vec2, fallback vec3) vec3 {
	s := layerSample(p)
	if s.a <= 0.002 {
		return fallback
	}
	return adjustColor(s.rgb / max(s.a, 0.002))
}
` + stylizeCoreBody + `
func LayerEffect(pos vec2) vec4 {
	raw := layerAt(pos)
	if raw.a <= 0.002 {
		return raw
	}
	base := adjustColor(raw.rgb / max(raw.a, 0.002))
	return vec4(stylizeCore(pos, base)*raw.a, raw.a)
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
	uFlDark      = filterShader.Uniform("InkColor")
	uFlLight     = filterShader.Uniform("PaperColor")
)

// FilterOptions configures NewFilterEffect, which post-processes an entire UI subtree
// via MyGo's native shader.LayerEffect. Reserve for targeted hero cards, posters,
// media frames, or root-level monochrome filters — avoid wrapping large lists.
// The zero value is a safe no-op (no offscreen FBO pass).
type FilterOptions struct {
	Mode       StylizeMode
	CellSize   float32
	Strength   float32
	Levels     float32
	Saturation float32 // 0 defaults to 1.0; use Desaturate for monochrome
	Desaturate bool    // Explicit monochrome B&W conversion
	Contrast   float32 // 0 defaults to 1.0
	AngleDeg   float32
	DarkColor  ui.Color
	LightColor ui.Color
}

// NewFilterEffect builds a reusable MyGo ui.Effect for Element.Effect(...).
func NewFilterEffect(opts FilterOptions) ui.Effect {
	cell, levels, contrast, rad := normalizeStylizeParams(opts.CellSize, opts.Levels, opts.Contrast, opts.AngleDeg)
	sat := opts.Saturation
	if opts.Desaturate {
		sat = 0
	} else if sat <= 0 {
		sat = 1.0
	}
	v := filterShader.NewValues().
		Float(uFlMode, float32(opts.Mode)).
		Float(uFlCell, cell).
		Float(uFlStrength, opts.Strength).
		Float(uFlLevels, levels).
		Float(uFlSat, sat).
		Float(uFlContrast, contrast).
		Float(uFlAngle, rad).
		Color(uFlDark, opts.DarkColor).
		Color(uFlLight, opts.LightColor)
	return filterShader.Effect(shader.Options{
		Values:          v,
		MaxSampleOffset: ui.Point{X: cell * 3, Y: cell * 3},
	})
}
