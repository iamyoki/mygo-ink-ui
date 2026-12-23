package main

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

func stylizeModeName(m vfx.StylizeMode) string {
	switch m {
	case vfx.StylizeHalftone:
		return "vfx.StylizeHalftone"
	case vfx.StylizeBayer:
		return "vfx.StylizeBayer"
	default:
		return "vfx.StylizeOriginal"
	}
}

func halftoneStyleName(s vfx.HalftoneStyle) string {
	switch s {
	case vfx.HalftoneFused:
		return "vfx.HalftoneFused"
	case vfx.HalftoneStipple:
		return "vfx.HalftoneStipple"
	default:
		return "vfx.HalftoneLattice"
	}
}

func gradientModeName(m vfx.GradientMode) string {
	switch m {
	case vfx.GradientLinearDown:
		return "vfx.GradientLinearDown"
	case vfx.GradientLinearDiagonal:
		return "vfx.GradientLinearDiagonal"
	case vfx.GradientRadial:
		return "vfx.GradientRadial"
	default:
		return "vfx.GradientLinearRight"
	}
}

func shadowVariantName(v vfx.ShadowVariant) string {
	if v == vfx.ShadowBayer {
		return "vfx.ShadowBayer"
	}
	return "vfx.ShadowHalftone"
}

func textureVariantName(v vfx.TextureVariant) string {
	switch v {
	case vfx.TextureFused:
		return "vfx.TextureFused"
	case vfx.TextureRisograph:
		return "vfx.TextureRisograph"
	case vfx.TextureDotField:
		return "vfx.TextureDotField"
	case vfx.TextureSurface:
		return "vfx.TextureSurface"
	default:
		return "vfx.TextureHalftone"
	}
}

func textureVariantLabel(v vfx.TextureVariant) string {
	switch v {
	case vfx.TextureFused:
		return "Fused"
	case vfx.TextureRisograph:
		return "Risograph"
	case vfx.TextureDotField:
		return "DotField"
	case vfx.TextureSurface:
		return "Surface"
	default:
		return "Halftone"
	}
}

func halftoneModeName(m vfx.HalftoneMode) string {
	switch m {
	case vfx.HalftoneFadeDown:
		return "vfx.HalftoneFadeDown"
	case vfx.HalftoneFadeUp:
		return "vfx.HalftoneFadeUp"
	case vfx.HalftoneFadeRight:
		return "vfx.HalftoneFadeRight"
	default:
		return "vfx.HalftoneUniform"
	}
}

func halftoneModeLabel(c *ui.Context, m vfx.HalftoneMode) string {
	switch m {
	case vfx.HalftoneFadeDown:
		return tr(c, "Fade Down", "向下渐隐")
	case vfx.HalftoneFadeUp:
		return tr(c, "Fade Up", "向上渐隐")
	case vfx.HalftoneFadeRight:
		return tr(c, "Fade Right", "向右渐隐")
	default:
		return tr(c, "Uniform", "均匀")
	}
}

func fusedModeName(m vfx.FusedMode) string {
	switch m {
	case vfx.FusedLinearDown:
		return "vfx.FusedLinearDown"
	case vfx.FusedLinearUp:
		return "vfx.FusedLinearUp"
	case vfx.FusedInnerEdge:
		return "vfx.FusedInnerEdge"
	default:
		return "vfx.FusedLinearRight"
	}
}

func fusedModeLabel(c *ui.Context, m vfx.FusedMode) string {
	switch m {
	case vfx.FusedLinearDown:
		return tr(c, "Down", "向下")
	case vfx.FusedLinearUp:
		return tr(c, "Up", "向上")
	case vfx.FusedInnerEdge:
		return tr(c, "Inner Edge", "内边缘")
	default:
		return tr(c, "Right", "向右")
	}
}

func stylizeModeLabel(c *ui.Context, m vfx.StylizeMode) string {
	switch m {
	case vfx.StylizeHalftone:
		return tr(c, "Halftone", "半调")
	case vfx.StylizeBayer:
		return "Bayer"
	default:
		return tr(c, "Original", "原图")
	}
}

func halftoneStyleLabel(c *ui.Context, s vfx.HalftoneStyle) string {
	switch s {
	case vfx.HalftoneFused:
		return tr(c, "Fused", "融合")
	case vfx.HalftoneStipple:
		return tr(c, "Stipple", "星点")
	default:
		return tr(c, "Lattice", "网点")
	}
}

func vfxPaletteColor(name string, pal theme.Palette) (ui.Color, string) {
	switch name {
	case "Accent":
		return pal.Accent, "pal.Accent"
	case "Success":
		return pal.Success, "pal.Success"
	case "Warning":
		return pal.Warning, "pal.Warning"
	case "Danger":
		return pal.Danger, "pal.Danger"
	default:
		return pal.Text, "pal.Text"
	}
}

func isDefaultCell(v float32) bool { return v == 0 || v == 1.5 }

