package vfx

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// StylizeMode picks the screen technique used by DrawStylizedImage and NewFilterEffect.
type StylizeMode float32

const (
	StylizeOriginal StylizeMode = 0
	StylizeBayer    StylizeMode = 1
	StylizeHalftone StylizeMode = 2
)

// StylizeOptions controls real-time image posterization & screen stylization.
type StylizeOptions struct {
	Mode          StylizeMode
	CellSize      float32 // Default 1.5
	Strength      float32 // 0..1 blend over adjusted base photo
	Levels        float32 // 2..16 color levels
	Saturation    float32 // 0..1.6 (0 = monochrome B&W)
	Contrast      float32 // 0.6..1.8
	Threshold     float32 // 0..0.9 coverage cutoff; suppresses low-tone background noise
	AngleDeg      float32 // Screen angle for StylizeHalftone (0 = orthogonal grid)
	HalftoneStyle HalftoneStyle
	Jitter        float32 // Halftone lattice randomness (0..0.85)
	Seed          float32 // Deterministic seed for halftone jitter / stipple
	PaperColor    ui.Color
	InkColor      ui.Color
}

const stylizedImageSrc = `package main

var CellSize float
var Mode float
var Strength float
var Levels float
var Saturation float
var Contrast float
var Threshold float
var AngleRad float
var HalftoneStyle float
var Jitter float
var Seed float
var PaperColor vec4
var InkColor vec4
` + inkScreenPreamble + `
func coverPortraitUV(p vec2, sz vec2, imgSz vec2) vec2 {
	uv := clamp(p/sz, vec2(0.0), vec2(1.0))
	imgAspect := imgSz.x / max(imgSz.y, 1.0)
	boxAspect := sz.x / max(sz.y, 1.0)
	if imgAspect > boxAspect {
		sc := boxAspect / imgAspect
		uv.x = (uv.x-0.5)*sc + 0.5
	} else {
		sc := imgAspect / boxAspect
		uv.y = (uv.y-0.5)*sc + 0.42
	}
	return clamp(uv, vec2(0.0), vec2(1.0))
}

func sampleAt(p vec2, fallback vec3) vec3 {
	sz := max(rectSize(), vec2(1.0))
	imgSz := image0Size()
	return adjustColor(image0Sample(coverPortraitUV(p, sz, imgSz) * imgSz).rgb)
}
` + stylizeCoreBody + `
func Fragment(dst vec4, pos vec2) vec4 {
	sz := max(rectSize(), vec2(1.0))
	imgSz := image0Size()
	if imgSz.x < 1.0 || imgSz.y < 1.0 {
		return PaperColor
	}
	base := adjustColor(image0Sample(coverPortraitUV(pos, sz, imgSz) * imgSz).rgb)
	return vec4(stylizeCore(pos, base), 1.0)
}
`

const revealSrc = `package main

var CellSize float
var Progress float
var PaperColor vec4
var InkColor vec4
var AccentColor vec4
var UseAccent float
` + inkScreenPreamble + `
func coverUV(p vec2, sz vec2, imgSz vec2) vec2 {
	uv := clamp(p/sz, vec2(0.0), vec2(1.0))
	imgAspect := imgSz.x / max(imgSz.y, 1.0)
	boxAspect := sz.x / max(sz.y, 1.0)
	if imgAspect > boxAspect {
		sc := boxAspect / imgAspect
		uv.x = (uv.x-0.5)*sc + 0.5
	} else {
		sc := imgAspect / boxAspect
		uv.y = (uv.y-0.5)*sc + 0.5
	}
	return clamp(uv, vec2(0.0), vec2(1.0))
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := max(rectSize(), vec2(1.0))
	imgSz := image0Size()
	if imgSz.x < 1.0 || imgSz.y < 1.0 {
		return PaperColor
	}
	p := clamp(Progress, 0.0, 1.0)
	if p >= 0.99 {
		return image0Sample(coverUV(pos, sz, imgSz) * imgSz)
	}
	baseCell := max(CellSize, 1.0)
	cell := max(mix(baseCell*3.6, baseCell*0.9, smoothstep(0.0, 0.88, p)), 1.0)
	gid := floor(pos / cell)
	samplePos := (gid + vec2(0.5)) * cell
	uv := coverUV(samplePos, sz, imgSz)
	boxUV := clamp(samplePos/sz, vec2(0.0), vec2(1.0))
	src := image0Sample(uv * imgSz)
	lum := dot(src.rgb, vec3(0.299, 0.587, 0.114))
	th := bayer4(gid.x, gid.y)

	bit := 0.0
	if lum < 0.92-(0.08*p) && (1.0-lum) > th*0.98 {
		bit = 1.0
	}
	fg1 := InkColor.rgb
	if UseAccent > 0.5 && lum > 0.25 && lum < 0.65 {
		fg1 = AccentColor.rgb
	}
	col1 := mix(PaperColor.rgb, fg1, bit)
	q := clamp(floor(lum*3.0+th)/3.0, 0.0, 1.0)
	col2 := mix(InkColor.rgb, PaperColor.rgb, q)
	if UseAccent > 0.5 {
		col2 = mix(col2, AccentColor.rgb, clamp(1.0-abs(q-0.5)*2.0, 0.0, 1.0)*0.32)
	}
	col3 := clamp(vec3(floor(src.r*3.0+th)/3.0, floor(src.g*3.0+th)/3.0, floor(src.b*3.0+th)/3.0), vec3(0.0), vec3(1.0))

	sp := clamp((p-0.05)*1.12+(1.0-boxUV.y)*0.16, 0.0, 1.0)
	var out vec3
	if sp < 0.38 {
		out = mix(col1, col2, smoothstep(0.24, 0.38, sp))
	} else if sp < 0.72 {
		out = mix(col2, col3, smoothstep(0.56, 0.72, sp))
	} else {
		out = mix(col3, image0Sample(coverUV(pos, sz, imgSz)*imgSz).rgb, smoothstep(0.76, 0.98, sp))
	}
	return vec4(out, 1.0)
}
`

