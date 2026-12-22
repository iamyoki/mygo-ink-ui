package vfx

import "github.com/egoist/mygo/ui"

// TextureVariant selects the procedural texture drawn by Texture.
type TextureVariant uint8

const (
	TextureHalftone TextureVariant = iota
	TextureFused
	TextureRisograph
	TextureDotField
	TextureSurface
)

// TextureProps configures the composable Texture component.
type TextureProps struct {
	Variant      TextureVariant
	Color        ui.Color
	Spacing      float32 // Halftone / Fused pitch
	CellSize     float32 // DotField grid cell size (default 1.5)
	Density      float32 // 0..1 screen density (default 0.24)
	AngleDeg     float32 // Screen angle (Halftone defaults 45, Fused defaults 10)
	Jitter       float32 // Organic lattice offset (0..0.85)
	HalftoneMode HalftoneMode
	FusedMode    FusedMode
	EdgeWidth    float32
	GrainAmount  float32 // Risograph / PaperGrain opacity
	Seed         float32 // DotField / halftone seed
	Dark         bool    // PaperGrain polarity
	Background   ui.Color
}

// Texture renders a procedural ink/screen texture behind optional child content.
func Texture(c *ui.Context, fn func(), props ...TextureProps) ui.Element {
	var p TextureProps
	if len(props) > 0 {
		p = props[0]
	}
	if p.Density <= 0 {
		p.Density = 0.24
	}
	if p.CellSize <= 0 {
		p.CellSize = DefaultCellSize
	}
	if p.Spacing <= 0 {
		p.Spacing = 3.0
	}
	el := ui.Box(c)
	if p.Background.A > 0 {
		el.Background(p.Background)
	}
	el.Draw(func(painter *ui.Painter, r ui.Rect) {
		switch p.Variant {
		case TextureHalftone:
			DrawHalftone(painter, r, HalftoneOptions{
				Spacing:  p.Spacing,
				Density:  p.Density,
				Color:    p.Color,
				Mode:     p.HalftoneMode,
				AngleDeg: p.AngleDeg,
				Jitter:   p.Jitter,
				Seed:     p.Seed,
			})
		case TextureFused:
			DrawFusedHalftone(painter, r, FusedOptions{
				Pitch:     p.Spacing,
				AngleDeg:  p.AngleDeg,
				Density:   p.Density,
				Color:     p.Color,
				Mode:      p.FusedMode,
				EdgeWidth: p.EdgeWidth,
				Jitter:    p.Jitter,
				Seed:      p.Seed,
			})
		case TextureRisograph:
			DrawRisographWash(painter, r, 0, p.Color, p.GrainAmount, false)
		case TextureDotField:
			DrawDotField(painter, r, p.CellSize, p.Density, p.Seed, p.Color)
		case TextureSurface:
			op := p.GrainAmount
			if op <= 0 {
				op = 0.06
			}
			DrawPaperGrain(painter, r, p.Dark, op)
		}
	})
	if fn != nil {
		el.Children(fn)
	}
	return el
}

// ShadowProps configures the composable Shadow wrapper component.
// Shadow draws Shadow -> Fill -> Border in a single pass so shadow dots never bleed onto the fill.
type ShadowProps struct {
	Variant     ShadowVariant
	OffsetY     float32
	Spread      float32 // Expands the cast silhouette outward on every side
	Blur        float32 // Soft falloff width (default 12)
	CellSize    float32
	Density     float32
	Color       ui.Color
	MicroColor  ui.Color
	Opacity     float32 // 0..1 override for Color / MicroColor alpha (default 1)
	Fill        ui.Color
	BorderColor ui.Color
	BorderWidth float32
}

// Shadow wraps child content with a vertical cast shadow (ShadowHalftone / ShadowBayer).
func Shadow(c *ui.Context, fn func(), props ...ShadowProps) ui.Element {
	var p ShadowProps
	if len(props) > 0 {
		p = props[0]
	}
	if p.Blur <= 0 {
		p.Blur = 12
	}
	if p.Density <= 0 {
		p.Density = 0.85
	}
	el := ui.Column(c).Draw(func(painter *ui.Painter, r ui.Rect) {
		DrawShadow(painter, r, ShadowOptions{
			Variant:    p.Variant,
			OffsetY:    p.OffsetY,
			Spread:     p.Spread,
			Blur:       p.Blur,
			CellSize:   p.CellSize,
			Density:    p.Density,
			Color:      p.Color,
			MicroColor: p.MicroColor,
			Opacity:    p.Opacity,
		})
		if p.Fill.A > 0 {
			painter.Fill(r, p.Fill, 0)
		}
		if p.BorderWidth > 0 && p.BorderColor.A > 0 {
			painter.Stroke(r, p.BorderColor, 0, p.BorderWidth)
		}
	})
	if fn != nil {
		el.Children(fn)
	}
	return el
}

