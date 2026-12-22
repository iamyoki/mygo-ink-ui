package main

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/navigation"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

func stylizeModeName(m vfx.StylizeMode) string {
	switch m {
	case vfx.StylizeDotMatrix:
		return "vfx.StylizeDotMatrix"
	case vfx.StylizeHalftone:
		return "vfx.StylizeHalftone"
	case vfx.StylizeBayer:
		return "vfx.StylizeBayer"
	default:
		return "vfx.StylizeOriginal"
	}
}

func vfxStories() []storyModule {
	posterMode := vfx.StylizeDotMatrix
	posterCell := float32(2.0)
	posterSat := float32(0.0)
	posterCon := float32(1.45)
	posterStr := float32(1.0)

	texDens := float32(0.32)
	texSpace := float32(3.2)

	gradLvl := float32(6)

	shSpread := float32(14)
	shDens := float32(0.85)

	filMode := vfx.StylizeBayer
	filSat := float32(0.0)
	filCell := float32(1.0)

	return []storyModule{
		{
			ID:       "poster",
			Category: "VFX",
			Name:     "DotMatrix Poster",
			Pkg:      "ink/vfx",
			Summary:  "动态着色器海报效果（StylizeDotMatrix），传入任意 *ui.Bitmap 即可实时生成圆点矩阵/半调/抖动。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				bmp := getSamplePortraitBitmap()
				code := fmt.Sprintf("vfx.DrawStylizedImage(p, r, anyBitmap, vfx.StylizeOptions{\n\tMode:       %s,\n\tCellSize:   %.1f,\n\tStrength:   %.2f,\n\tSaturation: %.2f,\n\tContrast:   %.2f,\n})", stylizeModeName(posterMode), posterCell, posterStr, posterSat, posterCon)
				host.variantBlock(c, t, "poster-play", "DYNAMIC DOT MATRIX · 任意图片实时着色器", code, func() {
					bg := ui.RGB(17, 18, 18)
					fg := ui.RGB(228, 230, 228)
					ui.Box(c).Size(240, 280).Draw(func(p *ui.Painter, r ui.Rect) {
						vfx.DrawStylizedImage(p, r, bmp, vfx.StylizeOptions{
							Mode:       posterMode,
							CellSize:   posterCell,
							Strength:   posterStr,
							Levels:     6,
							Saturation: posterSat,
							Contrast:   posterCon,
							PaperColor: fg,
							InkColor:   bg,
						})
						p.Stroke(r, pal.Divider, 0, 1)
					})
				}, func() {
					ui.Row(c).FillWidth().Wrap().Gap(4).Children(func() {
						for _, m := range []struct {
							lbl string
							val vfx.StylizeMode
						}{
							{"圆点", vfx.StylizeDotMatrix},
							{"半调", vfx.StylizeHalftone},
							{"Bayer", vfx.StylizeBayer},
							{"原图", vfx.StylizeOriginal},
						} {
							if actions.Button(c.Key("pm-"+m.lbl), m.lbl, actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: posterMode == m.val}).Clicked() {
								posterMode = m.val
							}
						}
					})
					forms.Slider(c, "ps-cell", &posterCell, forms.SliderProps{Label: "CELL", Min: 1, Max: 5, ValueText: fmt.Sprintf("%.1fpx", posterCell)})
					forms.Slider(c, "ps-str", &posterStr, forms.SliderProps{Label: "STR"})
					forms.Slider(c, "ps-sat", &posterSat, forms.SliderProps{Label: "SAT", Max: 1.6})
					forms.Slider(c, "ps-con", &posterCon, forms.SliderProps{Label: "CON", Min: 0.6, Max: 1.8})
				})
			},
		},
		{
			ID:       "surface",
			Category: "VFX",
			Name:     "Surface",
			Pkg:      "ink/data",
			Summary:  "全局纸纹底纹容器（默认开启纸纹），集中控制整站背景的纸质感开关与透明度。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				grainOn := true
				grainOff := false
				statusLabel := "全局纸纹已开启（默认）"
				if !host.grainOn {
					statusLabel = "全局纸纹已关闭"
				}
				host.variantBlock(c, t, "surf-global", "SURFACE · 全局纸纹开关", "data.Surface(c, func() {\n\t// 应用主内容\n}, data.SurfaceProps{Tokens: &t})", func() {
					data.Surface(c, func() {
						ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Padding(t.Space(4)).Children(func() {
							ui.Column(c).Gap(t.Space(1)).Children(func() {
								ui.Text(c, "纸纹背景（Surface）").FontSize(14).Bold().TextColor(pal.Text)
								ui.Text(c, statusLabel).Font(t.Typography.Mono).FontSize(11).TextColor(pal.TextMuted)
							})
							forms.Switch(c.Key("surf-global-grain"), "", &host.grainOn)
						})
					}, data.SurfaceProps{Tokens: &t}).FillWidth().BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
					ui.Row(c).FillWidth().Gap(t.Space(3)).Children(func() {
						data.Surface(c, func() {
							ui.Column(c).Padding(t.Space(4)).Gap(t.Space(1)).Children(func() {
								ui.Text(c, "GRAIN · ON").Font(t.Typography.Mono).FontSize(11).Bold().TextColor(pal.Text)
								ui.Text(c, "局部强制开启纸纹底纹").FontSize(12).TextColor(pal.TextMuted)
							})
						}, data.SurfaceProps{Grain: &grainOn, Opacity: 0.08, Tokens: &t}).Grow(1).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
						data.Surface(c, func() {
							ui.Column(c).Padding(t.Space(4)).Gap(t.Space(1)).Children(func() {
								ui.Text(c, "GRAIN · OFF").Font(t.Typography.Mono).FontSize(11).Bold().TextColor(pal.Text)
								ui.Text(c, "局部关闭纸纹纯色底").FontSize(12).TextColor(pal.TextMuted)
							})
						}, data.SurfaceProps{Grain: &grainOff, Tokens: &t}).Grow(1).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
					})
				}, func() {
					controlRow(c, t, "全局纸纹", func() { forms.Switch(c.Key("surf-ctl-grain"), "", &host.grainOn) })
				})
			},
		},
		{
			ID:       "vfx-texture",
			Category: "VFX",
			Name:     "Texture",
			Pkg:      "ink/vfx",
			Summary:  "程序化纹理原语容器（Halftone / Fused / Risograph / DotField / PaperGrain）。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				code := fmt.Sprintf("vfx.Texture(c, fn, vfx.TextureProps{\n\tVariant: vfx.TextureHalftone,\n\tColor:   pal.Text,\n\tDensity: %.2f,\n\tSpacing: %.1f,\n})", texDens, texSpace)
				host.variantBlock(c, t, "vfx-tex", "TEXTURE · 程序化网点与底纹", code, func() {
					ui.Row(c).FillWidth().Gap(t.Space(3)).Children(func() {
						texCard := func(label string, p vfx.TextureProps) {
							ui.Column(c).Grow(1).Gap(t.Space(1.5)).Children(func() {
								vfx.Texture(c, nil, p).FillWidth().Height(88).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
								ui.Text(c, label).Font(t.Typography.Mono).FontSize(11).TextColor(pal.TextMuted)
							})
						}
						texCard("Halftone", vfx.TextureProps{Variant: vfx.TextureHalftone, Color: pal.Text, Density: texDens, Spacing: texSpace, Background: pal.Surface})
						texCard("Fused", vfx.TextureProps{Variant: vfx.TextureFused, Color: pal.Text, Density: texDens + 0.18, Spacing: texSpace, Background: pal.Surface})
						texCard("Risograph", vfx.TextureProps{Variant: vfx.TextureRisograph, Color: pal.Accent, GrainAmount: 0.045})
						texCard("DotField", vfx.TextureProps{Variant: vfx.TextureDotField, Color: pal.Text, CellSize: 1.5, Seed: 7, Background: pal.Surface})
					})
				}, func() {
					controlRow(c, t, "密度", func() {
						forms.Slider(c.Key("vfx-tex-d"), "", &texDens, forms.SliderProps{Min: 0.08, Max: 0.72}).Width(140)
					})
					controlRow(c, t, "间距", func() {
						forms.Slider(c.Key("vfx-tex-s"), "", &texSpace, forms.SliderProps{Min: 2.0, Max: 6.0}).Width(140)
					})
				})
			},
		},
		{
			ID:       "vfx-gradient",
			Category: "VFX",
			Name:     "Gradient",
			Pkg:      "ink/vfx",
			Summary:  "Bayer 4×4 有序抖动渐变原语（LinearRight / LinearDown / Diagonal / Radial）。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				code := fmt.Sprintf("vfx.Gradient(c, fn, vfx.GradientProps{\n\tMode:   vfx.GradientLinearRight,\n\tColorA: pal.Surface,\n\tColorB: pal.Accent,\n\tLevels: %.0f,\n})", gradLvl)
				host.variantBlock(c, t, "vfx-grad", "GRADIENT · BAYER 4×4 有序抖动渐变", code, func() {
					ui.Row(c).FillWidth().Gap(t.Space(3)).Children(func() {
						gradCard := func(label string, mode vfx.GradientMode, colA, colB ui.Color) {
							ui.Column(c).Grow(1).Gap(t.Space(1.5)).Children(func() {
								vfx.Gradient(c, nil, vfx.GradientProps{Mode: mode, ColorA: colA, ColorB: colB, CellSize: 1.5, Levels: gradLvl}).FillWidth().Height(88).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
								ui.Text(c, label).Font(t.Typography.Mono).FontSize(11).TextColor(pal.TextMuted)
							})
						}
						gradCard("LinearRight", vfx.GradientLinearRight, pal.Surface, pal.Accent)
						gradCard("LinearDown", vfx.GradientLinearDown, pal.Surface, pal.Text)
						gradCard("Diagonal", vfx.GradientLinearDiagonal, pal.Accent, pal.Background)
						gradCard("Radial", vfx.GradientRadial, pal.Accent, pal.Surface)
					})
				}, func() {
					controlRow(c, t, "色阶", func() {
						forms.Slider(c.Key("vfx-gr-l"), "", &gradLvl, forms.SliderProps{Min: 2, Max: 12}).Width(140)
					})
				})
			},
		},
		{
			ID:       "vfx-shadow",
			Category: "VFX",
			Name:     "Shadow",
			Pkg:      "ink/vfx",
			Summary:  "单遍 Shadow → Fill → Stroke 阴影容器（ShadowBloom / CrispBayer / Solid）。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				code := fmt.Sprintf("vfx.Shadow(c, fn, vfx.ShadowProps{\n\tVariant:     vfx.ShadowBloom,\n\tOffsetY:     6,\n\tSpread:      %.0f,\n\tDensity:     %.2f,\n\tColor:       pal.ShadowSM,\n\tFill:        pal.Surface,\n\tBorderColor: pal.Border,\n\tBorderWidth: 1.5,\n})", shSpread, shDens)
				host.variantBlock(c, t, "vfx-sh", "SHADOW · 单遍阴影容器", code, func() {
					ui.Row(c).FillWidth().Gap(t.Space(5)).Padding(t.Space(2), t.Space(2), t.Space(5), t.Space(2)).Children(func() {
						shCard := func(title, sub string, variant vfx.ShadowVariant, ox, oy float32) {
							vfx.Shadow(c, func() {
								ui.Column(c).Padding(t.Space(4)).Gap(t.Space(1)).Children(func() {
									ui.Text(c, title).Font(t.Typography.Mono).FontSize(12).Bold().TextColor(pal.Text)
									ui.Text(c, sub).FontSize(11).TextColor(pal.TextMuted)
								})
							}, vfx.ShadowProps{
								Variant:     variant,
								OffsetX:     ox,
								OffsetY:     oy,
								Spread:      shSpread,
								Density:     shDens,
								Color:       pal.ShadowSM,
								Fill:        pal.Surface,
								BorderColor: pal.Border,
								BorderWidth: t.Metrics.BorderDefault,
							}).Grow(1)
						}
						shCard("ShadowBloom", "IGN 渐隐柔边（默认）", vfx.ShadowBloom, 0, 6)
						shCard("CrispBayer", "均匀有序点阵硬影", vfx.ShadowCrispBayer, 5, 5)
						shCard("ShadowSolid", "经典平涂实心硬影", vfx.ShadowSolid, 5, 5)
					})
				}, func() {
					controlRow(c, t, "扩散", func() {
						forms.Slider(c.Key("vfx-sh-sp"), "", &shSpread, forms.SliderProps{Min: 4, Max: 28}).Width(140)
					})
					controlRow(c, t, "密度", func() {
						forms.Slider(c.Key("vfx-sh-d"), "", &shDens, forms.SliderProps{Min: 0.2, Max: 1.0}).Width(140)
					})
				})
			},
		},
		{
			ID:       "vfx-filter",
			Category: "VFX",
			Name:     "Filter",
			Pkg:      "ink/vfx",
			Summary:  "基于 MyGo 原生 shader.LayerEffect 的子树后处理滤镜容器。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				modeIdx := int(filMode)
				desat := filSat <= 0.01
				code := fmt.Sprintf("vfx.Filter(c, fn, vfx.FilterProps{\n\tMode:       %s,\n\tCellSize:   %.1f,\n\tStrength:   0.78,\n\tLevels:     4,\n\tSaturation: %.2f,\n\tDesaturate: %v,\n\tContrast:   1.18,\n\tDarkColor:  pal.Text,\n\tLightColor: pal.Surface,\n})", stylizeModeName(filMode), filCell, filSat, desat)
				host.variantBlock(c, t, "vfx-fil", "FILTER · 子树后处理滤镜", code, func() {
					vfx.Filter(c, func() {
						data.Card(c, func() {
							ui.Row(c).FillWidth().Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
								vfx.Gradient(c, nil, vfx.GradientProps{Mode: vfx.GradientLinearRight, ColorA: pal.Accent, ColorB: pal.Surface, Levels: 16}).Size(120, 44).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
								ui.Column(c).Grow(1).Gap(t.Space(1)).Children(func() {
									ui.Text(c, "实时后处理子树").FontSize(14).Bold().TextColor(pal.Text)
									ui.Text(c, "包裹任意卡片、按钮、渐变与文字，统一转换为墨水屏/网点质感。").FontSize(12).TextColor(pal.TextMuted)
								})
								actions.Button(c.Key("vfx-fil-btn"), "操作", actions.ButtonProps{Variant: actions.Primary})
							})
						}, data.CardProps{IndexLabel: "FILTERED SUBTREE"})
					}, vfx.FilterProps{
						Mode:       filMode,
						CellSize:   filCell,
						Strength:   0.78,
						Levels:     4,
						Saturation: filSat,
						Desaturate: desat,
						Contrast:   1.18,
						DarkColor:  pal.Text,
						LightColor: pal.Surface,
					}).FillWidth()
				}, func() {
					controlRow(c, t, "模式", func() {
						if navigation.Segmented(c.Key("vfx-fil-mode"), &modeIdx, []string{"原图", "Bayer", "半调", "圆点"}).Changed() {
							filMode = vfx.StylizeMode(modeIdx)
						}
					})
					controlRow(c, t, "饱和度", func() {
						forms.Slider(c.Key("vfx-fil-sat"), "", &filSat, forms.SliderProps{Min: 0, Max: 1.5}).Width(140)
					})
					controlRow(c, t, "像素", func() {
						forms.Slider(c.Key("vfx-fil-cell"), "", &filCell, forms.SliderProps{Min: 1.0, Max: 3.5}).Width(140)
					})
				})
			},
		},
	}
}
