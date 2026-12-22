package vfx

import "github.com/egoist/mygo/ui"

// TextureVariant selects the procedural texture drawn by Texture.
type TextureVariant uint8

const (
	TextureHalftone TextureVariant = iota
	TextureFused
	TextureRisograph
	TextureDotField
	TexturePaperGrain
)

// TextureProps configures the composable Texture component.
type TextureProps struct {
	Variant      TextureVariant
	Color        ui.Color
	Spacing      float32 // Halftone / Fused pitch
	CellSize     float32 // DotField cell size (default 1.5)
	Density      float32 // 0..1 screen density (default 0.24)
	AngleDeg     float32 // Screen angle for TextureFused (default 10)
	HalftoneMode HalftoneMode
	FusedMode    FusedMode
	EdgeWidth    float32
	GrainAmount  float32 // Risograph / PaperGrain opacity
	Seed         float32 // DotField seed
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
				Spacing: p.Spacing,
				Density: p.Density,
				Color:   p.Color,
				Mode:    p.HalftoneMode,
			})
		case TextureFused:
			DrawFusedHalftone(painter, r, FusedOptions{
				Pitch:     p.Spacing,
				AngleDeg:  p.AngleDeg,
				Density:   p.Density,
				Color:     p.Color,
				Mode:      p.FusedMode,
				EdgeWidth: p.EdgeWidth,
			})
		case TextureRisograph:
			DrawRisographWash(painter, r, 0, p.Color, p.GrainAmount, false)
		case TextureDotField:
			DrawDotField(painter, r, p.CellSize, p.Seed, p.Color)
		case TexturePaperGrain:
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
	OffsetX     float32
	OffsetY     float32
	Spread      float32
	CellSize    float32
	Density     float32
	Color       ui.Color
	MicroColor  ui.Color
	Fill        ui.Color
	BorderColor ui.Color
	BorderWidth float32
}

// Shadow wraps child content with a cast shadow (ShadowBloom / ShadowCrispBayer / ShadowSolid).
func Shadow(c *ui.Context, fn func(), props ...ShadowProps) ui.Element {
	var p ShadowProps
	if len(props) > 0 {
		p = props[0]
	}
	if p.Spread <= 0 {
		p.Spread = 12
	}
	if p.Density <= 0 {
		p.Density = 0.85
	}
	el := ui.Column(c).Draw(func(painter *ui.Painter, r ui.Rect) {
		DrawShadow(painter, r, ShadowOptions{
			Variant:    p.Variant,
			OffsetX:    p.OffsetX,
			OffsetY:    p.OffsetY,
			Spread:     p.Spread,
			CellSize:   p.CellSize,
			Density:    p.Density,
			Color:      p.Color,
			MicroColor: p.MicroColor,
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

// GradientProps configures the composable Bayer 4x4 ordered-dither Gradient component.
type GradientProps struct {
	Mode       GradientMode
	ColorA     ui.Color
	ColorB     ui.Color
	CellSize   float32 // Default 1.5
	Levels     float32 // Default 6
	RadiusNorm float32 // Radial mode radius (default 0.72)
}

// Gradient paints an element-local Bayer ordered-dither gradient behind optional child content.
func Gradient(c *ui.Context, fn func(), props ...GradientProps) ui.Element {
	var p GradientProps
	if len(props) > 0 {
		p = props[0]
	}
	if p.CellSize <= 0 {
		p.CellSize = DefaultCellSize
	}
	if p.Levels < 2 {
		p.Levels = 6
	}
	if p.RadiusNorm <= 0 {
		p.RadiusNorm = 0.72
	}
	el := ui.Box(c).Draw(func(painter *ui.Painter, r ui.Rect) {
		DrawGradientAt(painter, r, p.Mode, p.ColorA, p.ColorB, r.W*0.5, r.H*0.5, p.RadiusNorm, p.CellSize, p.Levels)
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
	AngleDeg       float32 // Screen angle for StylizeHalftone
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
			Mode:       p.Mode,
			CellSize:   p.CellSize,
			Strength:   strength,
			Levels:     p.Levels,
			Saturation: p.Saturation,
			Contrast:   p.Contrast,
			AngleDeg:   p.AngleDeg,
			PaperColor: p.PaperColor,
			InkColor:   p.InkColor,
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