// GradientProps configures the composable Gradient component.
// Effect defaults to Bayer; StylizeHalftone switches to variable-size halftone dots.
type GradientProps struct {
	Mode          GradientMode
	Effect        StylizeMode // StylizeBayer (default/zero) or StylizeHalftone
	ColorA        ui.Color
	ColorB        ui.Color
	CellSize      float32 // Default 1.5
	Levels        float32 // Default 6
	RadiusNorm    float32 // Radial mode radius (default 0.72)
	HalftoneStyle HalftoneStyle
	AngleDeg      float32 // Screen angle (0 = orthogonal grid)
	Jitter        float32
	Seed          float32
}

// Gradient paints an element-local Bayer ordered-dither gradient behind optional child content.
func Gradient(c *ui.Context, fn func(), props ...GradientProps) ui.Element {
	var p GradientProps
	if len(props) > 0 {
		p = props[0]
	}
	el := ui.Box(c).Draw(func(painter *ui.Painter, r ui.Rect) {
		drawGradient(painter, r, p, r.W*0.5, r.H*0.5)
	})
	if fn != nil {
		el.Children(fn)
	}
	return el
}

// ImageProps configures the composable stylized / progressive-reveal Image component.
type ImageProps struct {
	Mode           StylizeMode
	CellSize       float32 // Default 1.5
	Strength       float32 // 0..1 (default 1.0)
	Levels         float32 // 2..16 (default 4)
	Saturation     float32 // 0..1.6
	Contrast       float32 // 0.6..1.8 (default 1.0)
	Threshold      float32 // 0..0.9 coverage cutoff; suppresses low-tone background noise
	AngleDeg       float32 // Screen angle for StylizeHalftone
	HalftoneStyle  HalftoneStyle
	Jitter         float32 // Halftone lattice randomness (0..0.85)
	Seed           float32 // Deterministic seed for halftone jitter / stipple
	PaperColor     ui.Color
	InkColor       ui.Color
	UseReveal      bool
	RevealProgress float32 // 0..1 when UseReveal is true
	AccentColor    ui.Color
	UseAccent      bool
}

// Image renders a bitmap through real-time print stylization or Bayer progressive reveal.
func Image(c *ui.Context, img *ui.Bitmap, props ...ImageProps) ui.Element {
	var p ImageProps
	if len(props) > 0 {
		p = props[0]
	}
	if p.CellSize <= 0 {
		p.CellSize = DefaultCellSize
	}
	if p.Levels < 2 {
		p.Levels = 4
	}
	if p.Contrast <= 0 {
		p.Contrast = 1.0
	}
	strength := p.Strength
	if strength <= 0 {
		strength = 1.0
	}
	return ui.Box(c).Draw(func(painter *ui.Painter, r ui.Rect) {
		if p.UseReveal {
			DrawReveal(painter, r, img, p.RevealProgress, p.CellSize, p.PaperColor, p.InkColor, p.AccentColor, p.UseAccent)
			return
		}
		DrawStylizedImage(painter, r, img, StylizeOptions{
			Mode:          p.Mode,
			CellSize:      p.CellSize,
			Strength:      strength,
			Levels:        p.Levels,
			Saturation:    p.Saturation,
			Contrast:      p.Contrast,
			Threshold:     p.Threshold,
			AngleDeg:      p.AngleDeg,
			HalftoneStyle: p.HalftoneStyle,
			Jitter:        p.Jitter,
			Seed:          p.Seed,
			PaperColor:    p.PaperColor,
			InkColor:      p.InkColor,
		})
	})
}

// FilterProps configures the composable LayerEffect post-processing Filter container.
type FilterProps = FilterOptions

// Filter post-processes an entire UI subtree via MyGo's native shader.LayerEffect.
func Filter(c *ui.Context, fn func(), props ...FilterProps) ui.Element {
	var p FilterProps
	if len(props) > 0 {
		p = props[0]
	}
	el := ui.Column(c)
	needsStylize := p.Mode != StylizeOriginal && p.Strength > 0
	needsSat := p.Desaturate || (p.Saturation > 0 && p.Saturation != 1)
	needsContrast := p.Contrast > 0 && p.Contrast != 1
	if needsStylize || needsSat || needsContrast {
		el.Effect(NewFilterEffect(p))
	}
	if fn != nil {
		el.Children(fn)
	}
	return el
}
