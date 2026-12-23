package main

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"

	"github.com/egoist/mygo/ui"
)

func (a *storybookApp) designSystemView(c *ui.Context, t theme.Tokens) {
	pal := t.Palette

	ui.Column(c).FillWidth().Gap(t.Space(6)).Selectable().Children(func() {
		// Header / hero statement synced with DESIGN.md v2.0.
		ui.Column(c).FillWidth().Gap(t.Space(2.5)).Children(func() {
			ui.Row(c).FillWidth().Gap(t.Space(3)).AlignItems(ui.Center).Wrap().Children(func() {
				ui.Text(c, tr(c, "Design System", "设计系统")).
					Font(t.Typography.Sans).
					FontSize(t.Typography.DisplaySize).
					FontWeight(700).
					LetterSpacing(-0.3).
					TextColor(pal.Text)
				data.Badge(c, "DESIGN.MD v2.0", data.BadgeProps{Variant: data.BadgeInverse, Tokens: &t})
			})
			ui.Text(c, "Sharp Print Brutalism × Restrained E-Ink").
				Font(t.Typography.Serif).
				FontSize(t.Typography.TitleSize).
				Bold().
				LineHeight(1.25).
				TextColor(pal.Text)
			ui.Text(c, tr(c,
				"Synced with DESIGN.md v2.0 — documenting dual-polarity color tokens, flat + three-tier vertical overlay-only elevation, typography scale, 1.5px VFX primitives, and refused anti-patterns.",
				"与仓库 DESIGN.md v2.0 同步，记录所有已锁定的双模式色彩 Token、扁平 + 三档垂直浮层投影、排印规范、1.5px 视效原语与组件红线。",
			)).
				Font(t.Typography.Sans).
				FontSize(t.Typography.BodySize).
				LineHeight(1.55).
				TextColor(pal.TextMuted)
		})

		data.Divider(c, data.DividerProps{Tokens: &t})

		// Section 1: Palette & WCAG contrast matrix.
		designSystemPalette(c, t)

		// Section 2: Flat + three-tier overlay-only elevation ladder.
		designSystemElevation(c, t)

		// Section 3: Typography scale + halftone/grain showcase with in-page grain toggle.
		a.designSystemTypeAndVFX(c, t)

		// Section 4: Refused anti-patterns.
		designSystemAntiPatterns(c, t)

		data.Divider(c, data.DividerProps{
			Label:  "SYNCED WITH DESIGN.MD v2.0 · GITHUB.COM/IAMYOKI/MYGO-INK-UI",
			Tokens: &t,
		})
	})
}

func designSystemPalette(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	swatches := []struct {
		name string
		bg   ui.Color
		fg   ui.Color
	}{
		{"Background", pal.Background, pal.Text},
		{"Surface", pal.Surface, pal.Text},
		{"SurfaceSunken", pal.SurfaceSunken, pal.Text},
		{"Control (Dark Lift)", pal.Control, pal.Text},
		{"Border (Ink)", pal.Border, pal.BorderOnInk},
		{"Accent (Cobalt)", pal.Accent, pal.AccentText},
		{"Stamp (Coral)", pal.Stamp, pal.StampText},
		{"Success (Pine)", pal.Success, pal.SuccessText},
		{"Warning (Ochre)", pal.Warning, pal.WarningText},
		{"Danger (Crimson)", pal.Danger, pal.DangerText},
		{"Inverse", pal.Inverse, pal.InverseText},
		{"Divider", pal.Divider, pal.Text},
	}

	ui.Column(c).FillWidth().Gap(t.Space(3)).Children(func() {
		ui.Text(c, tr(c, "Color Token Matrix", "色彩 Token 矩阵")).
			Font(t.Typography.Serif).
			FontSize(t.Typography.TitleSize).
			Bold().
			TextColor(pal.Text)
		ui.Text(c, tr(c,
			"Every component must read exclusively from theme.Palette — zero hardcoded ui.Hex / ui.RGB / ui.RGBA.",
			"所有组件必须仅读取 theme.Palette，严禁硬编码 ui.Hex / ui.RGB / ui.RGBA。",
		)).
			Font(t.Typography.Sans).
			FontSize(t.Typography.BodySize).
			TextColor(pal.TextMuted)

		ui.Grid(c).FillWidth().Columns(4).Gap(t.Space(3)).Children(func() {
			for _, sw := range swatches {
				ratio := theme.ContrastRatio(sw.fg, sw.bg)
				bg := sw.bg
				fg := sw.fg
				name := sw.name
				data.Card(c, func() {
					ui.Row(c).
						FillWidth().
						Height(48).
						Padding(0, t.Space(3)).
						AlignItems(ui.Center).
						Justify(ui.SpaceBetween).
						BorderWidth(0, 0, t.Metrics.BorderThin, 0).
						BorderColor(pal.Divider).
						Background(bg).
						Children(func() {
							ui.Text(c, fmt.Sprintf("#%02X%02X%02X", bg.R, bg.G, bg.B)).
								Font(t.Typography.Mono).
								FontSize(t.Typography.CaptionSize).
								FontWeight(600).
								TextColor(fg)
							ui.Text(c, fmt.Sprintf("%.1f:1", ratio)).
								Font(t.Typography.Mono).
								FontSize(t.Typography.CaptionSize).
								FontFeatures("tnum").
								TextColor(fg)
						})
					ui.Row(c).FillWidth().Padding(t.Space(2), t.Space(3)).Children(func() {
						ui.Text(c, name).
							Font(t.Typography.Sans).
							FontSize(t.Typography.CaptionSize).
							TextColor(pal.Text)
					})
				}, data.CardProps{
					Variant: data.CardFlat,
					Padding: data.Float(0),
					Gap:     data.Float(0),
					Tokens:  &t,
				})
			}
		})
	})
}

