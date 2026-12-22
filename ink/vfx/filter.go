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
var Threshold float
var AngleRad float
var HalftoneStyle float
var Jitter float
var Seed float
var InkColor vec4
var PaperColor vec4
` + inkScreenPreamble + `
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
	stylized := stylizeCore(pos, base)
	if Mode > 1.5 {
		// Preserve solid ink strokes and paper fields so 12-14px Chinese text stays
		// legible under the Halftone family while midtones still render as dots.
		lum := dot(base, vec3(0.299, 0.587, 0.114))
		cov := inkCoverage(lum)
		solid := max(smoothstep(0.55, 0.9, cov), 1.0 - smoothstep(0.10, 0.45, cov))
		stylized = mix(stylized, base, clamp(solid, 0.0, 1.0) * 0.88)
	}
	return vec4(stylized*raw.a, raw.a)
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
	uFlThreshold = filterShader.Uniform("Threshold")
	uFlAngle     = filterShader.Uniform("AngleRad")
	uFlStyle     = filterShader.Uniform("HalftoneStyle")
	uFlJitter    = filterShader.Uniform("Jitter")
	uFlSeed      = filterShader.Uniform("Seed")
	uFlDark      = filterShader.Uniform("InkColor")
	uFlLight     = filterShader.Uniform("PaperColor")
)

// FilterOptions configures NewFilterEffect, which post-processes an entire UI subtree
// via MyGo's native shader.LayerEffect. Reserve for targeted hero cards, posters,
// media frames, or root-level monochrome filters — avoid wrapping large lists.
// The zero value is a safe no-op (no offscreen FBO pass).
type FilterOptions struct {
	Mode          StylizeMode
	CellSize      float32
	Strength      float32
	Levels        float32
	Saturation    float32 // 0 defaults to 1.0; use Desaturate for monochrome
	Desaturate    bool    // Explicit monochrome B&W conversion
	Contrast      float32 // 0 defaults to 1.0
	Threshold     float32 // 0..0.9 coverage cutoff; suppresses low-tone background noise
	AngleDeg      float32 // Screen angle (0 = orthogonal grid)
	HalftoneStyle HalftoneStyle
	Jitter        float32 // Halftone lattice randomness (0..0.85)
	Seed          float32 // Deterministic seed for halftone jitter / stipple
	DarkColor     ui.Color
	LightColor    ui.Color
}

// NewFilterEffect builds a reusable MyGo ui.Effect for Element.Effect(...).
func NewFilterEffect(opts FilterOptions) ui.Effect {
	cell, levels, contrast, rad := normalizeStylizeParams(opts.CellSize, opts.Levels, opts.Contrast, opts.AngleDeg)
	threshold := opts.Threshold
	if threshold < 0 {
		threshold = 0
	}
	if threshold > 0.92 {
		threshold = 0.92
	}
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
		Float(uFlThreshold, threshold).
		Float(uFlAngle, rad).
		Float(uFlStyle, float32(opts.HalftoneStyle)).
		Float(uFlJitter, opts.Jitter).
		Float(uFlSeed, opts.Seed).
		Color(uFlDark, opts.DarkColor).
		Color(uFlLight, opts.LightColor)
	return filterShader.Effect(shader.Options{
		Values:          v,
		MaxSampleOffset: ui.Point{X: cell * 3, Y: cell * 3},
	})
}
