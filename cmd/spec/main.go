// Command spec opens the visual Design System Specification long-page synced with DESIGN.md v2.0.
//
//	go run ./cmd/spec
package main

import (
	"fmt"
	"log"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type specApp struct {
	dark    bool
	grainOn bool
}

func (a *specApp) tokens() theme.Tokens {
	t := theme.LightPaper()
	if a.dark {
		t = theme.DarkCarbon()
	}
	if !a.grainOn {
		t = t.WithGrainOpacity(0)
	}
	return t
}

func (a *specApp) view(c *ui.Context) {
	t := a.tokens()
	theme.Apply(c, t)
	pal := t.Palette

	root := ui.Column(c).Fill().Background(pal.Background)
	grainOp := t.GrainOpacity
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		vfx.DrawPaperGrain(p, r, pal.Dark, grainOp)
	})

	root.Children(func() {
		// Top pinned specification bar.
		ruleCol := pal.Border
		if pal.Dark {
			ruleCol = pal.BorderSubtle
		}
		ui.Row(c).FillWidth().Padding(t.Space(2.5), t.Space(6)).AlignItems(ui.Center).Justify(ui.SpaceBetween).
			Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, pal.Surface, 0)
				p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, t.Metrics.BorderThin, ruleCol)
			}).
			Children(func() {
				ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "mygo-ink Design System Spec").Font(t.Typography.Serif).FontSize(t.Typography.TitleSize).Bold().TextColor(pal.Text)
					data.Badge(c, "DESIGN.MD v2.0", data.BadgeProps{Variant: data.BadgeInverse})
				})
				ui.Row(c).Gap(t.Space(2.5)).AlignItems(ui.Center).Children(func() {
					if actions.Button(c.Key("sp-grain"), map[bool]string{true: "纸纹开", false: "纸纹关"}[a.grainOn], actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: a.grainOn}).Clicked() {
						a.grainOn = !a.grainOn
					}
					if actions.Button(c.Key("sp-theme"), map[bool]string{true: "亮色", false: "暗色"}[a.dark], actions.ButtonProps{Variant: actions.Primary, Compact: true, Icon: map[bool]*ui.SVG{true: lucide.Sun(), false: lucide.Moon()}[a.dark]}).Clicked() {
						a.dark = !a.dark
					}
				})
			})

		ui.Scroll(c).Grow(1).FillWidth().Children(func() {
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
				ui.Column(c).Grow(1).MaxWidth(1040).Padding(t.Space(7), t.Space(6), t.Space(10), t.Space(6)).Gap(t.Space(7)).Selectable().Children(func() {
					// Hero statement.
					ui.Column(c).Gap(t.Space(2.5)).Children(func() {
						ui.Text(c, "Sharp Print Brutalism × Restrained E-Ink").
							Font(t.Typography.Serif).FontSize(t.Typography.DisplaySize).Bold().LineHeight(1.2).TextColor(pal.Text)
						ui.Text(c, "本长页与仓库 DESIGN.md v2.0 同步，记录所有已锁定的双模式色彩 Token、扁平 + 三档垂直浮层投影、排印规范、1.5px 视效原语与组件红线。").
							Font(t.Typography.Sans).FontSize(t.Typography.BodySize).LineHeight(1.55).TextColor(pal.TextMuted)
					})

					data.Divider(c)

					// Section 1: Palette & WCAG contrast matrix.
					ui.Column(c).FillWidth().Gap(t.Space(3)).Children(func() {
						ui.Text(c, "色彩 Token 矩阵").Font(t.Typography.Serif).FontSize(t.Typography.TitleSize).Bold().TextColor(pal.Text)
						ui.Text(c, "所有组件必须仅读取 theme.Palette，严禁硬编码 ui.Hex / ui.RGB / ui.RGBA。").FontSize(t.Typography.BodySize).TextColor(pal.TextMuted)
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
						for i := 0; i < len(swatches); i += 4 {
							ui.Row(c).FillWidth().Gap(t.Space(3)).Children(func() {
								for _, sw := range swatches[i:min(i+4, len(swatches))] {
									ratio := theme.ContrastRatio(sw.fg, sw.bg)
									ui.Column(c).Grow(1).Draw(func(p *ui.Painter, r ui.Rect) {
										p.Fill(r, pal.Surface, 0)
										strokeCol := pal.Border
										if pal.Dark {
											strokeCol = pal.BorderSubtle
										}
										p.Stroke(r, strokeCol, 0, 1)
									}).Children(func() {
										ui.Row(c).FillWidth().Height(48).Padding(0, 10).AlignItems(ui.Center).Justify(ui.SpaceBetween).
											Draw(func(p *ui.Painter, r ui.Rect) {
												p.Fill(r, sw.bg, 0)
												p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, pal.Divider)
											}).Children(func() {
											ui.Text(c, fmt.Sprintf("#%02X%02X%02X", sw.bg.R, sw.bg.G, sw.bg.B)).
												Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).FontWeight(600).TextColor(sw.fg)
											ui.Text(c, fmt.Sprintf("%.1f:1", ratio)).
												Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).FontFeatures("tnum").TextColor(sw.fg)
										})
										ui.Row(c).FillWidth().Padding(6, 10).Children(func() {
											ui.Text(c, sw.name).Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).TextColor(pal.Text)
										})
									})
								}
							})
						}
					})

					// Section 2: 3-tier overlay-only shadow ladder.
					ui.Column(c).FillWidth().Gap(t.Space(3)).Children(func() {
						ui.Text(c, "扁平 + 三档浮层投影阶梯").Font(t.Typography.Serif).FontSize(t.Typography.TitleSize).Bold().TextColor(pal.Text)
						ui.Text(c, "v2.0 扁平纸张堆叠原则：卡片/按钮/输入框均无投影；仅浮层使用垂直向下 (dx=0) 3 档 0.85px IGN 渐隐投影。").FontSize(t.Typography.BodySize).TextColor(pal.TextMuted)
						ui.Row(c).FillWidth().Gap(t.Space(5)).Children(func() {
							levels := []struct {
								ev    theme.Elevation
								title string
								spec  string
								use   string
							}{
								{theme.ElevationNone, "none · 扁平", "0px", "卡片 / 按钮 / 输入框"},
								{theme.ElevationSM, "sm · 轻浮", "y+3 · spr 7", "Tooltip / Popover"},
								{theme.ElevationMD, "md · 中浮", "y+6 · spr 14", "Toast / 通知"},
								{theme.ElevationLG, "lg · 高浮", "y+10 · spr 24", "Modal / Drawer"},
							}
							for _, lv := range levels {
								l := lv
								ui.Column(c).Grow(1).Height(108).Margin(0, 10, 26, 0).Center().Gap(4).Draw(func(p *ui.Painter, r ui.Rect) {
									chrome.PaintFloating(p, r, t, chrome.FloatingOptions{
										Elevation: l.ev,
									})
								}).Children(func() {
									ui.Text(c, l.title).Font(t.Typography.Sans).FontWeight(600).FontSize(t.Typography.BodySize).TextColor(pal.Text)
									ui.Text(c, l.spec).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).FontFeatures("tnum").TextColor(pal.TextMuted)
									ui.Text(c, l.use).Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
								})
							}
						})
					})

					// Section 3: Typography & Halftone screen.
					ui.Row(c).FillWidth().Gap(t.Space(5)).AlignItems(ui.Stretch).Children(func() {
						data.Card(c, func() {
							ui.Text(c, "Display 28 · 现代编辑衬线标题").Font(t.Typography.Serif).FontSize(t.Typography.DisplaySize).Bold().TextColor(pal.Text)
							ui.Text(c, "Title 20 · 页面级章节标题").Font(t.Typography.Serif).FontSize(t.Typography.TitleSize).Bold().TextColor(pal.Text)
							ui.Text(c, "Section 16 · 区块与弹窗标题").Font(t.Typography.Sans).FontSize(t.Typography.SectionSize).FontWeight(600).TextColor(pal.Text)
							ui.Text(c, "Body 14 · 适合长时阅读的中英文混排正文（LineHeight 1.55）。").Font(t.Typography.Sans).FontSize(t.Typography.BodySize).LineHeight(1.55).TextColor(pal.Text)
							ui.Text(c, "MONO 12 · 2026-12-21 · 128.50 KB · 04/12").Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).FontFeatures("tnum").TextColor(pal.TextMuted)
						}, data.CardProps{Variant: data.CardFlat, IndexLabel: "TYPOGRAPHY SCALE"}).Grow(1)

						data.Card(c, func() {
							ui.Text(c, fmt.Sprintf("当前全局纸纹：%.1f%%（亮色默认 6.8%% / 暗色默认 4.2%%）", t.GrainOpacity*100)).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
							ui.Row(c).FillWidth().Gap(t.Space(2)).Children(func() {
								for _, d := range []float32{0.12, 0.25, 0.44, 0.56, 0.78} {
									dd := d
									ui.Column(c).Grow(1).Gap(4).AlignItems(ui.Center).Children(func() {
										ui.Box(c).FillWidth().Height(52).Draw(func(p *ui.Painter, r ui.Rect) {
											p.Fill(r, pal.SurfaceSunken, 0)
											vfx.DrawHalftone(p, r, vfx.HalftoneOptions{Spacing: 2.8, Density: dd, Color: pal.Border, Mode: vfx.HalftoneUniform})
											p.Stroke(r, pal.Divider, 0, 1)
										})
										ui.Text(c, fmt.Sprintf("%d%%", int(dd*100))).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).FontFeatures("tnum").TextColor(pal.TextMuted)
									})
								}
							})
							ui.Text(c, "禁用态（安静去饱和灰化，无斜纹）：").FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
							ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
								actions.Button(c.Key("sp-dis-pri"), "主要按钮", actions.ButtonProps{Variant: actions.Primary, Disabled: true})
								actions.Button(c.Key("sp-dis-sec"), "次要按钮", actions.ButtonProps{Variant: actions.Secondary, Disabled: true})
							})
						}, data.CardProps{Variant: data.CardFlat, IndexLabel: "HALFTONE & GRAIN"}).Grow(1)
					})

					// Section 4: Refused anti-patterns.
					data.Card(c, func() {
						rules := []string{
							"• 禁止任何圆角（radius > 0）、模糊投影或霓虹外发光。",
							"• 禁止在组件源码内硬编码颜色（必须读取 theme.Tokens）。",
							"• 禁止暗色模式下使用刺眼纯白外边框或白色投影。",
							"• 禁止用多层嵌套描边表达列表选中态（使用无边框上浮纸面）。",
							"• 禁止使用 Emoji 或 Unicode 符号替代统一笔触的几何矢量图标。",
							"• 禁止 100ms 全屏闪屏过渡或果冻弹性动画。",
						}
						for _, line := range rules {
							ui.Text(c, line).Font(t.Typography.Sans).FontSize(t.Typography.BodySize).TextColor(pal.Text)
						}
					}, data.CardProps{Variant: data.CardSunken, IndexLabel: "ANTI-PATTERNS (REFUSED)"})

					data.Divider(c, data.DividerProps{Label: "SYNCED WITH DESIGN.MD v2.0 · GITHUB.COM/IAMYOKI/MYGO-INK-UI"})
				})
			})
		})
	})
}

func main() {
	app := &specApp{grainOn: true}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "mygo-ink — Design System Spec v2.0",
			Width:     1180,
			Height:    840,
			MinWidth:  920,
			MinHeight: 620,
			Content:   ui.View(app.view),
			Page:      mygo.PageOptions{DevTools: mygo.DevToolsEnabled},
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