var (
	stylizeShader = shader.MustCompile(stylizedImageSrc)
	uStCell       = stylizeShader.Uniform("CellSize")
	uStMode       = stylizeShader.Uniform("Mode")
	uStStrength   = stylizeShader.Uniform("Strength")
	uStLevels     = stylizeShader.Uniform("Levels")
	uStSat        = stylizeShader.Uniform("Saturation")
	uStContrast   = stylizeShader.Uniform("Contrast")
	uStThreshold  = stylizeShader.Uniform("Threshold")
	uStAngle      = stylizeShader.Uniform("AngleRad")
	uStStyle      = stylizeShader.Uniform("HalftoneStyle")
	uStJitter     = stylizeShader.Uniform("Jitter")
	uStSeed       = stylizeShader.Uniform("Seed")
	uStPaper      = stylizeShader.Uniform("PaperColor")
	uStInk        = stylizeShader.Uniform("InkColor")

	revealShader = shader.MustCompile(revealSrc)
	uRCell       = revealShader.Uniform("CellSize")
	uRProgress   = revealShader.Uniform("Progress")
	uRPaper      = revealShader.Uniform("PaperColor")
	uRInk        = revealShader.Uniform("InkColor")
	uRAccent     = revealShader.Uniform("AccentColor")
	uRUseAccent  = revealShader.Uniform("UseAccent")
)

// DrawStylizedImage renders img with cover-portrait cropping and real-time print stylization.
func DrawStylizedImage(p *ui.Painter, r ui.Rect, img *ui.Bitmap, opts StylizeOptions) {
	if r.W <= 0 || r.H <= 0 || img == nil {
		return
	}
	cell, levels, contrast, rad := normalizeStylizeParams(opts.CellSize, opts.Levels, opts.Contrast, opts.AngleDeg)
	threshold := opts.Threshold
	if threshold < 0 {
		threshold = 0
	}
	if threshold > 0.92 {
		threshold = 0.92
	}
	v := stylizeShader.NewValues().
		Float(uStCell, cell).
		Float(uStMode, float32(opts.Mode)).
		Float(uStStrength, opts.Strength).
		Float(uStLevels, levels).
		Float(uStSat, opts.Saturation).
		Float(uStContrast, contrast).
		Float(uStThreshold, threshold).
		Float(uStAngle, rad).
		Float(uStStyle, float32(opts.HalftoneStyle)).
		Float(uStJitter, opts.Jitter).
		Float(uStSeed, opts.Seed).
		Color(uStPaper, opts.PaperColor).
		Color(uStInk, opts.InkColor)
	stylizeShader.Draw(p, r, shader.Options{Values: v, Images: [4]*ui.Bitmap{img}})
}

// DrawReveal renders img progressively through 1-bit Bayer -> 4-level grayscale -> color dither -> crisp image.
func DrawReveal(p *ui.Painter, r ui.Rect, img *ui.Bitmap, progress, cellSize float32, paper, ink, accent ui.Color, useAccent bool) {
	if r.W <= 0 || r.H <= 0 || img == nil {
		return
	}
	if cellSize <= 0 {
		cellSize = DefaultCellSize
	}
	accFlag := float32(0)
	if useAccent {
		accFlag = 1
	}
	v := revealShader.NewValues().
		Float(uRCell, cellSize).
		Float(uRProgress, progress).
		Color(uRPaper, paper).
		Color(uRInk, ink).
		Color(uRAccent, accent).
		Float(uRUseAccent, accFlag)
	revealShader.Draw(p, r, shader.Options{Values: v, Images: [4]*ui.Bitmap{img}})
}