func designSystemElevation(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	levels := []struct {
		ev    theme.Elevation
		title string
		spec  string
		use   string
	}{
		{
			ev:    theme.ElevationNone,
			title: tr(c, "None · Flat", "none · 扁平"),
			spec:  "0px",
			use:   tr(c, "Cards / Buttons / Inputs", "卡片 / 按钮 / 输入框"),
		},
		{
			ev:    theme.ElevationSM,
			title: tr(c, "SM · Subtle", "SM · 轻浮"),
			spec:  "y+3 · spr 7",
			use:   "Tooltip / Popover",
		},
		{
			ev:    theme.ElevationMD,
			title: tr(c, "MD · Medium", "MD · 中浮"),
			spec:  "y+6 · spr 14",
			use:   tr(c, "Toast / Notification", "Toast / 通知"),
		},
		{
			ev:    theme.ElevationLG,
			title: tr(c, "LG · High", "LG · 高浮"),
			spec:  "y+10 · spr 24",
			use:   "Modal / Drawer",
		},
	}

	ui.Column(c).FillWidth().Gap(t.Space(3)).Children(func() {
		ui.Text(c, tr(c, "Flat + Three-Tier Elevation Ladder", "扁平 + 三档浮层投影阶梯")).
			Font(t.Typography.Serif).
			FontSize(t.Typography.TitleSize).
			Bold().
			TextColor(pal.Text)
		ui.Text(c, tr(c,
			"v2.0 flat paper-stack hierarchy: cards, buttons, and inputs carry zero shadow; only overlays cast vertical downward (dx=0) 0.85px IGN bloom shadows.",
			"v2.0 扁平纸张堆叠原则：卡片/按钮/输入框均无投影；仅浮层使用垂直向下 (dx=0) 3 档 0.85px IGN 渐隐投影。",
		)).
			Font(t.Typography.Sans).
			FontSize(t.Typography.BodySize).
			TextColor(pal.TextMuted)

		ui.Row(c).FillWidth().Gap(t.Space(5)).Children(func() {
			for _, lv := range levels {
				l := lv
				ui.Column(c).
					Grow(1).
					Height(108).
					Margin(0, t.Space(3), t.Space(6), 0).
					Center().
					Gap(t.Space(1)).
					Draw(func(p *ui.Painter, r ui.Rect) {
						chrome.PaintFloating(p, r, t, chrome.FloatingOptions{
							Elevation: l.ev,
						})
					}).
					Children(func() {
						ui.Text(c, l.title).
							Font(t.Typography.Sans).
							FontWeight(600).
							FontSize(t.Typography.BodySize).
							TextColor(pal.Text)
						ui.Text(c, l.spec).
							Font(t.Typography.Mono).
							FontSize(t.Typography.CaptionSize).
							FontFeatures("tnum").
							TextColor(pal.TextMuted)
						ui.Text(c, l.use).
							Font(t.Typography.Sans).
							FontSize(t.Typography.CaptionSize).
							TextColor(pal.TextMuted)
					})
			}
		})
	})
}