func vfxStories() []storyModule {
	// Poster / vfx.Image state.
	posterMode := vfx.StylizeHalftone
	posterStyle := vfx.HalftoneLattice
	posterCell := float32(1.5)
	posterLevels := float32(6)
	posterStr := float32(1.0)
	posterSat := float32(0.0)
	posterCon := float32(1.35)
	posterThreshold := float32(0)
	posterAngle := float32(10)
	posterJitter := float32(0.12)
	posterSeed := float32(7)

	// Texture state.
	texVariant := vfx.TextureHalftone
	texColor := "Text"
	texBg := "Surface"
	texDensity := float32(0.30)
	texSpacing := float32(3.2)
	texCell := float32(1.5)
	texAngle := float32(45)
	texJitter := float32(0.05)
	texSeed := float32(7)
	texGrain := float32(0.06)
	texDark := false
	texHMode := vfx.HalftoneUniform
	texFMode := vfx.FusedLinearRight
	texEdge := float32(24)

	// Gradient state.
	gradEffect := vfx.StylizeBayer
	gradMode := vfx.GradientLinearRight
	gradColorB := "Accent"
	gradCell := float32(1.5)
	gradLevels := float32(6)
	gradRadius := float32(0.72)
	gradStyle := vfx.HalftoneLattice
	gradAngle := float32(10)
	gradJitter := float32(0.05)
	gradSeed := float32(7)

	// Shadow state.
	shVariant := vfx.ShadowHalftone
	shColor := "ShadowSM"
	shOffsetY := float32(6)
	shSpread := float32(0)
	shBlur := float32(12)
	shDensity := float32(0.85)
	shCell := float32(0.85)
	shOpacity := float32(1)
	shBorderW := float32(1.5)

	// Filter state.
	filMode := vfx.StylizeHalftone
	filStyle := vfx.HalftoneLattice
	filStrength := float32(0.72)
	filCell := float32(1.5)
	filLevels := float32(4)
	filContrast := float32(1.10)
	filThreshold := float32(0)
	filSat := float32(0.20)
	filDesat := false
	filAngle := float32(10)
	filJitter := float32(0.05)
	filSeed := float32(7)

	posterColors := func(pal theme.Palette) (ui.Color, ui.Color) {
		if pal.Dark {
			return pal.SurfaceSunken, pal.Text
		}
		return pal.Inverse, pal.InverseText
	}
	posterColorExprs := func(pal theme.Palette) (string, string) {
		if pal.Dark {
			return "pal.SurfaceSunken", "pal.Text"
		}
		return "pal.Inverse", "pal.InverseText"
	}

	posterProps := func(pal theme.Palette) vfx.ImageProps {
		paper, ink := posterColors(pal)
		p := vfx.ImageProps{
			Mode:       posterMode,
			CellSize:   posterCell,
			Strength:   posterStr,
			Levels:     posterLevels,
			Saturation: posterSat,
			Contrast:   posterCon,
			Threshold:  posterThreshold,
			AngleDeg:   posterAngle,
			Jitter:     posterJitter,
			Seed:       posterSeed,
			PaperColor: paper,
			InkColor:   ink,
		}
		if posterMode == vfx.StylizeHalftone {
			p.HalftoneStyle = posterStyle
		}
		return p
	}
	posterCode := func(pal theme.Palette) string {
		paperExpr, inkExpr := posterColorExprs(pal)
		fields := []string{
			snippetField("Mode", stylizeModeName(posterMode)),
		}
		if !isDefaultCell(posterCell) {
			fields = append(fields, snippetField("CellSize", snippetFloat(posterCell)+" // vfx.DefaultCellSize"))
		}
		if posterStr != 1 {
			fields = append(fields, snippetField("Strength", snippetFloat(posterStr)))
		}
		if posterLevels != 4 {
			fields = append(fields, snippetField("Levels", snippetFloat(posterLevels)))
		}
		if posterSat != 0 {
			fields = append(fields, snippetField("Saturation", snippetFloat(posterSat)))
		}
		if posterCon != 1 {
			fields = append(fields, snippetField("Contrast", snippetFloat(posterCon)))
		}
		if posterThreshold != 0 {
			fields = append(fields, snippetField("Threshold", snippetFloat(posterThreshold)))
		}
		if posterMode == vfx.StylizeHalftone {
			if posterStyle != vfx.HalftoneLattice {
				fields = append(fields, snippetField("HalftoneStyle", halftoneStyleName(posterStyle)))
			}
			if posterAngle != 10 {
				fields = append(fields, snippetField("AngleDeg", snippetFloat(posterAngle)))
			}
			if posterJitter != 0 {
				fields = append(fields, snippetField("Jitter", snippetFloat(posterJitter)))
			}
			if posterSeed != 0 {
				fields = append(fields, snippetField("Seed", snippetFloat(posterSeed)))
			}
		}
		fields = append(fields, snippetField("PaperColor", paperExpr), snippetField("InkColor", inkExpr))
		return snippetCall("vfx.Image(c, bmp", "vfx.ImageProps", fields...)
	}

	texProps := func(pal theme.Palette) (vfx.TextureProps, string, string) {
		col, colExpr := vfxPaletteColor(texColor, pal)
		bg := pal.Surface
		bgExpr := "pal.Surface"
		if texBg == "Background" {
			bg = pal.Background
			bgExpr = "pal.Background"
		} else if texBg == "SurfaceSunken" {
			bg = pal.SurfaceSunken
			bgExpr = "pal.SurfaceSunken"
		}
		p := vfx.TextureProps{
			Variant:      texVariant,
			Color:        col,
			Spacing:      texSpacing,
			CellSize:     texCell,
			Density:      texDensity,
			AngleDeg:     texAngle,
			Jitter:       texJitter,
			HalftoneMode: texHMode,
			FusedMode:    texFMode,
			EdgeWidth:    texEdge,
			GrainAmount:  texGrain,
			Seed:         texSeed,
			Dark:         texDark,
			Background:   bg,
		}
		return p, colExpr, bgExpr
	}
	texCode := func() string {
		pal := theme.LightPaper().Palette
		_, colExpr, bgExpr := texProps(pal)
		fields := []string{
			snippetField("Variant", textureVariantName(texVariant)),
			snippetField("Color", colExpr),
		}
		switch texVariant {
		case vfx.TextureHalftone:
			fields = append(fields,
				snippetField("Density", snippetFloat(texDensity)),
				snippetField("Spacing", snippetFloat(texSpacing)),
			)
			if texAngle != 45 {
				fields = append(fields, snippetField("AngleDeg", snippetFloat(texAngle)))
			}
			if texHMode != vfx.HalftoneUniform {
				fields = append(fields, snippetField("HalftoneMode", halftoneModeName(texHMode)))
			}
			if texJitter != 0 {
				fields = append(fields, snippetField("Jitter", snippetFloat(texJitter)))
			}
			if texSeed != 0 {
				fields = append(fields, snippetField("Seed", snippetFloat(texSeed)))
			}
		case vfx.TextureFused:
			fields = append(fields,
				snippetField("Density", snippetFloat(texDensity)),
				snippetField("Spacing", snippetFloat(texSpacing)),
			)
			if texAngle != 10 {
				fields = append(fields, snippetField("AngleDeg", snippetFloat(texAngle)))
			}
			if texFMode != vfx.FusedLinearRight {
				fields = append(fields, snippetField("FusedMode", fusedModeName(texFMode)))
			}
			if texFMode == vfx.FusedInnerEdge && texEdge != 24 {
				fields = append(fields, snippetField("EdgeWidth", snippetFloat(texEdge)))
			}
			if texJitter != 0 {
				fields = append(fields, snippetField("Jitter", snippetFloat(texJitter)))
			}
			if texSeed != 0 {
				fields = append(fields, snippetField("Seed", snippetFloat(texSeed)))
			}
		case vfx.TextureRisograph:
			if texGrain != 0.06 {
				fields = append(fields, snippetField("GrainAmount", snippetFloat(texGrain)))
			}
		case vfx.TextureDotField:
			if texDensity != 0.24 {
				fields = append(fields, snippetField("Density", snippetFloat(texDensity)))
			}
			if !isDefaultCell(texCell) {
				fields = append(fields, snippetField("CellSize", snippetFloat(texCell)))
			}
			if texSeed != 0 {
				fields = append(fields, snippetField("Seed", snippetFloat(texSeed)))
			}
		case vfx.TextureSurface:
			if texGrain != 0.06 {
				fields = append(fields, snippetField("GrainAmount", snippetFloat(texGrain)))
			}
			if texDark {
				fields = append(fields, "Dark: true")
			}
		}
		fields = append(fields, snippetField("Background", bgExpr))
		return snippetCall("vfx.Texture(c, fn", "vfx.TextureProps", fields...)
	}

	gradProps := func(pal theme.Palette) (vfx.GradientProps, string) {
		colB, colExpr := vfxPaletteColor(gradColorB, pal)
		p := vfx.GradientProps{
			Mode:          gradMode,
			Effect:        gradEffect,
			ColorA:        pal.Surface,
			ColorB:        colB,
			CellSize:      gradCell,
			Levels:        gradLevels,
			RadiusNorm:    gradRadius,
			HalftoneStyle: gradStyle,
			AngleDeg:      gradAngle,
			Jitter:        gradJitter,
			Seed:          gradSeed,
		}
		return p, colExpr
	}
	gradCode := func() string {
		pal := theme.LightPaper().Palette
		_, colExpr := gradProps(pal)
		fields := []string{
			snippetField("Mode", gradientModeName(gradMode)),
			snippetField("Effect", stylizeModeName(gradEffect)),
			"ColorA: pal.Surface",
			snippetField("ColorB", colExpr),
		}
		if !isDefaultCell(gradCell) && gradEffect == vfx.StylizeBayer {
			fields = append(fields, snippetField("CellSize", snippetFloat(gradCell)))
		}
		if gradLevels != 6 {
			fields = append(fields, snippetField("Levels", snippetFloat(gradLevels)))
		}
		if gradMode == vfx.GradientRadial && gradRadius != 0.72 {
			fields = append(fields, snippetField("RadiusNorm", snippetFloat(gradRadius)))
		}
		if gradEffect == vfx.StylizeHalftone {
			if !isDefaultCell(gradCell) {
				fields = append(fields, snippetField("CellSize", snippetFloat(gradCell)))
			}
			if gradStyle != vfx.HalftoneLattice {
				fields = append(fields, snippetField("HalftoneStyle", halftoneStyleName(gradStyle)))
			}
			if gradAngle != 10 {
				fields = append(fields, snippetField("AngleDeg", snippetFloat(gradAngle)))
			}
			if gradJitter != 0 {
				fields = append(fields, snippetField("Jitter", snippetFloat(gradJitter)))
			}
			if gradSeed != 0 {
				fields = append(fields, snippetField("Seed", snippetFloat(gradSeed)))
			}
		}
		return snippetCall("vfx.Gradient(c, fn", "vfx.GradientProps", fields...)
	}

	shadowProps := func(pal theme.Palette) (vfx.ShadowProps, string) {
		col := pal.ShadowSM
		colExpr := "pal.ShadowSM"
		if shColor == "ShadowLG" {
			col = pal.ShadowLG
			colExpr = "pal.ShadowLG"
		} else if shColor == "Text" {
			col = pal.Text
			colExpr = "pal.Text"
		}
		p := vfx.ShadowProps{
			Variant:     shVariant,
			OffsetY:     shOffsetY,
			Spread:      shSpread,
			Blur:        shBlur,
			CellSize:    shCell,
			Density:     shDensity,
			Color:       col,
			Opacity:     shOpacity,
			Fill:        pal.Surface,
			BorderColor: pal.Border,
			BorderWidth: shBorderW,
		}
		return p, colExpr
	}
	shadowCode := func() string {
		pal := theme.LightPaper().Palette
		_, colExpr := shadowProps(pal)
		fields := []string{
			snippetField("Variant", shadowVariantName(shVariant)),
			snippetField("OffsetY", snippetFloat(shOffsetY)),
		}
		if shBlur != 12 {
			fields = append(fields, snippetField("Blur", snippetFloat(shBlur)))
		}
		if shSpread != 0 {
			fields = append(fields, snippetField("Spread", snippetFloat(shSpread)))
		}
		fields = append(fields,
			snippetField("Density", snippetFloat(shDensity)),
			snippetField("Color", colExpr),
		)
		if shCell != 0.85 {
			fields = append(fields, snippetField("CellSize", snippetFloat(shCell)))
		}
		if shOpacity != 1 {
			fields = append(fields, snippetField("Opacity", snippetFloat(shOpacity)))
		}
		fields = append(fields, "Fill: pal.Surface", "BorderColor: pal.Border")
		if shBorderW != 1.5 {
			fields = append(fields, snippetField("BorderWidth", snippetFloat(shBorderW)))
		}
		return snippetCall("vfx.Shadow(c, fn", "vfx.ShadowProps", fields...)
	}

	filterProps := func(pal theme.Palette) vfx.FilterProps {
		return vfx.FilterProps{
			Mode:          filMode,
			CellSize:      filCell,
			Strength:      filStrength,
			Levels:        filLevels,
			Saturation:    filSat,
			Desaturate:    filDesat,
			Contrast:      filContrast,
			Threshold:     filThreshold,
			AngleDeg:      filAngle,
			HalftoneStyle: filStyle,
			Jitter:        filJitter,
			Seed:          filSeed,
			DarkColor:     pal.Text,
			LightColor:    pal.Surface,
		}
	}
	filterCode := func() string {
		fields := []string{
			snippetField("Mode", stylizeModeName(filMode)),
		}
		if !isDefaultCell(filCell) {
			fields = append(fields, snippetField("CellSize", snippetFloat(filCell)))
		}
		if filStrength != 1 {
			fields = append(fields, snippetField("Strength", snippetFloat(filStrength)))
		}
		if filLevels != 4 {
			fields = append(fields, snippetField("Levels", snippetFloat(filLevels)))
		}
		if filContrast != 1 {
			fields = append(fields, snippetField("Contrast", snippetFloat(filContrast)))
		}
		if filThreshold != 0 {
			fields = append(fields, snippetField("Threshold", snippetFloat(filThreshold)))
		}
		if filDesat {
			fields = append(fields, "Desaturate: true")
		} else if filSat != 1 {
			fields = append(fields, snippetField("Saturation", snippetFloat(filSat)))
		}
		if filMode == vfx.StylizeHalftone {
			if filStyle != vfx.HalftoneLattice {
				fields = append(fields, snippetField("HalftoneStyle", halftoneStyleName(filStyle)))
			}
			if filAngle != 10 {
				fields = append(fields, snippetField("AngleDeg", snippetFloat(filAngle)))
			}
			if filJitter != 0 {
				fields = append(fields, snippetField("Jitter", snippetFloat(filJitter)))
			}
			if filSeed != 0 {
				fields = append(fields, snippetField("Seed", snippetFloat(filSeed)))
			}
		}
		fields = append(fields, "DarkColor: pal.Text", "LightColor: pal.Surface")
		return snippetCall("vfx.Filter(c, fn", "vfx.FilterProps", fields...)
	}

	return []storyModule{
		{
			ID:       "vfx-image",
			Category: "VFX",
			Name:     "Image",
			Pkg:      "ink/vfx",
			Summary:   "Real-time print stylization for any *ui.Bitmap via vfx.Image: Original, Bayer dither, and Halftone (Lattice / Fused / Stipple).",
			SummaryZH: "通过 vfx.Image 对任意 *ui.Bitmap 做实时印刷风格化：原图 / Bayer 抖动 / 半调（网点 / 融合 / 星点）。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				bmp := getSamplePortraitBitmap()
				imagePaper, imageInk := posterColors(pal)
				paperExpr, inkExpr := posterColorExprs(pal)
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "poster-usage", func() string { return posterCode(pal) }, func() {
					posterMode = vfx.StylizeHalftone
					posterStyle = vfx.HalftoneLattice
					posterCell = 1.5
					posterLevels = 6
					posterStr = 1.0
					posterSat = 0.0
					posterCon = 1.35
					posterThreshold = 0
					posterAngle = 10
					posterJitter = 0.12
					posterSeed = 7
				}, func() {
					controlRow(c, t, "Mode", func() {
						choiceButtons(c, "poster-mode", []choiceItem{
							{"Original", posterMode == vfx.StylizeOriginal, func() { posterMode = vfx.StylizeOriginal }},
							{"Halftone", posterMode == vfx.StylizeHalftone, func() { posterMode = vfx.StylizeHalftone }},
							{"Bayer", posterMode == vfx.StylizeBayer, func() { posterMode = vfx.StylizeBayer }},
						})
					})
					if posterMode == vfx.StylizeHalftone {
						controlRow(c, t, "HalftoneStyle", func() {
							choiceButtons(c, "poster-style", []choiceItem{
								{"Lattice", posterStyle == vfx.HalftoneLattice, func() { posterStyle = vfx.HalftoneLattice }},
								{"Fused", posterStyle == vfx.HalftoneFused, func() { posterStyle = vfx.HalftoneFused }},
								{"Stipple", posterStyle == vfx.HalftoneStipple, func() { posterStyle = vfx.HalftoneStipple }},
							})
						})
					}
					controlRow(c, t, "CellSize", func() {
						forms.Slider(c, "poster-cell", &posterCell, forms.SliderProps{Min: 1, Max: 5, ValueText: snippetFloat(posterCell) + "px"})
					})
					controlRow(c, t, "Strength", func() {
						forms.Slider(c, "poster-str", &posterStr, forms.SliderProps{Min: 0, Max: 1, ValueText: fmt.Sprintf("%.0f%%", posterStr*100)})
					})
					controlRow(c, t, "Levels", func() {
						forms.Slider(c, "poster-lvl", &posterLevels, forms.SliderProps{Min: 2, Max: 12, ValueText: snippetFloat(posterLevels)})
					})
					controlRow(c, t, "Saturation", func() {
						forms.Slider(c, "poster-sat", &posterSat, forms.SliderProps{Min: 0, Max: 1.6, ValueText: snippetFloat(posterSat)})
					})
					controlRow(c, t, "Contrast", func() {
						forms.Slider(c, "poster-con", &posterCon, forms.SliderProps{Min: 0.6, Max: 1.8, ValueText: snippetFloat(posterCon)})
					})
					controlRow(c, t, "Threshold", func() {
						forms.Slider(c, "poster-th", &posterThreshold, forms.SliderProps{Min: 0, Max: 0.6, ValueText: snippetFloat(posterThreshold)})
					})
					if posterMode == vfx.StylizeHalftone {
						controlRow(c, t, "AngleDeg", func() {
							forms.Slider(c, "poster-ang", &posterAngle, forms.SliderProps{Min: 0, Max: 90, ValueText: snippetFloat(posterAngle) + "°"})
						})
						controlRow(c, t, "Jitter", func() {
							forms.Slider(c, "poster-jit", &posterJitter, forms.SliderProps{Min: 0, Max: 0.85, ValueText: snippetFloat(posterJitter)})
						})
						controlRow(c, t, "Seed", func() {
							forms.Slider(c, "poster-seed", &posterSeed, forms.SliderProps{Min: 0, Max: 24, ValueText: snippetFloat(posterSeed)})
						})
					}
				}, func() {
					vfx.Image(c, bmp, posterProps(pal)).Size(280, 480).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
				})

				sectionTitle(c, t, "Examples")
				matrixCells := []matrixCell{}
				for _, preset := range []struct {
					label string
					props vfx.ImageProps
				}{
					{tr(c, "Original", "原图"), vfx.ImageProps{Mode: vfx.StylizeOriginal, Levels: 6, Contrast: 1.35, PaperColor: imagePaper, InkColor: imageInk}},
					{"Bayer", vfx.ImageProps{Mode: vfx.StylizeBayer, CellSize: 1.5, Levels: 6, Contrast: 1.35, PaperColor: imagePaper, InkColor: imageInk}},
					{"Halftone · Lattice", vfx.ImageProps{Mode: vfx.StylizeHalftone, HalftoneStyle: vfx.HalftoneLattice, AngleDeg: 45, Levels: 6, Contrast: 1.35, PaperColor: imagePaper, InkColor: imageInk}},
					{"Halftone · Fused", vfx.ImageProps{Mode: vfx.StylizeHalftone, HalftoneStyle: vfx.HalftoneFused, AngleDeg: 10, Levels: 6, Contrast: 1.35, PaperColor: imagePaper, InkColor: imageInk}},
					{"Halftone · Stipple", vfx.ImageProps{Mode: vfx.StylizeHalftone, HalftoneStyle: vfx.HalftoneStipple, CellSize: 1.8, AngleDeg: 10, Jitter: 0.82, Seed: 7, Levels: 5, Contrast: 1.6, PaperColor: imagePaper, InkColor: imageInk}},
					{"Halftone · Jitter", vfx.ImageProps{Mode: vfx.StylizeHalftone, HalftoneStyle: vfx.HalftoneLattice, AngleDeg: 10, Jitter: 0.55, Seed: 3, Levels: 5, Contrast: 1.35, PaperColor: imagePaper, InkColor: imageInk}},
				} {
					pr := preset
					matrixCells = append(matrixCells, matrixCell{
						Label: pr.label,
						Preview: func() {
							vfx.Image(c, bmp, pr.props).Size(140, 240).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
						},
					})
				}
				host.matrixCard(c, t, "poster-matrix", `// Switch modes and halftone styles on the same vfx.Image engine
// Mode: Original / Bayer / Halftone(HalftoneLattice / HalftoneFused / HalftoneStipple)`, 4, matrixCells)

				host.exampleCard(c, t, "poster-stipple", tr(c, "POSTER · Halftone stipple (noise glow)", "POSTER · 半调星点（噪点辉光）"), fmt.Sprintf(`vfx.Image(c, bmp, vfx.ImageProps{
	Mode:          vfx.StylizeHalftone,
	HalftoneStyle: vfx.HalftoneStipple,
	CellSize:      1.8,
	AngleDeg:      10,
	Jitter:        0.82,
	Seed:          7,
	Levels:        5,
	Contrast:      1.6,
	PaperColor:    %s,
	InkColor:      %s,
})`, paperExpr, inkExpr), func() {
					vfx.Image(c, bmp, vfx.ImageProps{
						Mode:          vfx.StylizeHalftone,
						HalftoneStyle: vfx.HalftoneStipple,
						CellSize:      1.8,
						AngleDeg:      10,
						Jitter:        0.82,
						Seed:          7,
						Levels:        5,
						Contrast:      1.6,
						PaperColor:    imagePaper,
						InkColor:      imageInk,
					}).Size(280, 480).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
				})

				host.exampleCard(c, t, "poster-bayer", tr(c, "POSTER · Bayer 3-level duotone", "POSTER · Bayer 三阶双色"), fmt.Sprintf(`vfx.Image(c, bmp, vfx.ImageProps{
	Mode:       vfx.StylizeBayer,
	CellSize:   2.0,
	Levels:     3,
	Strength:   1.0,
	Contrast:   1.5,
	PaperColor: %s,
	InkColor:   %s,
})`, paperExpr, inkExpr), func() {
					vfx.Image(c, bmp, vfx.ImageProps{
						Mode:       vfx.StylizeBayer,
						CellSize:   2.0,
						Levels:     3,
						Strength:   1.0,
						Contrast:   1.5,
						PaperColor: imagePaper,
						InkColor:   imageInk,
					}).Size(280, 480).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
				})

				host.exampleCard(c, t, "poster-dotmatrix", tr(c, "POSTER · BOSS halftone poster", "POSTER · BOSS 半调点阵海报"), `// Dark specimen colors scoped to cmd/storybook poster example
bondGround, bondSilver := ui.Hex("#111212"), ui.Hex("#E4E6E4")
vfx.Texture(c, fn, vfx.TextureProps{
	Variant:  vfx.TextureDotField,
	Color:    bondSilver,
	Density:  0.008,
	CellSize: 4.2,
	Seed:     7,
})
vfx.Image(c, bmp, vfx.ImageProps{
	Mode:          vfx.StylizeHalftone,
	HalftoneStyle: vfx.HalftoneLattice,
	CellSize:      3.4,
	Strength:      1.0,
	Levels:        6,
	Saturation:    0.0,
	Contrast:      1.40,
	Threshold:     0.20, // Suppress low-luminance background clutter
	AngleDeg:      0, // Orthogonal dot grid
	PaperColor:    bondGround,
	InkColor:      bondSilver,
}).Size(520, 520)`, func() {
					bondGround := ui.Hex("#111212")            // guardrail:allow-color
					bondSilver := ui.Hex("#E4E6E4")            // guardrail:allow-color
					bondMuted := ui.Hex("#848886")             // guardrail:allow-color
					bondSparse := ui.RGBA(228, 230, 228, 0.72) // guardrail:allow-color
					bondBorder := ui.RGBA(132, 136, 134, 0.28) // guardrail:allow-color
					small := func(s string, size float32, weight int, spacing float32, col ui.Color) {
						ui.Text(c, s).Font(t.Typography.Mono).FontSize(size).FontWeight(weight).LetterSpacing(spacing).TextColor(col).SingleLine()
					}
					ui.Box(c).
						Width(640).
						Height(640).
						Background(bondGround).
						BorderWidth(1).
						BorderColor(bondBorder).
						Children(func() {
							vfx.Image(c, bmp, vfx.ImageProps{
								Mode:          vfx.StylizeHalftone,
								HalftoneStyle: vfx.HalftoneLattice,
								CellSize:      3.4,
								Strength:      1.0,
								Levels:        6,
								Saturation:    0.0,
								Contrast:      1.40,
								Threshold:     0.20,
								AngleDeg:      0,
								PaperColor:    bondGround,
								InkColor:      bondSilver,
							}).Absolute().Left(60).Top(92).Width(520).Height(520)

							// Random sparse round dots overlaid across the portrait and background.
							vfx.Texture(c, nil, vfx.TextureProps{
								Variant:  vfx.TextureDotField,
								Color:    bondSparse,
								Density:  0.008,
								CellSize: 4.2,
								Seed:     7,
							}).Absolute().Left(0).Top(0).Right(0).Bottom(0)

							ui.Column(c).Absolute().Left(26).Top(22).Gap(3).Children(func() {
								small("BOSS", 40, 700, 4, bondSilver)
								small("VARIANT · LOKI", 9.5, 500, 1.6, bondMuted)
							})
							ui.Column(c).Absolute().Right(24).Top(22).AlignItems(ui.End).Gap(2).Children(func() {
								small("Nº 01", 12, 600, 0.8, bondSilver)
								small("EYES ONLY", 8.5, 500, 0.6, bondMuted)
								small("IDENTITY MATCH", 8.5, 500, 0.6, bondMuted)
								small("DOT MATRIX 3.4px", 8.5, 500, 0.6, bondMuted)
							})
							ui.Column(c).Absolute().Left(26).Bottom(22).Gap(1).Children(func() {
								small("OBSERVE", 8.5, 500, 0.6, bondMuted)
								small("TRACK", 8.5, 500, 0.6, bondMuted)
								small("PRUNE", 8.5, 500, 0.6, bondMuted)
								ui.Box(c).Height(4)
								small("TVA 26", 22, 600, 2.5, bondSilver)
							})
							ui.Column(c).Absolute().Right(24).Bottom(22).AlignItems(ui.End).Gap(2).Children(func() {
								small("20", 14, 600, 0.6, bondSilver)
								small("26", 14, 600, 0.6, bondSilver)
								small("TIME VARIANCE AUTHORITY", 8.5, 500, 0.6, bondMuted)
							})
						})
				})
			},
		},
		{
			ID:       "vfx-texture",
			Category: "VFX",
			Name:     "Texture",
			Pkg:      "ink/vfx",
			Summary:   "Procedural texture primitive unifying Halftone, Fused, Risograph, DotField, and Surface variants.",
			SummaryZH: "程序化纹理原语容器，统一拥有 Halftone / Fused / Risograph / DotField / Surface 五种变体。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "vfx-texture-usage", texCode, func() {
					texVariant = vfx.TextureHalftone
					texColor = "Text"
					texBg = "Surface"
					texDensity = 0.30
					texSpacing = 3.2
					texCell = 1.5
					texAngle = 45
					texJitter = 0.05
					texSeed = 7
					texGrain = 0.06
					texDark = false
					texHMode = vfx.HalftoneUniform
					texFMode = vfx.FusedLinearRight
					texEdge = 24
				}, func() {
					controlRow(c, t, "Variant", func() {
						choiceButtons(c, "tex-var", []choiceItem{
							{"Halftone", texVariant == vfx.TextureHalftone, func() { texVariant = vfx.TextureHalftone }},
							{"Fused", texVariant == vfx.TextureFused, func() { texVariant = vfx.TextureFused }},
							{"Risograph", texVariant == vfx.TextureRisograph, func() { texVariant = vfx.TextureRisograph }},
							{"DotField", texVariant == vfx.TextureDotField, func() { texVariant = vfx.TextureDotField }},
							{"Surface", texVariant == vfx.TextureSurface, func() { texVariant = vfx.TextureSurface }},
						})
					})
					controlRow(c, t, "Color", func() {
						choiceButtons(c, "tex-col", []choiceItem{
							{"Text", texColor == "Text", func() { texColor = "Text" }},
							{"Accent", texColor == "Accent", func() { texColor = "Accent" }},
							{"Success", texColor == "Success", func() { texColor = "Success" }},
							{"Danger", texColor == "Danger", func() { texColor = "Danger" }},
						})
					})
					controlRow(c, t, "Background", func() {
						choiceButtons(c, "tex-bg", []choiceItem{
							{"Surface", texBg == "Surface", func() { texBg = "Surface" }},
							{"Sunken", texBg == "SurfaceSunken", func() { texBg = "SurfaceSunken" }},
							{"Background", texBg == "Background", func() { texBg = "Background" }},
						})
					})
					switch texVariant {
					case vfx.TextureHalftone:
						controlRow(c, t, "Density", func() {
							forms.Slider(c, "tex-dens", &texDensity, forms.SliderProps{Min: 0.04, Max: 0.72, ValueText: snippetFloat(texDensity)})
						})
						controlRow(c, t, "Spacing", func() {
							forms.Slider(c, "tex-space", &texSpacing, forms.SliderProps{Min: 2, Max: 6, ValueText: snippetFloat(texSpacing) + "px"})
						})
						controlRow(c, t, "AngleDeg", func() {
							forms.Slider(c, "tex-ang", &texAngle, forms.SliderProps{Min: 0, Max: 90, ValueText: snippetFloat(texAngle) + "°"})
						})
						controlRow(c, t, "HalftoneMode", func() {
							items := []choiceItem{}
							for _, m := range []vfx.HalftoneMode{vfx.HalftoneUniform, vfx.HalftoneFadeDown, vfx.HalftoneFadeUp, vfx.HalftoneFadeRight} {
								mode := m
								items = append(items, choiceItem{halftoneModeLabel(c, mode), texHMode == mode, func() { texHMode = mode }})
							}
							choiceButtons(c, "tex-hmode", items)
						})
						controlRow(c, t, "Jitter", func() {
							forms.Slider(c, "tex-jit", &texJitter, forms.SliderProps{Min: 0, Max: 0.85, ValueText: snippetFloat(texJitter)})
						})
						controlRow(c, t, "Seed", func() {
							forms.Slider(c, "tex-seed", &texSeed, forms.SliderProps{Min: 0, Max: 24, ValueText: snippetFloat(texSeed)})
						})
					case vfx.TextureFused:
						controlRow(c, t, "Density", func() {
							forms.Slider(c, "tex-dens", &texDensity, forms.SliderProps{Min: 0.04, Max: 0.72, ValueText: snippetFloat(texDensity)})
						})
						controlRow(c, t, "Spacing", func() {
							forms.Slider(c, "tex-space", &texSpacing, forms.SliderProps{Min: 2, Max: 6, ValueText: snippetFloat(texSpacing) + "px"})
						})
						controlRow(c, t, "AngleDeg", func() {
							forms.Slider(c, "tex-ang", &texAngle, forms.SliderProps{Min: 0, Max: 90, ValueText: snippetFloat(texAngle) + "°"})
						})
						controlRow(c, t, "FusedMode", func() {
							items := []choiceItem{}
							for _, m := range []vfx.FusedMode{vfx.FusedLinearRight, vfx.FusedLinearDown, vfx.FusedLinearUp, vfx.FusedInnerEdge} {
								mode := m
								items = append(items, choiceItem{fusedModeLabel(c, mode), texFMode == mode, func() { texFMode = mode }})
							}
							choiceButtons(c, "tex-fmode", items)
						})
						if texFMode == vfx.FusedInnerEdge {
							controlRow(c, t, "EdgeWidth", func() {
								forms.Slider(c, "tex-edge", &texEdge, forms.SliderProps{Min: 6, Max: 64, ValueText: snippetFloat(texEdge) + "px"})
							})
						}
						controlRow(c, t, "Jitter", func() {
							forms.Slider(c, "tex-jit", &texJitter, forms.SliderProps{Min: 0, Max: 0.85, ValueText: snippetFloat(texJitter)})
						})
						controlRow(c, t, "Seed", func() {
							forms.Slider(c, "tex-seed", &texSeed, forms.SliderProps{Min: 0, Max: 24, ValueText: snippetFloat(texSeed)})
						})
					case vfx.TextureDotField:
						controlRow(c, t, "Density", func() {
							forms.Slider(c, "tex-dens", &texDensity, forms.SliderProps{Min: 0.005, Max: 0.6, ValueText: snippetFloat(texDensity)})
						})
						controlRow(c, t, "CellSize", func() {
							forms.Slider(c, "tex-cell", &texCell, forms.SliderProps{Min: 1, Max: 5, ValueText: snippetFloat(texCell) + "px"})
						})
						controlRow(c, t, "Seed", func() {
							forms.Slider(c, "tex-seed", &texSeed, forms.SliderProps{Min: 0, Max: 24, ValueText: snippetFloat(texSeed)})
						})
					case vfx.TextureRisograph, vfx.TextureSurface:
						controlRow(c, t, "GrainAmount", func() {
							forms.Slider(c, "tex-grain", &texGrain, forms.SliderProps{Min: 0.01, Max: 0.16, ValueText: snippetFloat(texGrain)})
						})
						if texVariant == vfx.TextureSurface {
							controlSwitch(c, t, "Dark", "tex-dark", &texDark)
						}
					}
				}, func() {
					p, _, _ := texProps(pal)
					vfx.Texture(c, nil, p).Size(320, 160).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
				})

				sectionTitle(c, t, "Examples")
				mat := []matrixCell{}
				for _, preset := range []struct {
					label string
					props vfx.TextureProps
				}{
					{"Halftone", vfx.TextureProps{Variant: vfx.TextureHalftone, Color: pal.Text, Density: 0.30, Spacing: 3.2, AngleDeg: 45, Jitter: 0.05, Seed: 7, Background: pal.Surface}},
					{"Fused", vfx.TextureProps{Variant: vfx.TextureFused, Color: pal.Text, Density: 0.46, Spacing: 3.2, AngleDeg: 10, Background: pal.Surface}},
					{"Risograph", vfx.TextureProps{Variant: vfx.TextureRisograph, Color: pal.Accent, GrainAmount: 0.06, Background: pal.Surface}},
					{"DotField", vfx.TextureProps{Variant: vfx.TextureDotField, Color: pal.Text, Density: 0.24, CellSize: 1.5, Seed: 7, Background: pal.Surface}},
					{"Surface", vfx.TextureProps{Variant: vfx.TextureSurface, Color: pal.Text, GrainAmount: 0.06, Background: pal.Surface}},
				} {
					pr := preset
					mat = append(mat, matrixCell{
						Label: pr.label,
						Preview: func() {
							vfx.Texture(c, nil, pr.props).FillWidth().Height(84).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
						},
					})
				}
				host.matrixCard(c, t, "vfx-tex-matrix", `// Texture unifies five procedural variants
// Variant: TextureHalftone / TextureFused / TextureRisograph / TextureDotField / TextureSurface`, 3, mat)

				host.exampleCard(c, t, "tex-riso", tr(c, "RISOGRAPH · Screen-print grain", "RISOGRAPH · 丝网印刷颗粒"), `vfx.Texture(c, fn, vfx.TextureProps{
	Variant:     vfx.TextureRisograph,
	Color:       pal.Accent,
	GrainAmount: 0.06,
	Background:  pal.Surface,
})`, func() {
					vfx.Texture(c, nil, vfx.TextureProps{
						Variant:     vfx.TextureRisograph,
						Color:       pal.Accent,
						GrainAmount: 0.06,
						Background:  pal.Surface,
					}).FillWidth().Height(100).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
				})

				host.exampleCard(c, t, "tex-dotfield", tr(c, "DOTFIELD · Sparse random dots", "DOTFIELD · 随机稀疏点阵"), `vfx.Texture(c, fn, vfx.TextureProps{
	Variant:    vfx.TextureDotField,
	Color:      pal.Text,
	Density:    0.24,
	CellSize:   1.5,
	Seed:       7,
	Background: pal.Surface,
})`, func() {
					vfx.Texture(c, nil, vfx.TextureProps{
						Variant:    vfx.TextureDotField,
						Color:      pal.Text,
						Density:    0.24,
						CellSize:   1.5,
						Seed:       7,
						Background: pal.Surface,
					}).FillWidth().Height(100).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
				})

				host.exampleCard(c, t, "tex-surface", tr(c, "SURFACE · Global paper grain", "SURFACE · 全局纸纹底纹"), `vfx.Texture(c, fn, vfx.TextureProps{
	Variant:     vfx.TextureSurface,
	Color:       pal.Text,
	GrainAmount: 0.06,
	Background:  pal.Surface,
})`, func() {
					vfx.Texture(c, func() {
						ui.Column(c).Fill().Padding(t.Space(4)).Gap(t.Space(1)).Children(func() {
							ui.Text(c, tr(c, "Paper grain (Surface)", "纸纹背景（Surface）")).Font(t.Typography.Sans).FontSize(t.Typography.BodySize).FontWeight(600).TextColor(pal.Text)
							ui.Text(c, tr(c, "TextureSurface carries the global paper grain", "TextureSurface 统一承载全局纸纹颗粒")).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
						})
					}, vfx.TextureProps{
						Variant:     vfx.TextureSurface,
						Color:       pal.Text,
						GrainAmount: 0.06,
						Background:  pal.Surface,
					}).FillWidth().Height(110).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
				})
			},
		},
		{
			ID:       "vfx-gradient",
			Category: "VFX",
			Name:     "Gradient",
			Pkg:      "ink/vfx",
			Summary:   "Bayer dither and Halftone gradients across LinearRight, LinearDown, LinearDiagonal, and Radial directions.",
			SummaryZH: "支持 Bayer 有序抖动与半调两族效果，覆盖 LinearRight / LinearDown / Diagonal / Radial 四种方向。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "vfx-gradient-usage", gradCode, func() {
					gradEffect = vfx.StylizeBayer
					gradMode = vfx.GradientLinearRight
					gradColorB = "Accent"
					gradCell = 1.5
					gradLevels = 6
					gradRadius = 0.72
					gradStyle = vfx.HalftoneLattice
					gradAngle = 10
					gradJitter = 0.05
					gradSeed = 7
				}, func() {
					controlRow(c, t, "Effect", func() {
						choiceButtons(c, "grad-eff", []choiceItem{
							{"Bayer", gradEffect == vfx.StylizeBayer, func() { gradEffect = vfx.StylizeBayer }},
							{"Halftone", gradEffect == vfx.StylizeHalftone, func() { gradEffect = vfx.StylizeHalftone }},
						})
					})
					controlRow(c, t, "Mode", func() {
						choiceButtons(c, "grad-mode", []choiceItem{
							{"→ Right", gradMode == vfx.GradientLinearRight, func() { gradMode = vfx.GradientLinearRight }},
							{"↓ Down", gradMode == vfx.GradientLinearDown, func() { gradMode = vfx.GradientLinearDown }},
							{"Diagonal", gradMode == vfx.GradientLinearDiagonal, func() { gradMode = vfx.GradientLinearDiagonal }},
							{"Radial", gradMode == vfx.GradientRadial, func() { gradMode = vfx.GradientRadial }},
						})
					})
					controlRow(c, t, "ColorB", func() {
						choiceButtons(c, "grad-col", []choiceItem{
							{"Accent", gradColorB == "Accent", func() { gradColorB = "Accent" }},
							{"Text", gradColorB == "Text", func() { gradColorB = "Text" }},
							{"Success", gradColorB == "Success", func() { gradColorB = "Success" }},
							{"Danger", gradColorB == "Danger", func() { gradColorB = "Danger" }},
						})
					})
					controlRow(c, t, "CellSize", func() {
						forms.Slider(c, "grad-cell", &gradCell, forms.SliderProps{Min: 1, Max: 5, ValueText: snippetFloat(gradCell) + "px"})
					})
					controlRow(c, t, "Levels", func() {
						forms.Slider(c, "grad-lvl", &gradLevels, forms.SliderProps{Min: 2, Max: 12, ValueText: snippetFloat(gradLevels)})
					})
					if gradMode == vfx.GradientRadial {
						controlRow(c, t, "RadiusNorm", func() {
							forms.Slider(c, "grad-rad", &gradRadius, forms.SliderProps{Min: 0.2, Max: 1.4, ValueText: snippetFloat(gradRadius)})
						})
					}
					if gradEffect == vfx.StylizeHalftone {
						controlRow(c, t, "HalftoneStyle", func() {
							choiceButtons(c, "grad-style", []choiceItem{
								{"Lattice", gradStyle == vfx.HalftoneLattice, func() { gradStyle = vfx.HalftoneLattice }},
								{"Fused", gradStyle == vfx.HalftoneFused, func() { gradStyle = vfx.HalftoneFused }},
								{"Stipple", gradStyle == vfx.HalftoneStipple, func() { gradStyle = vfx.HalftoneStipple }},
							})
						})
						controlRow(c, t, "AngleDeg", func() {
							forms.Slider(c, "grad-ang", &gradAngle, forms.SliderProps{Min: 0, Max: 90, ValueText: snippetFloat(gradAngle) + "°"})
						})
						controlRow(c, t, "Jitter", func() {
							forms.Slider(c, "grad-jit", &gradJitter, forms.SliderProps{Min: 0, Max: 0.85, ValueText: snippetFloat(gradJitter)})
						})
						controlRow(c, t, "Seed", func() {
							forms.Slider(c, "grad-seed", &gradSeed, forms.SliderProps{Min: 0, Max: 24, ValueText: snippetFloat(gradSeed)})
						})
					}
				}, func() {
					p, _ := gradProps(pal)
					vfx.Gradient(c, nil, p).Size(320, 140).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
				})

				sectionTitle(c, t, "Examples")
				mat := []matrixCell{}
				for _, effect := range []vfx.StylizeMode{vfx.StylizeBayer, vfx.StylizeHalftone} {
					for _, mode := range []vfx.GradientMode{vfx.GradientLinearRight, vfx.GradientLinearDown, vfx.GradientLinearDiagonal, vfx.GradientRadial} {
						eff, m := effect, mode
						mat = append(mat, matrixCell{
							Label: stylizeModeLabel(c, eff) + " · " + gradientModeName(m),
							Preview: func() {
								vfx.Gradient(c, nil, vfx.GradientProps{
									Mode:          m,
									Effect:        eff,
									ColorA:        pal.Surface,
									ColorB:        pal.Accent,
									CellSize:      2.0,
									Levels:        6,
									RadiusNorm:    0.72,
									HalftoneStyle: vfx.HalftoneLattice,
									AngleDeg:      10,
									Jitter:        0.05,
									Seed:          7,
								}).FillWidth().Height(72).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
							},
						})
					}
				}
				host.matrixCard(c, t, "vfx-grad-matrix", `// Two effect families × four directions
// Effect: vfx.StylizeBayer / vfx.StylizeHalftone
// Mode:   vfx.GradientLinearRight / LinearDown / LinearDiagonal / Radial`, 4, mat)

				host.exampleCard(c, t, "grad-bayer-radial", tr(c, "GRADIENT · Bayer radial", "GRADIENT · Bayer 径向"), `vfx.Gradient(c, fn, vfx.GradientProps{
	Mode:       vfx.GradientRadial,
	Effect:     vfx.StylizeBayer,
	ColorA:     pal.Surface,
	ColorB:     pal.Accent,
	CellSize:   1.5,
	Levels:     6,
	RadiusNorm: 0.72,
})`, func() {
					vfx.Gradient(c, nil, vfx.GradientProps{
						Mode:       vfx.GradientRadial,
						Effect:     vfx.StylizeBayer,
						ColorA:     pal.Surface,
						ColorB:     pal.Accent,
						CellSize:   1.5,
						Levels:     6,
						RadiusNorm: 0.72,
					}).FillWidth().Height(100).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
				})

				host.exampleCard(c, t, "grad-halftone-diag", tr(c, "GRADIENT · Halftone diagonal", "GRADIENT · 半调斜向"), `vfx.Gradient(c, fn, vfx.GradientProps{
	Mode:          vfx.GradientLinearDiagonal,
	Effect:        vfx.StylizeHalftone,
	ColorA:        pal.Surface,
	ColorB:        pal.Accent,
	CellSize:      1.5,
	HalftoneStyle: vfx.HalftoneLattice,
	AngleDeg:      10,
})`, func() {
					vfx.Gradient(c, nil, vfx.GradientProps{
						Mode:          vfx.GradientLinearDiagonal,
						Effect:        vfx.StylizeHalftone,
						ColorA:        pal.Surface,
						ColorB:        pal.Accent,
						CellSize:      1.5,
						HalftoneStyle: vfx.HalftoneLattice,
						AngleDeg:      10,
					}).FillWidth().Height(100).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
				})
			},
		},
		{
			ID:       "vfx-shadow",
			Category: "VFX",
			Name:     "Shadow",
			Pkg:      "ink/vfx",
			Summary:   "Strictly vertical single-pass Shadow → Fill → Stroke container supporting Halftone and Bayer shadow families.",
			SummaryZH: "严格垂直投影的单遍 Shadow → Fill → Stroke 容器，仅支持 Halftone 与 Bayer 两族效果。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "vfx-shadow-usage", shadowCode, func() {
					shVariant = vfx.ShadowHalftone
					shColor = "ShadowSM"
					shOffsetY = 6
					shSpread = 0
					shBlur = 12
					shDensity = 0.85
					shCell = 0.85
					shOpacity = 1
					shBorderW = 1.5
				}, func() {
					controlRow(c, t, "Variant", func() {
						choiceButtons(c, "sh-var", []choiceItem{
							{"Halftone", shVariant == vfx.ShadowHalftone, func() { shVariant = vfx.ShadowHalftone }},
							{"Bayer", shVariant == vfx.ShadowBayer, func() { shVariant = vfx.ShadowBayer }},
						})
					})
					controlRow(c, t, "Color", func() {
						choiceButtons(c, "sh-col", []choiceItem{
							{"ShadowSM", shColor == "ShadowSM", func() { shColor = "ShadowSM" }},
							{"ShadowLG", shColor == "ShadowLG", func() { shColor = "ShadowLG" }},
							{"Text", shColor == "Text", func() { shColor = "Text" }},
						})
					})
					controlRow(c, t, "OffsetY", func() {
						forms.Slider(c, "sh-oy", &shOffsetY, forms.SliderProps{Min: 0, Max: 20, ValueText: snippetFloat(shOffsetY) + "px"})
					})
					controlRow(c, t, "Blur", func() {
						forms.Slider(c, "sh-blur", &shBlur, forms.SliderProps{Min: 2, Max: 28, ValueText: snippetFloat(shBlur) + "px"})
					})
					controlRow(c, t, "Spread", func() {
						forms.Slider(c, "sh-spr", &shSpread, forms.SliderProps{Min: 0, Max: 20, ValueText: snippetFloat(shSpread) + "px"})
					})
					controlRow(c, t, "Density", func() {
						forms.Slider(c, "sh-dens", &shDensity, forms.SliderProps{Min: 0.2, Max: 1.0, ValueText: snippetFloat(shDensity)})
					})
					controlRow(c, t, "CellSize", func() {
						forms.Slider(c, "sh-cell", &shCell, forms.SliderProps{Min: 0.5, Max: 2.5, ValueText: snippetFloat(shCell) + "px"})
					})
					controlRow(c, t, "Opacity", func() {
						forms.Slider(c, "sh-op", &shOpacity, forms.SliderProps{Min: 0.1, Max: 1.0, ValueText: fmt.Sprintf("%.0f%%", shOpacity*100)})
					})
					controlRow(c, t, "BorderWidth", func() {
						forms.Slider(c, "sh-bw", &shBorderW, forms.SliderProps{Min: 0, Max: 3, ValueText: snippetFloat(shBorderW) + "px"})
					})
				}, func() {
					p, _ := shadowProps(pal)
					vfx.Shadow(c, func() {
						ui.Column(c).Padding(t.Space(4)).Gap(t.Space(1.5)).AlignItems(ui.Start).Children(func() {
							ui.Text(c, tr(c, "Single-pass shadow container", "单遍阴影容器")).Font(t.Typography.Sans).FontSize(t.Typography.BodySize).FontWeight(600).TextColor(pal.Text)
							ui.Text(c, shadowVariantName(shVariant)).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
						})
					}, p).Width(300).Height(104)
				})

				sectionTitle(c, t, "Examples")
				shCard := func(label string, props vfx.ShadowProps) matrixCell {
					return matrixCell{
						Label: label,
						Preview: func() {
							vfx.Shadow(c, func() {
								ui.Column(c).Padding(t.Space(3.5)).Gap(t.Space(1)).AlignItems(ui.Start).Children(func() {
									ui.Text(c, label).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).FontWeight(600).TextColor(pal.Text)
									ui.Text(c, "Shadow → Fill → Stroke").Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
								})
							}, props).FillWidth().Height(88)
						},
					}
				}
				baseFill := func(v vfx.ShadowVariant) vfx.ShadowProps {
					return vfx.ShadowProps{
						Variant:     v,
						OffsetY:     6,
						Blur:        14,
						Spread:      0,
						CellSize:    0.85,
						Density:     0.85,
						Color:       pal.ShadowSM,
						Fill:        pal.Surface,
						BorderColor: pal.Border,
						BorderWidth: t.Metrics.BorderDefault,
					}
				}
				host.matrixCard(c, t, "vfx-shadow-matrix", `// Strictly vertical shadow supporting only Halftone and Bayer families
// Variant: vfx.ShadowHalftone / vfx.ShadowBayer`, 2, []matrixCell{
					shCard("Halftone", baseFill(vfx.ShadowHalftone)),
					shCard("Bayer", baseFill(vfx.ShadowBayer)),
				})

				host.exampleCard(c, t, "sh-halftone", tr(c, "SHADOW · Halftone soft drop", "SHADOW · Halftone 浮层柔影"), `vfx.Shadow(c, fn, vfx.ShadowProps{
	Variant:     vfx.ShadowHalftone,
	OffsetY:     6,
	Blur:        14,
	Density:     0.85,
	CellSize:    0.85,
	Color:       pal.ShadowSM,
	Fill:        pal.Surface,
	BorderColor: pal.Border,
	BorderWidth: 1.5,
})`, func() {
					vfx.Shadow(c, func() {
						ui.Column(c).Padding(t.Space(4)).Gap(t.Space(1)).AlignItems(ui.Start).Children(func() {
							ui.Text(c, tr(c, "Overlay shadow", "浮层阴影")).Font(t.Typography.Sans).FontSize(t.Typography.BodySize).FontWeight(600).TextColor(pal.Text)
							ui.Text(c, tr(c, "Halftone · 0.85px sub-DIP dots", "Halftone · 0.85px 亚像素点径")).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
						})
					}, vfx.ShadowProps{
						Variant:     vfx.ShadowHalftone,
						OffsetY:     6,
						Blur:        14,
						Density:     0.85,
						CellSize:    0.85,
						Color:       pal.ShadowSM,
						Fill:        pal.Surface,
						BorderColor: pal.Border,
						BorderWidth: 1.5,
					}).Width(280).Height(96)
				})

				host.exampleCard(c, t, "sh-bayer", tr(c, "SHADOW · Bayer lattice drop", "SHADOW · Bayer 均匀点阵影"), `vfx.Shadow(c, fn, vfx.ShadowProps{
	Variant:     vfx.ShadowBayer,
	OffsetY:     8,
	Blur:        14,
	Density:     0.72,
	CellSize:    1.2,
	Color:       pal.ShadowLG,
	Opacity:     0.85,
	Fill:        pal.Surface,
	BorderColor: pal.Border,
	BorderWidth: 1.5,
})`, func() {
					vfx.Shadow(c, func() {
						ui.Column(c).Padding(t.Space(4)).Gap(t.Space(1)).AlignItems(ui.Start).Children(func() {
							ui.Text(c, tr(c, "Uniform lattice drop shadow", "均匀点阵柔影")).Font(t.Typography.Sans).FontSize(t.Typography.BodySize).FontWeight(600).TextColor(pal.Text)
							ui.Text(c, tr(c, "Bayer · omni-edge Blur falloff", "Bayer · 四周 Blur 衰减")).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
						})
					}, vfx.ShadowProps{
						Variant:     vfx.ShadowBayer,
						OffsetY:     8,
						Blur:        14,
						Density:     0.72,
						CellSize:    1.2,
						Color:       pal.ShadowLG,
						Opacity:     0.85,
						Fill:        pal.Surface,
						BorderColor: pal.Border,
						BorderWidth: 1.5,
					}).Width(280).Height(96)
				})
			},
		},
		{
			ID:       "vfx-filter",
			Category: "VFX",
			Name:     "Filter",
			Pkg:      "ink/vfx",
			Summary:   "Subtree post-processing filter backed by shader.LayerEffect: Original, Halftone, and Bayer with crisp 12–14px text legibility.",
			SummaryZH: "基于原生 shader.LayerEffect 的子树后处理滤镜：原图 / 半调 / Bayer，半调在 12–14px 中文下保持清晰可读。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "vfx-filter-usage", filterCode, func() {
					filMode = vfx.StylizeHalftone
					filStyle = vfx.HalftoneLattice
					filStrength = 0.72
					filCell = 1.5
					filLevels = 4
					filContrast = 1.10
					filThreshold = 0
					filSat = 0.20
					filDesat = false
					filAngle = 10
					filJitter = 0.05
					filSeed = 7
				}, func() {
					controlRow(c, t, "Mode", func() {
						choiceButtons(c, "fil-mode", []choiceItem{
							{"Original", filMode == vfx.StylizeOriginal, func() { filMode = vfx.StylizeOriginal }},
							{"Halftone", filMode == vfx.StylizeHalftone, func() { filMode = vfx.StylizeHalftone }},
							{"Bayer", filMode == vfx.StylizeBayer, func() { filMode = vfx.StylizeBayer }},
						})
					})
					if filMode == vfx.StylizeHalftone {
						controlRow(c, t, "HalftoneStyle", func() {
							choiceButtons(c, "fil-style", []choiceItem{
								{"Lattice", filStyle == vfx.HalftoneLattice, func() { filStyle = vfx.HalftoneLattice }},
								{"Fused", filStyle == vfx.HalftoneFused, func() { filStyle = vfx.HalftoneFused }},
								{"Stipple", filStyle == vfx.HalftoneStipple, func() { filStyle = vfx.HalftoneStipple }},
							})
						})
						controlRow(c, t, "Preset", func() {
							if actions.Button(c.Key("fil-fig7"), "fig-7 Stipple", actions.ButtonProps{Variant: actions.Secondary, Compact: true}).Clicked() {
								filMode = vfx.StylizeHalftone
								filStyle = vfx.HalftoneStipple
								filStrength = 0.86
								filCell = 1.5
								filLevels = 4
								filContrast = 1.12
								filJitter = 0.82
								filSeed = 7
							}
						})
					}
					controlRow(c, t, "Strength", func() {
						forms.Slider(c, "fil-str", &filStrength, forms.SliderProps{Min: 0, Max: 1, ValueText: fmt.Sprintf("%.0f%%", filStrength*100)})
					})
					controlRow(c, t, "CellSize", func() {
						forms.Slider(c, "fil-cell", &filCell, forms.SliderProps{Min: 1, Max: 3.5, ValueText: snippetFloat(filCell) + "px"})
					})
					controlRow(c, t, "Levels", func() {
						forms.Slider(c, "fil-lvl", &filLevels, forms.SliderProps{Min: 2, Max: 12, ValueText: snippetFloat(filLevels)})
					})
					controlRow(c, t, "Contrast", func() {
						forms.Slider(c, "fil-con", &filContrast, forms.SliderProps{Min: 0.6, Max: 1.8, ValueText: snippetFloat(filContrast)})
					})
					controlRow(c, t, "Threshold", func() {
						forms.Slider(c, "fil-th", &filThreshold, forms.SliderProps{Min: 0, Max: 0.6, ValueText: snippetFloat(filThreshold)})
					})
					controlRow(c, t, "Saturation", func() {
						forms.Slider(c, "fil-sat", &filSat, forms.SliderProps{Min: 0, Max: 1.6, ValueText: snippetFloat(filSat)})
					})
					controlSwitch(c, t, "Desaturate", "fil-desat", &filDesat)
					if filMode == vfx.StylizeHalftone {
						controlRow(c, t, "AngleDeg", func() {
							forms.Slider(c, "fil-ang", &filAngle, forms.SliderProps{Min: 0, Max: 90, ValueText: snippetFloat(filAngle) + "°"})
						})
						controlRow(c, t, "Jitter", func() {
							forms.Slider(c, "fil-jit", &filJitter, forms.SliderProps{Min: 0, Max: 0.85, ValueText: snippetFloat(filJitter)})
						})
						controlRow(c, t, "Seed", func() {
							forms.Slider(c, "fil-seed", &filSeed, forms.SliderProps{Min: 0, Max: 24, ValueText: snippetFloat(filSeed)})
						})
					}
				}, func() {
					vfx.Filter(c, func() {
						data.Card(c, func() {
							ui.Row(c).FillWidth().Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
								vfx.Gradient(c, nil, vfx.GradientProps{
									Mode:   vfx.GradientLinearRight,
									Effect: vfx.StylizeBayer,
									ColorA: pal.Accent,
									ColorB: pal.Surface,
									Levels: 16,
								}).Size(112, 52).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
								ui.Column(c).Grow(1).Gap(t.Space(1.5)).Children(func() {
									ui.Text(c, tr(c, "Real-time post-processed subtree", "实时后处理子树")).Font(t.Typography.Sans).FontSize(t.Typography.BodySize).FontWeight(600).TextColor(pal.Text)
									ui.Text(c, tr(c, "12px small text remains crisp and legible", "12px 中文小字保持清晰可读")).Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
								})
								actions.Button(c.Key("vfx-fil-btn"), tr(c, "Action", "操作"), actions.ButtonProps{Variant: actions.Primary})
							})
						}, data.CardProps{IndexLabel: "FILTERED SUBTREE"})
					}, filterProps(pal)).FillWidth()
				})

				sectionTitle(c, t, "Examples")
				filterDemo := func(props vfx.FilterProps, title string) {
					vfx.Filter(c, func() {
						data.Card(c, func() {
							ui.Column(c).FillWidth().Gap(t.Space(1.5)).Children(func() {
								ui.Text(c, title).Font(t.Typography.Sans).FontSize(t.Typography.BodySize).FontWeight(600).TextColor(pal.Text)
								ui.Text(c, tr(c, "12px small text · crisp & legible", "中文小字 12px · 清晰可读")).Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
							})
						}, data.CardProps{Padding: data.Float(t.Space(3))})
					}, props).FillWidth()
				}
				baseFil := func(v vfx.StylizeMode, style vfx.HalftoneStyle) vfx.FilterProps {
					return vfx.FilterProps{
						Mode:          v,
						CellSize:      1.5,
						Strength:      0.72,
						Levels:        4,
						Saturation:    0.2,
						Contrast:      1.1,
						AngleDeg:      10,
						HalftoneStyle: style,
						Jitter:        0.05,
						Seed:          7,
						DarkColor:     pal.Text,
						LightColor:    pal.Surface,
					}
				}
				host.matrixCard(c, t, "vfx-filter-matrix", `// Original / Bayer / Halftone (Lattice · Fused · Stipple)
// Mode: vfx.StylizeOriginal / vfx.StylizeBayer / vfx.StylizeHalftone`, 2, []matrixCell{
					{tr(c, "Original", "原图"), func() { filterDemo(baseFil(vfx.StylizeOriginal, vfx.HalftoneLattice), tr(c, "Original", "原图")) }},
					{"Bayer", func() { filterDemo(baseFil(vfx.StylizeBayer, vfx.HalftoneLattice), "Bayer") }},
					{tr(c, "Halftone · Lattice", "Halftone · 网点"), func() { filterDemo(baseFil(vfx.StylizeHalftone, vfx.HalftoneLattice), tr(c, "Halftone Lattice", "半调网点")) }},
					{tr(c, "Halftone · Fused", "Halftone · 融合"), func() { filterDemo(baseFil(vfx.StylizeHalftone, vfx.HalftoneFused), tr(c, "Halftone Fused", "半调融合")) }},
					{tr(c, "Halftone · Stipple", "Halftone · 星点"), func() {
						pr := baseFil(vfx.StylizeHalftone, vfx.HalftoneStipple)
						pr.Jitter = 0.82
						filterDemo(pr, tr(c, "Halftone Stipple", "半调星点"))
					}},
				})

				host.exampleCard(c, t, "fil-bayer", tr(c, "FILTER · Bayer duotone print", "FILTER · Bayer 双色印刷"), `vfx.Filter(c, fn, vfx.FilterProps{
	Mode:         vfx.StylizeBayer,
	CellSize:     1.5,
	Strength:     0.72,
	Levels:       4,
	Saturation:   0.2,
	Contrast:     1.1,
	DarkColor:    pal.Text,
	LightColor:   pal.Surface,
})`, func() {
					filterDemo(vfx.FilterProps{
						Mode:       vfx.StylizeBayer,
						CellSize:   1.5,
						Strength:   0.72,
						Levels:     4,
						Saturation: 0.2,
						Contrast:   1.1,
						DarkColor:  pal.Text,
						LightColor: pal.Surface,
					}, tr(c, "Bayer Duotone Print", "Bayer 双色印刷"))
				})

				host.exampleCard(c, t, "fil-fig7", tr(c, "FILTER · fig-7 noise-glow preset", "FILTER · fig-7 噪点辉光预设"), `vfx.Filter(c, fn, vfx.FilterProps{
	Mode:          vfx.StylizeHalftone,
	HalftoneStyle: vfx.HalftoneStipple,
	Jitter:        0.82,
	Seed:          7,
	Strength:      0.86,
	CellSize:      1.5,
	Levels:        4,
	Contrast:      1.12,
	DarkColor:     pal.Text,
	LightColor:    pal.Surface,
})`, func() {
					filterDemo(vfx.FilterProps{
						Mode:          vfx.StylizeHalftone,
						HalftoneStyle: vfx.HalftoneStipple,
						Jitter:        0.82,
						Seed:          7,
						Strength:      0.86,
						CellSize:      1.5,
						Levels:        4,
						Contrast:      1.12,
						DarkColor:     pal.Text,
						LightColor:    pal.Surface,
					}, tr(c, "fig-7 Noise Glow", "fig-7 噪点辉光"))
				})
			},
		},
	}
}
