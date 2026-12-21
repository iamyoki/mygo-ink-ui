package vfx

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// StylizeMode picks the screen technique used by DrawStylizedImage and NewFilterEffect.
type StylizeMode float32

const (
	StylizeOriginal  StylizeMode = 0
	StylizeBayer     StylizeMode = 1
	StylizeHalftone  StylizeMode = 2
	StylizeDotMatrix StylizeMode = 3 // High-contrast circular dots on matte dark ground
)

// StylizeOptions controls real-time image posterization & screen stylization.
type StylizeOptions struct {
	Mode       StylizeMode
	CellSize   float32 // Default 1.5
	Strength   float32 // 0..1 blend over adjusted base photo
	Levels     float32 // 2..16 color levels
	Saturation float32 // 0..1.6 (0 = monochrome B&W)
	Contrast   float32 // 0.6..1.8
	AngleDeg   float32 // Screen angle for StylizeHalftone (default 10°)
	PaperColor ui.Color
	InkColor   ui.Color
}

const stylizedImageSrc = `package main

var CellSize float
var Mode float
var Strength float
var Levels float
var Saturation float
var Contrast float
var AngleRad float
var PaperColor vec4
var InkColor vec4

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

func adjustColor(c vec3) vec3 {
	cc := clamp((c-vec3(0.5))*Contrast+vec3(0.5), vec3(0.0), vec3(1.0))
	lum := dot(cc, vec3(0.299, 0.587, 0.114))
	return clamp(mix(vec3(lum), cc, Saturation), vec3(0.0), vec3(1.0))
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := max(rectSize(), vec2(1.0))
	imgSz := image0Size()
	if imgSz.x < 1.0 || imgSz.y < 1.0 {
		return PaperColor
	}
	raw := image0Sample(coverPortraitUV(pos, sz, imgSz) * imgSz).rgb
	base := adjustColor(raw)
	if Mode < 0.5 || Strength <= 0.005 {
		return vec4(base, 1.0)
	}
	cell := max(CellSize, 1.0)
	steps := max(Levels-1.0, 1.0)
	if Mode < 1.5 {
		gid := floor(pos / cell)
		samplePos := (gid + vec2(0.5)) * cell
		src := adjustColor(image0Sample(coverPortraitUV(samplePos, sz, imgSz) * imgSz).rgb)
		th := bayer4(gid.x, gid.y)
		bias := (th - 0.5) * 0.94
		qr := clamp(floor(src.r*steps+0.5+bias)/steps, 0.0, 1.0)
		qg := clamp(floor(src.g*steps+0.5+bias)/steps, 0.0, 1.0)
		qb := clamp(floor(src.b*steps+0.5+bias)/steps, 0.0, 1.0)
		return vec4(mix(base, vec3(qr, qg, qb), clamp(Strength, 0.0, 1.0)), 1.0)
	}
	if Mode < 2.5 {
		pitch := max(cell*2.1, 2.2)
		ca := cos(AngleRad)
		sa := sin(AngleRad)
		rx := pos.x*ca - pos.y*sa
		ry := pos.x*sa + pos.y*ca
		cx := rx - pitch*floor(rx/pitch) - pitch*0.5
		cy := ry - pitch*floor(ry/pitch) - pitch*0.5
		cellX := (rx - cx)*ca + (ry - cy)*sa
		cellY := -(rx - cx)*sa + (ry - cy)*ca
		src := adjustColor(image0Sample(coverPortraitUV(vec2(cellX, cellY), sz, imgSz) * imgSz).rgb)
		lum := dot(src, vec3(0.299, 0.587, 0.114))
		cov := clamp(1.0-lum, 0.0, 1.0)
		r := (pitch * 0.68) * sqrt(cov)
		aa := 0.55 / max(pixelScale(), 1.0)
		mask := 1.0 - smoothstep(r-aa, r+aa, sqrt(cx*cx+cy*cy))
		tint := clamp(floor(src*steps+0.5)/steps, vec3(0.0), vec3(1.0))
		dotInk := mix(InkColor.rgb, tint, 0.62)
		halftone := mix(PaperColor.rgb, dotInk, mask)
		return vec4(mix(base, halftone, clamp(Strength, 0.0, 1.0)), 1.0)
	}
	pitch := max(cell*2.4, 3.0)
	gid := floor(pos / pitch)
	center := (gid + vec2(0.5)) * pitch
	src := adjustColor(image0Sample(coverPortraitUV(center, sz, imgSz) * imgSz).rgb)
	lum := dot(src, vec3(0.299, 0.587, 0.114))
	lScaled := clamp((lum-0.14)/0.78, 0.0, 1.0)
	r := (pitch * 0.45) * sqrt(lScaled)
	aa := 0.55 / max(pixelScale(), 1.0)
	mask := 0.0
	if lScaled > 0.03 {
		mask = 1.0 - smoothstep(r-aa, r+aa, length(pos-center))
	}
	dotCol := mix(PaperColor.rgb, src, clamp(Saturation*0.35, 0.0, 0.45))
	out := mix(InkColor.rgb, dotCol, mask)
	return vec4(mix(base, out, clamp(Strength, 0.0, 1.0)), 1.0)
}
`

const revealSrc = `package main

var CellSize float
var Progress float
var PaperColor vec4
var InkColor vec4
var AccentColor vec4
var UseAccent float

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
	uStAngle      = stylizeShader.Uniform("AngleRad")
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
	v := stylizeShader.NewValues().
		Float(uStCell, cell).
		Float(uStMode, float32(opts.Mode)).
		Float(uStStrength, opts.Strength).
		Float(uStLevels, levels).
		Float(uStSat, opts.Saturation).
		Float(uStContrast, contrast).
		Float(uStAngle, rad).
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