func (a *storybookApp) designSystemTypeAndVFX(c *ui.Context, t theme.Tokens) {
	pal := t.Palette

	ui.Grid(c).FillWidth().Columns(2).Gap(t.Space(5)).Children(func() {
		data.Card(c, func() {
			ui.Text(c, tr(c, "Display 28 · Editorial serif heading", "Display 28 · 现代编辑衬线标题")).
				Font(t.Typography.Serif).
				FontSize(t.Typography.DisplaySize).
				Bold().
				TextColor(pal.Text)
			ui.Text(c, tr(c, "Title 20 · Page section heading", "Title 20 · 页面级章节标题")).
				Font(t.Typography.Serif).
				FontSize(t.Typography.TitleSize).
				Bold().
				TextColor(pal.Text)
			ui.Text(c, tr(c, "Section 16 · Block and dialog heading", "Section 16 · 区块与弹窗标题")).
				Font(t.Typography.Sans).
				FontSize(t.Typography.SectionSize).
				FontWeight(600).
				TextColor(pal.Text)
			ui.Text(c, tr(c,
				"Body 14 · Comfortable prose for long reading (LineHeight 1.55).",
				"Body 14 · 适合长时阅读的中英文混排正文（LineHeight 1.55）。",
			)).
				Font(t.Typography.Sans).
				FontSize(t.Typography.BodySize).
				LineHeight(1.55).
				TextColor(pal.Text)
			ui.Text(c, "MONO 12 · 2026-12-21 · 128.50 KB · 04/12").
				Font(t.Typography.Mono).
				FontSize(t.Typography.CaptionSize).
				FontFeatures("tnum").
				TextColor(pal.TextMuted)
		}, data.CardProps{
			Variant:    data.CardFlat,
			IndexLabel: "TYPOGRAPHY SCALE",
			Tokens:     &t,
		}).FillHeight()

		data.Card(c, func() {
			ui.Column(c).FillWidth().Gap(t.Space(2)).Children(func() {
				ui.Text(c, fmt.Sprintf(
					tr(c,
						"Current paper grain: %.1f%% (Light default 6.8%% / Dark default 4.2%%)",
						"当前全局纸纹：%.1f%%（亮色默认 6.8%% / 暗色默认 4.2%%）",
					),
					t.GrainOpacity*100,
				)).
					Font(t.Typography.Sans).
					FontSize(t.Typography.CaptionSize).
					TextColor(pal.TextMuted)
				forms.Switch(
					c.Key("ds-grain"),
					tr(c, "Paper grain", "全局纸纹"),
					&a.grainOn,
					forms.CheckProps{Tokens: &t},
				)
			})
			ui.Row(c).FillWidth().Gap(t.Space(2)).Children(func() {
				for _, d := range []float32{0.12, 0.25, 0.44, 0.56, 0.78} {
					dd := d
					ui.Column(c).Grow(1).Gap(4).AlignItems(ui.Center).Children(func() {
						ui.Box(c).FillWidth().Height(52).Draw(func(p *ui.Painter, r ui.Rect) {
							p.Fill(r, pal.SurfaceSunken, 0)
							vfx.DrawHalftone(p, r, vfx.HalftoneOptions{
								Spacing: 2.8,
								Density: dd,
								Color:   pal.Text,
								Mode:    vfx.HalftoneUniform,
							})
							p.Stroke(r, pal.Divider, 0, 1)
						})
						ui.Text(c, fmt.Sprintf("%d%%", int(dd*100))).
							Font(t.Typography.Mono).
							FontSize(t.Typography.CaptionSize).
							FontFeatures("tnum").
							TextColor(pal.TextMuted)
					})
				}
			})
			ui.Text(c, tr(c,
				"Disabled state (desaturated neutral gray, no hatch):",
				"禁用态（安静去饱和灰化，无斜纹）：",
			)).
				Font(t.Typography.Sans).
				FontSize(t.Typography.CaptionSize).
				TextColor(pal.TextMuted)
			ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
				actions.Button(c.Key("ds-dis-pri"), tr(c, "Primary", "主要按钮"), actions.ButtonProps{
					Variant:  actions.Primary,
					Disabled: true,
					Tokens:   &t,
				})
				actions.Button(c.Key("ds-dis-sec"), tr(c, "Secondary", "次要按钮"), actions.ButtonProps{
					Variant:  actions.Secondary,
					Disabled: true,
					Tokens:   &t,
				})
			})
		}, data.CardProps{
			Variant:    data.CardFlat,
			IndexLabel: "HALFTONE & GRAIN",
			Tokens:     &t,
		}).FillHeight()
	})
}

func designSystemAntiPatterns(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	rules := []string{
		tr(c, "• No rounded corners (radius > 0), blurred drop shadows, or neon glows.", "• 禁止任何圆角（radius > 0）、模糊投影或霓虹外发光。"),
		tr(c, "• No hardcoded colors in component source (read exclusively from theme.Tokens).", "• 禁止在组件源码内硬编码颜色（必须读取 theme.Tokens）。"),
		tr(c, "• No glaring white outer borders or white shadows in dark mode.", "• 禁止暗色模式下使用刺眼纯白外边框或白色投影。"),
		tr(c, "• No nested outlined boxes for list selection (use a borderless lifted paper plate).", "• 禁止用多层嵌套描边表达列表选中态（使用无边框上浮纸面）。"),
		tr(c, "• No emoji or Unicode glyph substitutes for uniform geometric vector icons.", "• 禁止使用 Emoji 或 Unicode 符号替代统一笔触的几何矢量图标。"),
		tr(c, "• No 100ms screen-flash transitions or bouncy spring animations.", "• 禁止 100ms 全屏闪屏过渡或果冻弹性动画。"),
	}

	data.Card(c, func() {
		for _, line := range rules {
			ui.Text(c, line).
				Font(t.Typography.Sans).
				FontSize(t.Typography.BodySize).
				TextColor(pal.Text)
		}
	}, data.CardProps{
		Variant:    data.CardSunken,
		IndexLabel: "ANTI-PATTERNS (REFUSED)",
		Tokens:     &t,
	})
}
