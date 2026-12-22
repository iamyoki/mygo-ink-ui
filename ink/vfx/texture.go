// Package vfx provides stateless, token-agnostic visual signal-processing
// primitives for mygo-ink: paper grain, halftone screens, fused-dot plates,
// shadows, ordered-dither gradients, image stylization, and LayerEffect filters.
//
// All shader coordinates are strictly element-local (p := pos) so textures
// scroll rigidly with their containers inside ui.Scroll.
package vfx

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// DefaultCellSize is the locked global E-Ink pixel grid scale (1.5 DIPs).
const DefaultCellSize float32 = 1.5

const paperTileSize = 256

var (
	paperOnce      sync.Once
	paperLightTile *ui.Bitmap
	paperDarkTile  *ui.Bitmap
)

func ensurePaperTiles() {
	paperOnce.Do(func() {
		paperLightTile = ui.NewBitmap(buildPaperImage(20261221, false))
		paperDarkTile = ui.NewBitmap(buildPaperImage(20261222, true))
	})
}

func buildPaperImage(seed int64, dark bool) *image.NRGBA {
	rng := rand.New(rand.NewSource(seed))
	img := image.NewNRGBA(image.Rect(0, 0, paperTileSize, paperTileSize))
	for y := 0; y < paperTileSize; y++ {
		for x := 0; x < paperTileSize; x++ {
			n := (rng.Float64() + rng.Float64()) * 0.5
			var c color.NRGBA
			if dark {
				if n > 0.56 {
					a := uint8(math.Round((n - 0.56) / 0.44 * 200))
					c = color.NRGBA{R: 232, G: 236, B: 244, A: a}
				} else if n < 0.44 {
					a := uint8(math.Round((0.44 - n) / 0.44 * 175))
					c = color.NRGBA{R: 8, G: 10, B: 16, A: a}
				}
			} else {
				if n > 0.56 {
					a := uint8(math.Round((n - 0.56) / 0.44 * 190))
					c = color.NRGBA{R: 255, G: 255, B: 255, A: a}
				} else if n < 0.44 {
					a := uint8(math.Round((0.44 - n) / 0.44 * 185))
					c = color.NRGBA{R: 26, G: 32, B: 46, A: a}
				}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

// DrawPaperGrain tiles the seamless matte paper texture over r at opacity (typically 0.04..0.07).
func DrawPaperGrain(p *ui.Painter, r ui.Rect, dark bool, opacity float32) {
	if r.W <= 0 || r.H <= 0 || opacity <= 0.001 {
		return
	}
	ensurePaperTiles()
	tile := paperLightTile
	if dark {
		tile = paperDarkTile
	}
	if opacity > 0.14 {
		opacity = 0.14
	}
	opts := ui.ImageOptions{
		Tint: ui.RGBA(255, 255, 255, opacity), // guardrail:allow-color — white alpha-multiply tint for paper grain tile
	}
	tileSize := float32(paperTileSize)
	p.Clip(r, 0, func() {
		for y := r.Y; y < r.Y+r.H; y += tileSize {
			h := tileSize
			if y+h > r.Y+r.H {
				h = r.Y + r.H - y
			}
			for x := r.X; x < r.X+r.W; x += tileSize {
				w := tileSize
				if x+w > r.X+r.W {
					w = r.X + r.W - x
				}
				p.ImageRegion(tile, ui.Rect{W: w, H: h}, ui.Rect{X: x, Y: y, W: w, H: h}, opts)
			}
		}
	})
}

const risographSrc = `package main

var Ink vec4
var GrainAmount float
var FadeMode float
` + inkScreenPreamble + `
func Fragment(dst vec4, pos vec2) vec4 {
	sc := max(pixelScale(), 1.0)
	gp := floor(pos * sc * 0.9)
	n1 := hash12(gp)
	n2 := hash12(gp + vec2(47.3, 19.7))
	grain := (n1*0.65 + n2*0.35 - 0.5) * 2.0
	sz := rectSize()
	wash := 0.0
	if FadeMode == 1.0 && sz.y > 0.0 {
		t := clamp(pos.y/sz.y, 0.0, 1.0)
		wash = (0.5 - t) * 0.04
	}
	col := clamp(Ink.rgb+vec3(grain*GrainAmount+wash), vec3(0.0), vec3(1.0))
	a := Ink.a
	return vec4(col*a, a)
}
`

// textureSrc is the single procedural ink-screen shader backing Texture,
// DrawHalftone, DrawFusedHalftone, DrawDotField and DrawRadialGlowAt.
const textureSrc = `package main

var Shape float
var Spacing float
var AngleRad float
var Density float
var Ink vec4
var Mode float
var EdgeWidth float
var CellSize float
var Seed float
var Jitter float
var TrackInk vec4
var Center vec2
var Radius float
var Strength float
var Hotspot float
` + inkScreenPreamble + `
func Fragment(dst vec4, pos vec2) vec4 {
	sz := max(rectSize(), vec2(1.0))
	aa := 0.55 / max(pixelScale(), 1.0)

	if Shape < 0.5 {
		sp := max(Spacing, 1.8)
		d := Density
		if Mode == 1.0 && sz.y > 0.0 {
			d = Density * (1.0 - clamp(pos.y/sz.y, 0.0, 1.0))
		} else if Mode == 2.0 && sz.y > 0.0 {
			d = Density * clamp(pos.y/sz.y, 0.0, 1.0)
		} else if Mode == 3.0 && sz.x > 0.0 {
			d = Density * (1.0 - clamp(pos.x/sz.x, 0.0, 1.0))
		}
		if d <= 0.006 {
			return vec4(0.0)
		}
		lat := halftoneLattice(pos, sp, AngleRad, Jitter, Seed)
		mask := screenDotMask(lat, pos, sp, d, 0.0, Seed, aa)
		a := Ink.a * mask
		return vec4(Ink.rgb*a, a)
	}

	if Shape < 1.5 {
		pitch := max(Spacing, 1.8)
		cov := 0.0
		if Mode == 0.0 {
			t := clamp(pos.x/sz.x, 0.0, 1.0)
			cov = Density * pow(1.0-t, 1.35)
		} else if Mode == 1.0 {
			t := clamp(pos.y/sz.y, 0.0, 1.0)
			cov = Density * pow(1.0-t, 1.35)
		} else if Mode == 2.0 {
			t := clamp(pos.y/sz.y, 0.0, 1.0)
			cov = Density * pow(t, 1.35)
		} else {
			w := max(EdgeWidth, 6.0)
			dx := min(pos.x, sz.x-pos.x)
			dy := min(pos.y, sz.y-pos.y)
			dEdge := min(dx, dy)
			if dEdge >= w*0.72 {
				a := Ink.a
				return vec4(Ink.rgb*a, a)
			}
			t := clamp(dEdge/(w*0.72), 0.0, 1.0)
			cov = Density * smoothstep(0.0, 1.0, t)
		}
		if cov <= 0.012 {
			return vec4(0.0)
		}
		lat := halftoneLattice(pos, pitch, AngleRad, Jitter*0.62, Seed)
		mask := screenDotMask(lat, pos, pitch, cov, 1.0, Seed, aa)
		a := Ink.a * mask
		return vec4(Ink.rgb*a, a)
	}

	if Shape < 2.5 {
		cell := max(CellSize, 1.0)
		gid := floor(pos / cell)
		local := fract(pos / cell)
		uv := clamp((gid*cell + vec2(cell*0.5))/sz, vec2(0.0), vec2(1.0))
		th := bayer4(gid.x, gid.y)
		scale := 1.0 / max(cell*28.0, 44.0)
		n := fbm((gid*cell)*scale + vec2(Seed, Seed*0.55))
		bandFade := smoothstep(0.46, 0.98, uv.y)
		sideFade := 1.0 - smoothstep(0.32, 0.50, abs(uv.x-0.5))*0.35
		cov := clamp((n*bandFade*sideFade-0.28)*1.05, 0.0, 0.56)
		if cov <= 0.025 {
			return vec4(0.0)
		}
		if cov < th*0.95 {
			if cov > 0.06 && abs(local.x-0.5) < 0.13 && abs(local.y-0.5) < 0.13 {
				a := Ink.a * 0.30
				return vec4(Ink.rgb*a, a)
			}
			return vec4(0.0)
		}
		half := mix(0.16, 0.30, clamp(cov*1.4, 0.0, 1.0))
		if abs(local.x-0.5) <= half && abs(local.y-0.5) <= half {
			a := Ink.a * mix(0.28, 0.62, cov*1.4)
			return vec4(Ink.rgb*a, a)
		}
		return vec4(0.0)
	}

	cell := max(CellSize, 1.0)
	gid := floor(pos / cell)
	local := fract(pos / cell)
	uv := clamp((gid*cell + vec2(cell*0.5))/sz, vec2(0.0), vec2(1.0))
	th := bayer4(gid.x, gid.y)
	str := Strength
	if str <= 0.0 {
		return vec4(0.0)
	}
	rad := Radius
	if rad <= 0.0 {
		rad = 0.54
	}
	c := uv - Center
	c.x = c.x * (sz.x / max(sz.y, 1.0))
	dist := length(c)
	dens := 1.0 - smoothstep(rad*0.04, rad, dist)
	dens = dens * dens * str
	if dens <= 0.015 {
		return vec4(0.0)
	}
	core := 0.0
	if Hotspot > 0.5 {
		hc := 1.0 - clamp(dist/(rad*0.30), 0.0, 1.0)
		core = hc * hc * 0.65 * str
	}
	total := clamp(dens+core, 0.0, 1.35)
	if total > 0.92 && Hotspot > 0.5 {
		if abs(local.x-0.5) <= 0.46 && abs(local.y-0.5) <= 0.46 {
			a := clamp(Ink.a*1.15, 0.0, 1.0)
			return vec4(Ink.rgb*a, a)
		}
	}
	if dens < th*0.88 {
		if dens > 0.04 && TrackInk.a > 0.001 && abs(local.x-0.5) < 0.14 && abs(local.y-0.5) < 0.14 {
			a := TrackInk.a
			return vec4(TrackInk.rgb*a, a)
		}
		return vec4(0.0)
	}
	half := mix(0.16, 0.44, clamp(total*1.05, 0.0, 1.0))
	if abs(local.x-0.5) <= half && abs(local.y-0.5) <= half {
		a := Ink.a * mix(0.55, 1.0, clamp(total, 0.0, 1.0))
		return vec4(Ink.rgb*a, a)
	}
	return vec4(0.0)
}
`

var (
	risoShader    = shader.MustCompile(risographSrc)
	uRisoInk      = risoShader.Uniform("Ink")
	uRisoGrainAmt = risoShader.Uniform("GrainAmount")
	uRisoFadeMode = risoShader.Uniform("FadeMode")

	screenShader = shader.MustCompile(textureSrc)
	uScShape     = screenShader.Uniform("Shape")
	uScSpacing   = screenShader.Uniform("Spacing")
	uScAngle     = screenShader.Uniform("AngleRad")
	uScDensity   = screenShader.Uniform("Density")
	uScInk       = screenShader.Uniform("Ink")
	uScMode      = screenShader.Uniform("Mode")
	uScEdgeWidth = screenShader.Uniform("EdgeWidth")
	uScCell      = screenShader.Uniform("CellSize")
	uScSeed      = screenShader.Uniform("Seed")
	uScJitter    = screenShader.Uniform("Jitter")
	uScTrack     = screenShader.Uniform("TrackInk")
	uScCenter    = screenShader.Uniform("Center")
	uScRadius    = screenShader.Uniform("Radius")
	uScStrength  = screenShader.Uniform("Strength")
	uScHotspot   = screenShader.Uniform("Hotspot")
)

// HalftoneMode selects the dot pattern behavior for DrawHalftone.
type HalftoneMode float32

const (
	HalftoneUniform   HalftoneMode = 0
	HalftoneFadeDown  HalftoneMode = 1
	HalftoneFadeUp    HalftoneMode = 2
	HalftoneFadeRight HalftoneMode = 3
)

// HalftoneOptions controls dot pitch, coverage, tint, angle, jitter, and rounding.
type HalftoneOptions struct {
	Spacing  float32
	Density  float32
	Color    ui.Color
	Radius   float32
	Mode     HalftoneMode
	AngleDeg float32 // Defaults to 45 degrees
	Jitter   float32 // 0..0.85 organic offset
	Seed     float32
}

func drawScreen(p *ui.Painter, r ui.Rect, shape float32, opts shader.Options, bind func(v *shader.Values)) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	v := screenShader.NewValues().Float(uScShape, shape)
	bind(v)
	opts.Values = v
	screenShader.Draw(p, r, opts)
}

// DrawHalftone renders an element-local rotated halftone dot screen inside r.
func DrawHalftone(p *ui.Painter, r ui.Rect, opts HalftoneOptions) {
	if r.W <= 0 || r.H <= 0 || opts.Density <= 0 || opts.Color.A == 0 {
		return
	}
	spacing := opts.Spacing
	if spacing <= 0 {
		spacing = 2.8
	}
	deg := opts.AngleDeg
	if deg == 0 {
		deg = 45
	}
	rad := float32(float64(deg) * math.Pi / 180.0)
	drawScreen(p, r, 0, shader.Options{Radius: opts.Radius}, func(v *shader.Values) {
		v.Float(uScSpacing, spacing).
			Float(uScAngle, rad).
			Float(uScDensity, opts.Density).
			Color(uScInk, opts.Color).
			Float(uScMode, float32(opts.Mode)).
			Float(uScJitter, opts.Jitter).
			Float(uScSeed, opts.Seed)
	})
}

// DrawRisographWash fills r with saturated ink layered with velvety matte grain.
func DrawRisographWash(p *ui.Painter, r ui.Rect, radius float32, ink ui.Color, grainAmount float32, subtleGradient bool) {
	if r.W <= 0 || r.H <= 0 || ink.A == 0 {
		return
	}
	if grainAmount <= 0 {
		grainAmount = 0.036
	}
	fade := float32(0)
	if subtleGradient {
		fade = 1
	}
	v := risoShader.NewValues().
		Color(uRisoInk, ink).
		Float(uRisoGrainAmt, grainAmount).
		Float(uRisoFadeMode, fade)
	risoShader.Draw(p, r, shader.Options{Values: v, Radius: radius})
}

// FusedMode selects the coverage field shape for DrawFusedHalftone.
type FusedMode float32

const (
	FusedLinearRight FusedMode = 0
	FusedLinearDown  FusedMode = 1
	FusedLinearUp    FusedMode = 2
	FusedInnerEdge   FusedMode = 3
)

// FusedOptions configures the rotated fused-dot halftone primitive.
type FusedOptions struct {
	Pitch     float32
	AngleDeg  float32 // Default 10 degrees
	Density   float32 // >0.65 causes adjacent dots to fuse into solid ink
	Color     ui.Color
	Mode      FusedMode
	EdgeWidth float32 // Transition band width for FusedInnerEdge
	Jitter    float32
	Seed      float32
}

// DrawFusedHalftone renders a rotated fused-dot screen with a rock-solid core in FusedInnerEdge mode.
func DrawFusedHalftone(p *ui.Painter, r ui.Rect, opts FusedOptions) {
	if r.W <= 0 || r.H <= 0 || opts.Density <= 0 || opts.Color.A == 0 {
		return
	}
	pitch := opts.Pitch
	if pitch <= 0 {
		pitch = 2.6
	}
	deg := opts.AngleDeg
	if deg == 0 {
		deg = 10
	}
	rad := float32(float64(deg) * math.Pi / 180.0)
	drawScreen(p, r, 1, shader.Options{}, func(v *shader.Values) {
		v.Float(uScSpacing, pitch).
			Float(uScAngle, rad).
			Float(uScDensity, opts.Density).
			Color(uScInk, opts.Color).
			Float(uScMode, float32(opts.Mode)).
			Float(uScEdgeWidth, opts.EdgeWidth).
			Float(uScJitter, opts.Jitter).
			Float(uScSeed, opts.Seed)
	})
}

// DrawDotField paints an optional, airy noise-modulated square-pixel backdrop inside r.
func DrawDotField(p *ui.Painter, r ui.Rect, cellSize, seed float32, ink ui.Color) {
	if r.W <= 0 || r.H <= 0 || ink.A == 0 {
		return
	}
	if cellSize <= 0 {
		cellSize = DefaultCellSize
	}
	drawScreen(p, r, 2, shader.Options{}, func(v *shader.Values) {
		v.Float(uScCell, cellSize).
			Float(uScMode, 0).
			Color(uScInk, ink).
			Float(uScSeed, seed)
	})
}

// DrawRadialGlowAt paints a discrete Bayer radial bloom centered at element-local (cx, cy).
func DrawRadialGlowAt(p *ui.Painter, r ui.Rect, cellSize, cx, cy, radiusNorm, strength float32, hotspot bool, ink, microInk ui.Color) {
	if r.W <= 0 || r.H <= 0 || strength <= 0 || ink.A == 0 {
		return
	}
	if cellSize <= 0 {
		cellSize = DefaultCellSize
	}
	if radiusNorm <= 0 {
		radiusNorm = 0.54
	}
	hs := float32(0)
	if hotspot {
		hs = 1
	}
	drawScreen(p, r, 3, shader.Options{}, func(v *shader.Values) {
		v.Float(uScCell, cellSize).
			Float(uScMode, 1).
			Color(uScInk, ink).
			Color(uScTrack, microInk).
			Vec2(uScCenter, cx/r.W, cy/r.H).
			Float(uScRadius, radiusNorm).
			Float(uScStrength, strength).
			Float(uScHotspot, hs)
	})
}
