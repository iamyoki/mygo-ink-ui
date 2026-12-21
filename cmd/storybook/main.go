// Command storybook is the interactive v2.0 component workbench for mygo-ink.
// Features a flat sidebar, unified 1px header rule, top all-variant matrix,
// per-variant live Controls blocks, and syntax-highlighted copyable Go snippets.
//
//	mygo dev
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/feedback"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/navigation"
	"github.com/iamyoki/mygo-ink-ui/ink/overlay"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type story struct {
	id       string
	category string
	name     string
	pkg      string
	summary  string
}

var stories = []story{
	{"button", "ACTIONS", "Button", "ink/actions", "0px 直角扁平按钮（链式 Builder API），按压时整体垂直微沉 0.5px。暗色下 Secondary 自动抬升至 Control 色阶。"},
	{"iconbutton", "ACTIONS", "IconButton", "ink/actions", "紧凑正方形纯图标按钮，内置无障碍 Label 支持；与文本按钮共享同一套语义变体与灰化 Disabled 规范。"},
	{"input", "FORMS", "Input", "ink/forms", "凹槽纸面输入框，支持搜索图标、等宽前缀、清空按钮与钴蓝双线聚焦框。"},
	{"controls", "FORMS", "Checkbox & Toggle", "ink/forms", "扁平方形印章复选框与半调轨道机械开关，禁用态统一叠加 45° 斜线。"},
	{"slider", "FORMS", "Slider", "ink/forms", "克制的 4px 纯实色滑块与 0px 方块滑柄（与进度条视觉语义彻底拆离）。"},
	{"card", "DATA", "Card", "ink/data", "扁平纸张堆叠容器（Elevated / Flat / Sunken / Accent），页眉半调带严格内缩。"},
	{"badge", "DATA", "Badge & Stamp", "ink/data", "等宽标签、反相芯片、双线校样印章与语义状态签。"},
	{"progress", "DATA", "Progress & Scan", "ink/data", "主题色实填 + 纯垂直 1.5px Bayer 4×4 有序抖动扫描光条，支持可选精密刻度尺。"},
	{"banner", "DATA", "DisplayBanner", "ink/data", "无边框无投影的融合网点装饰板，带光学轮廓文字防淹没；仅右侧操作芯片可交互。"},
	{"divider", "DATA", "Divider", "ink/data", "实线、虚线与纸票打孔分割线，支持居中索引文字。"},
	{"tabs", "NAVIGATION", "Tabs", "ink/navigation", "索引卡页签组，共享连续基线，选中态无多余外阴影。"},
	{"modal", "OVERLAY", "Modal", "ink/overlay", "居中模态对话框，使用浮层最高档 ElevationLG（y+10, spr 24），支持 Esc 与遮罩点击关闭。"},
	{"drawer", "OVERLAY", "Drawer", "ink/overlay", "贴边抽屉浮层（支持左右），使用 ElevationLG 垂直 IGN 渐隐阴影。"},
	{"tooltip", "OVERLAY", "Tooltip", "ink/overlay", "高对比反相提示签（ElevationSM 浮层阴影）。"},
	{"alert", "FEEDBACK", "Alert", "ink/feedback", "全包围细边框语义提醒条，支持 Info / Success / Warning / Danger 与关闭。"},
	{"toast", "FEEDBACK", "Toast", "ink/feedback", "浮动通知卡片，使用 ElevationMD（y+6, spr 14 垂直 IGN 渐隐阴影）。"},
	{"poster", "VFX", "DotMatrix Poster", "ink/vfx", "动态着色器海报效果（StylizeDotMatrix），传入任意 *ui.Bitmap 即可实时生成圆点矩阵/半调/抖动。"},
}

type storybookApp struct {
	active       int
	dark         bool
	grainOn      bool
	copiedKey    string
	copiedAt     time.Time
	codeEditors  map[string]*codeCache
	tabIdx       int
	modalOpen    bool
	drawerOpen   bool
	drawerLeft   bool
	alertVisible bool
	toastVisible bool

	// Interactive per-story Controls state.
	btnCompact    bool
	btnDisabled   bool
	btnWithIcon   bool
	btnLabel      string
	iconBtnIdx    int
	iconBtnDis    bool
	inpText       string
	inpPrefix     string
	inpSearch     bool
	inpClearable  bool
	inpDisabled   bool
	chkVal        bool
	togVal        bool
	ctrlDisabled  bool
	sliderVal     float32
	sliderDis     bool
	cardSelected  bool
	progVal       float32
	progTicks     bool
	progPct       bool
	progScan      bool
	bannerClicks  int
	posterMode    vfx.StylizeMode
	posterCell    float32
	posterSat     float32
	posterCon     float32
	posterStr     float32
}

func newStorybookApp() *storybookApp {
	return &storybookApp{
		grainOn:      true,
		alertVisible: true,
		toastVisible: true,
		btnLabel:     "确认提交",
		inpText:      "亮色 × 钴蓝",
		inpPrefix:    "KEY",
		inpSearch:    true,
		inpClearable: true,
		chkVal:       true,
		togVal:       true,
		sliderVal:    0.62,
		progVal:      0.66,
		progTicks:    true,
		progPct:      true,
		progScan:     true,
		posterMode:   vfx.StylizeDotMatrix,
		posterCell:   2.0,
		posterSat:    0.0,
		posterCon:    1.45,
		posterStr:    1.0,
	}
}

func (a *storybookApp) tokens() theme.Tokens {
	t := theme.LightPaper()
	if a.dark {
		t = theme.DarkCarbon()
	}
	if !a.grainOn {
		t = t.WithGrainOpacity(0)
	}
	return t
}

func (a *storybookApp) view(c *ui.Context) {
	t := a.tokens()
	theme.Apply(c, t)
	pal := t.Palette

	root := ui.Column(c).Fill().Background(pal.Background)
	grainOp := t.GrainOpacity
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		vfx.DrawPaperGrain(p, r, pal.Dark, grainOp)
	})

	root.Children(func() {
		a.topBar(c, t)

		ui.Row(c).Grow(1).FillWidth().Children(func() {
			a.sidebar(c, t)

			ui.Scroll(c).Grow(1).FillHeight().Children(func() {
				ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
					ui.Column(c).
						Grow(1).
						MaxWidth(980).
						Padding(t.Space(6), t.Space(7), t.Space(10), t.Space(7)).
						Gap(t.Space(5)).
						Children(func() {
							st := stories[a.active]
							a.storyHeader(c, t, st)
							a.renderStory(c, t, st)
						})
				})
			})
		})

		overlay.Modal(c, &a.modalOpen).
			Title("确认归档当前校样").
			IndexLabel("DIALOG · ELEVATION LG").
			ShowClose().
			Footer(func() {
				if actions.Button(c.Key("m-cancel"), "取消").Secondary().Clicked() {
					a.modalOpen = false
				}
				if actions.Button(c.Key("m-ok"), "确认归档").Primary().Clicked() {
					a.modalOpen = false
					a.toastVisible = true
				}
			}).
			Children(func() {
				ui.Text(c, "使用 ElevationLG（y+10, spread 24, 0.85px 亚像素 IGN 渐隐阴影），支持 Esc 及点击遮罩关闭。").
					Font(t.Typography.Sans).FontSize(t.Typography.ControlSize).LineHeight(1.5).TextColor(pal.TextMuted)
				forms.Checkbox(c.Key("m-chk"), "同时清空本地临时缓存", &a.chkVal).Changed()
			})

		dr := overlay.Drawer(c, &a.drawerOpen).
			Title("组件检查抽屉").
			IndexLabel("DRAWER · ELEVATION LG").
			Footer(func() {
				if actions.Button(c.Key("d-done"), "完成").Primary().Clicked() {
					a.drawerOpen = false
				}
			})
		if a.drawerLeft {
			dr.Left()
		}
		dr.Children(func() {
			ui.Text(c, "抽屉从窗口边缘贴靠滑出，使用 ElevationLG 垂直 IGN 渐隐阴影。").
				Font(t.Typography.Sans).FontSize(t.Typography.ControlSize).LineHeight(1.5).TextColor(pal.TextMuted)
			data.Divider(c).Perforated().Render()
			forms.Toggle(c.Key("d-side"), "切换为左侧抽屉", &a.drawerLeft).Changed()
			data.Progress(c, a.progVal).Label("示例进度").ShowPercent().ShowTicks().ScanPhase(0.45).Render()
		})
	})
}

func (a *storybookApp) topBar(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	ruleCol := pal.Divider
	if !pal.Dark {
		ruleCol = pal.Border
	}
	// Unified 1px hairline matching the sidebar vertical divider!
	ui.Row(c).
		FillWidth().
		Padding(t.Space(2.5), t.Space(5)).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, pal.Surface, 0)
			vfx.DrawHRule(p, r.X, r.Y+r.H-t.Metrics.BorderThin, r.W, t.Metrics.BorderThin, ruleCol)
		}).
		Children(func() {
			ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(18, 18).Draw(func(p *ui.Painter, r ui.Rect) {
					vfx.DrawRisographWash(p, r, 0, pal.Accent, 0.032, true)
					p.Stroke(r, pal.Border, 0, 1.5)
					p.Fill(ui.Rect{X: r.X + 5, Y: r.Y + 5, W: 8, H: 8}, pal.AccentText, 0)
				})
				ui.Text(c, "mygo-ink").Font(t.Typography.Serif).FontSize(17).Bold().TextColor(pal.Text)
				data.Badge(c, "STORYBOOK v2.0").Tag()
			})

			ui.Row(c).Gap(t.Space(2.5)).AlignItems(ui.Center).Children(func() {
				if actions.Button(c.Key("sb-grain"), map[bool]string{true: "纸纹开", false: "纸纹关"}[a.grainOn]).Ghost().Compact().Active(a.grainOn).Clicked() {
					a.grainOn = !a.grainOn
				}
				if actions.Button(c.Key("sb-theme"), map[bool]string{true: "亮色", false: "暗色"}[a.dark]).Primary().Compact().Icon(map[bool]*ui.SVG{true: lucide.Sun(), false: lucide.Moon()}[a.dark]).Clicked() {
					a.dark = !a.dark
				}
			})
		})
}

func (a *storybookApp) sidebar(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	ruleCol := pal.Divider
	if !pal.Dark {
		ruleCol = pal.Border
	}

	ui.Scroll(c).Width(232).FillHeight().Background(pal.SurfaceSunken).
		Draw(func(p *ui.Painter, r ui.Rect) {
			vfx.DrawVRule(p, r.X+r.W-t.Metrics.BorderThin, r.Y, r.H, t.Metrics.BorderThin, ruleCol)
		}).
		Children(func() {
			ui.Column(c).FillWidth().Padding(t.Space(3)).Gap(t.Space(0.5)).Children(func() {
				lastCat := ""
				for i, st := range stories {
					if st.category != lastCat {
						if lastCat != "" {
							ui.Box(c).Height(t.Space(2.5))
						}
						// Category header stays lighter muted micro mono for crisp hierarchy.
						ui.Text(c, st.category).
							Font(t.Typography.Mono).
							FontSize(10).
							FontWeight(600).
							LetterSpacing(0.9).
							Padding(4, 10).
							TextColor(pal.TextMuted)
						lastCat = st.category
					}
					selected := i == a.active
					row := ui.ButtonBase(c.Key("story-"+st.id)).
						Role(ui.RoleButton).
						Label(st.name).
						FillWidth().
						Padding(7, 10).
						Cursor(ui.CursorPointer)
					hovered := row.Hovered() && !selected
					if row.Clicked() {
						a.active = i
					}
					// Strictly FLAT selected item (zero shadow per v2.0 spec!).
					row.Draw(func(p *ui.Painter, r ui.Rect) {
						if selected {
							p.Fill(r, pal.Surface, 0)
							if pal.Dark {
								p.Stroke(r, pal.BorderSubtle, 0, 1)
							}
						} else if hovered {
							p.Fill(r, pal.SurfaceHover.Mix(pal.SurfaceSunken, 0.35), 0)
						}
					})
					row.Children(func() {
						ui.Row(c).FillWidth().Gap(7).AlignItems(ui.Center).Children(func() {
							if selected {
								ui.Box(c).Size(5, 5).Background(pal.Accent)
							}
							// Item labels are crisp primary Text color (darker than category header!).
							ui.Text(c, st.name).
								Font(t.Typography.Sans).
								FontSize(t.Typography.ControlSize).
								FontWeight(map[bool]int{true: 600, false: 500}[selected]).
								SingleLine().
								TextColor(pal.Text)
						})
					})
				}
			})
		})
}

func (a *storybookApp) storyHeader(c *ui.Context, t theme.Tokens, st story) {
	pal := t.Palette
	ui.Column(c).FillWidth().Gap(t.Space(2.5)).Selectable().Children(func() {
		ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
			data.Badge(c, st.category).Inverse()
			ui.Text(c, st.pkg).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).TextColor(pal.TextMuted)
		})
		ui.Text(c, st.name).Font(t.Typography.Sans).FontSize(26).FontWeight(700).LetterSpacing(-0.3).TextColor(pal.Text)
		ui.Text(c, st.summary).Font(t.Typography.Sans).FontSize(14).LineHeight(1.65).TextColor(pal.TextMuted)
	})
}

// controlRow renders a clean, divider-free Inspector row: plain label left, compact control right.
func controlRow(c *ui.Context, t theme.Tokens, label string, ctrl func()) {
	pal := t.Palette
	ui.Row(c).FillWidth().Padding(t.Space(1), 0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Text(c, label).Font(t.Typography.Sans).FontSize(12.5).FontWeight(500).TextColor(pal.Text)
		ctrl()
	})
}

// variantBlock renders a reusable Storybook block matching data.Card's exact
// header halftone strip, crisp outer border, and inner divider rules:
// Top split row: Centered Live Preview (left) + Inspector-grade Controls (right);
// Bottom: MyGo native ui/editor Go snippet with one-click Copy!
func (a *storybookApp) variantBlock(c *ui.Context, t theme.Tokens, key, title, code string, preview func(), controls func()) {
	pal := t.Palette
	m := t.Metrics
	border := pal.Border
	bw := m.BorderDefault
	inset := bw
	if pal.Dark {
		// Leave both the 1px outer border and 1px BorderSubtle inner rim uncovered on all 4 sides.
		inset = 2.0
	}
	ruleColor := pal.Divider

	ui.Column(c.Key("blk-"+key)).FillWidth().Padding(inset).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, pal.Surface, 0)
		if pal.Dark {
			inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
			p.Stroke(inner, pal.BorderSubtle, 0, 1)
		}
		p.Stroke(r, border, 0, bw)
	}).Children(func() {
		// Block header bar — identical halftone stipple to data.Card, native ui.Divider below.
		ui.Row(c).FillWidth().Padding(7, t.Space(4)).AlignItems(ui.Center).Justify(ui.SpaceBetween).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, 0, func() {
				vfx.DrawHalftone(p, r, vfx.HalftoneOptions{
					Spacing: 3.0,
					Density: 0.10,
					Color:   pal.HalftoneInk,
					Mode:    vfx.HalftoneFadeRight,
				})
			})
		}).Children(func() {
			ui.Text(c, title).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontWeight(600).FontFeatures("tnum").LetterSpacing(0.6).TextColor(pal.Text)
			ui.Text(c, "PREVIEW").Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).LetterSpacing(0.6).TextColor(pal.TextMuted)
		})
		ui.Divider(c).Background(ruleColor)

		// Split row: balanced centered preview stage + clean controls inspector.
		ui.Row(c).FillWidth().AlignItems(ui.Stretch).Children(func() {
			ui.Column(c).Grow(1).MinHeight(132).Padding(t.Space(6)).AlignItems(ui.Center).Justify(ui.Center).Gap(t.Space(3)).Children(preview)

			if controls != nil {
				ui.Divider(c).Background(ruleColor)
				ui.Column(c).Width(252).Padding(t.Space(4)).Gap(t.Space(2)).Background(pal.Background).Children(func() {
					ui.Text(c, "CONTROLS").Font(t.Typography.Mono).FontSize(10).FontWeight(600).LetterSpacing(0.8).Padding(0, 0, t.Space(1), 0).TextColor(pal.TextMuted)
					controls()
				})
			}
		})

		a.renderCodeBlock(c, key, code)
	})
}

func (a *storybookApp) renderStory(c *ui.Context, t theme.Tokens, st story) {
	pal := t.Palette

	switch st.id {
	case "button":
		// 1. Top Variant Matrix (Text Only + Icon + Text across 4 variants × Normal / Disabled).
		data.Card(c).Flat().IndexLabel("ALL VARIANTS MATRIX").HeaderNote("4 × 2 × 2 STATES").Children(func() {
			ui.Column(c).FillWidth().Gap(t.Space(4)).Children(func() {
				// Row 1: Text only
				ui.Row(c).FillWidth().Gap(t.Space(5)).Wrap().AlignItems(ui.Center).Children(func() {
					for _, v := range []struct {
						lbl string
						fn  func(b *actions.ButtonBuilder)
					}{
						{"Primary", func(b *actions.ButtonBuilder) { b.Primary() }},
						{"Secondary", func(b *actions.ButtonBuilder) { b.Secondary() }},
						{"Ghost", func(b *actions.ButtonBuilder) { b.Ghost() }},
						{"Danger", func(b *actions.ButtonBuilder) { b.Danger() }},
					} {
						vv := v
						ui.Column(c).Gap(t.Space(2)).AlignItems(ui.Start).Children(func() {
							ui.Text(c, vv.lbl).Font(t.Typography.Mono).FontSize(10).TextColor(pal.TextMuted)
							ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
								b1 := actions.Button(c.Key("mx-n-"+vv.lbl), vv.lbl)
								vv.fn(b1)
								b2 := actions.Button(c.Key("mx-d-"+vv.lbl), "Disabled").Disabled(true)
								vv.fn(b2)
							})
						})
					}
				})
				// Row 2: Icon + Text
				ui.Column(c).Gap(t.Space(2)).AlignItems(ui.Start).Children(func() {
					ui.Text(c, "WITH ICON").Font(t.Typography.Mono).FontSize(10).TextColor(pal.TextMuted)
					ui.Row(c).FillWidth().Gap(t.Space(3)).Wrap().AlignItems(ui.Center).Children(func() {
						actions.Button(c.Key("mxi-p"), "Primary").Primary().Icon(lucide.FileText())
						actions.Button(c.Key("mxi-s"), "Secondary").Secondary().Icon(lucide.Printer())
						actions.Button(c.Key("mxi-g"), "Ghost").Ghost().Icon(lucide.Search())
						actions.Button(c.Key("mxi-d"), "Danger").Danger().Icon(lucide.X())
						actions.Button(c.Key("mxi-pd"), "Disabled").Primary().Icon(lucide.FileText()).Disabled(true)
					})
				})
			})
		})

		// 2. Per-variant interactive Blocks with live Controls & fluent code snippets.
		for _, v := range []struct {
			id      string
			title   string
			method  string
			variant actions.Variant
		}{
			{"btn-pri", "PRIMARY · 主操作", ".Primary()", actions.Primary},
			{"btn-sec", "SECONDARY · 次级默认", "", actions.Secondary},
			{"btn-gho", "GHOST · 轻量无边框", ".Ghost()", actions.Ghost},
			{"btn-dng", "DANGER · 危险操作", ".Danger()", actions.Danger},
		} {
			vv := v
			code := fmt.Sprintf("actions.Button(c, %q)%s", a.btnLabel, vv.method)
			if a.btnCompact {
				code += ".Compact()"
			}
			if a.btnWithIcon {
				code += ".Icon(lucide.FileText())"
			}
			if a.btnDisabled {
				code += ".Disabled(true)"
			}
			code += ".Clicked()"
			a.variantBlock(c, t, vv.id, vv.title, code, func() {
				b := actions.Button(c.Key("pv-"+vv.id), a.btnLabel).Variant(vv.variant).CompactSet(a.btnCompact).Disabled(a.btnDisabled)
				if a.btnWithIcon {
					b.Icon(lucide.FileText())
				}
				_ = b.Clicked()
			}, func() {
				ui.Column(c).FillWidth().Gap(t.Space(1.5)).Padding(0, 0, t.Space(2), 0).Children(func() {
					ui.Text(c, "按钮文案").Font(t.Typography.Sans).FontSize(12).FontWeight(500).TextColor(pal.TextMuted)
					forms.Input(c.Key("ct-lbl-"+vv.id), &a.btnLabel).Label("按钮文案").SelectAllOnFocus().Render()
				})
				controlRow(c, t, "紧凑尺寸", func() {
					forms.Toggle(c.Key("ct-cmp-"+vv.id), "", &a.btnCompact).Changed()
				})
				controlRow(c, t, "显示图标", func() {
					forms.Toggle(c.Key("ct-ico-"+vv.id), "", &a.btnWithIcon).Changed()
				})
				controlRow(c, t, "禁用状态", func() {
					forms.Toggle(c.Key("ct-dis-"+vv.id), "", &a.btnDisabled).Changed()
				})
			})
		}

	case "iconbutton":
		iconChoices := []struct {
			name string
			code string
			fn   func() *ui.SVG
		}{
			{"FileText", "lucide.FileText()", lucide.FileText},
			{"Search", "lucide.Search()", lucide.Search},
			{"Printer", "lucide.Printer()", lucide.Printer},
			{"Layers", "lucide.Layers()", lucide.Layers},
		}
		cur := iconChoices[a.iconBtnIdx%len(iconChoices)]
		data.Card(c).Flat().IndexLabel("ALL VARIANTS MATRIX").HeaderNote("ICON ONLY · 4 × 2").Children(func() {
			ui.Row(c).FillWidth().Gap(t.Space(5)).Wrap().AlignItems(ui.Center).Children(func() {
				for _, v := range []struct {
					lbl string
					ic  *ui.SVG
					fn  func(b *actions.ButtonBuilder)
				}{
					{"Primary", lucide.FileText(), func(b *actions.ButtonBuilder) { b.Primary() }},
					{"Secondary", lucide.Printer(), func(b *actions.ButtonBuilder) { b.Secondary() }},
					{"Ghost", lucide.Search(), func(b *actions.ButtonBuilder) { b.Ghost() }},
					{"Danger", lucide.X(), func(b *actions.ButtonBuilder) { b.Danger() }},
				} {
					vv := v
					ui.Column(c).Gap(t.Space(2)).AlignItems(ui.Start).Children(func() {
						ui.Text(c, vv.lbl).Font(t.Typography.Mono).FontSize(10).TextColor(pal.TextMuted)
						ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
							b1 := actions.IconButton(c.Key("ibmx-n-"+vv.lbl), vv.ic, vv.lbl)
							vv.fn(b1)
							b2 := actions.IconButton(c.Key("ibmx-d-"+vv.lbl), vv.ic, vv.lbl+" Disabled").Disabled(true)
							vv.fn(b2)
						})
					})
				}
			})
		})
		code := fmt.Sprintf("actions.IconButton(c, %s, %q).Primary()", cur.code, cur.name)
		if a.iconBtnDis {
			code += ".Disabled(true)"
		}
		code += ".Clicked()"
		a.variantBlock(c, t, "ib-play", "ICONBUTTON · 交互预览", code, func() {
			ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
				actions.IconButton(c.Key("ibp-p"), cur.fn(), cur.name+" Primary").Primary().Disabled(a.iconBtnDis)
				actions.IconButton(c.Key("ibp-s"), cur.fn(), cur.name+" Secondary").Secondary().Disabled(a.iconBtnDis)
				actions.IconButton(c.Key("ibp-g"), cur.fn(), cur.name+" Ghost").Ghost().Disabled(a.iconBtnDis)
				actions.IconButton(c.Key("ibp-d"), cur.fn(), cur.name+" Danger").Danger().Disabled(a.iconBtnDis)
			})
		}, func() {
			ui.Column(c).FillWidth().Gap(t.Space(1.5)).Padding(0, 0, t.Space(2), 0).Children(func() {
				ui.Text(c, "图标").Font(t.Typography.Sans).FontSize(12).FontWeight(500).TextColor(pal.TextMuted)
				ui.Row(c).FillWidth().Wrap().Gap(t.Space(1)).Children(func() {
					for i, ch := range iconChoices {
						if actions.Button(c.Key("ibc-"+ch.name), ch.name).Ghost().Compact().Active(a.iconBtnIdx == i).Clicked() {
							a.iconBtnIdx = i
						}
					}
				})
			})
			controlRow(c, t, "禁用状态", func() {
				forms.Toggle(c.Key("ib-dis"), "", &a.iconBtnDis).Changed()
			})
		})

	case "slider":
		data.Card(c).Flat().IndexLabel("ALL VARIANTS MATRIX").Children(func() {
			v1, v2 := float32(0.35), float32(0.75)
			forms.Slider(c, "mx-s1", &v1).Label("NORMAL").Render()
			forms.Slider(c, "mx-s2", &v2).Label("LOCKED").Disabled(true).Render()
		})
		code := fmt.Sprintf("forms.Slider(c, \"gain\", &val).Label(\"GAIN\").Range(0, 1)")
		if a.sliderDis {
			code += ".Disabled(true)"
		}
		code += ".Render()"
		a.variantBlock(c, t, "slider-play", "SLIDER · 实色克制滑块", code, func() {
			forms.Slider(c, "pv-sl", &a.sliderVal).Label("GAIN").Disabled(a.sliderDis).Render()
		}, func() {
			controlRow(c, t, "禁用状态", func() {
				forms.Toggle(c.Key("sl-dis"), "", &a.sliderDis).Changed()
			})
		})

	case "progress":
		data.Card(c).Flat().IndexLabel("ALL VARIANTS MATRIX").Children(func() {
			data.Progress(c, 0.35).Label("Accent").ShowPercent().Static().Render()
			data.Progress(c, 0.68).Label("Scanning Dither Beam").ShowPercent().ScanPhase(0.45).Render()
			data.Progress(c, 0.85).Label("Success").Success().ShowPercent().Static().Render()
			data.Progress(c, 0.55).Label("Danger").Danger().ShowPercent().Static().Render()
		})
		ph := float32(-1)
		if a.progScan {
			ph = 0.45
		}
		code := fmt.Sprintf("data.Progress(c, %.2f).Label(\"Indexing\")", a.progVal)
		if a.progPct {
			code += ".ShowPercent()"
		}
		if a.progTicks {
			code += ".ShowTicks()"
		}
		if a.progScan {
			code += ".ScanPhase(0.45)"
		} else {
			code += ".Static()"
		}
		code += ".Render()"
		a.variantBlock(c, t, "prog-play", "PROGRESS · 垂直半调扫描光条", code, func() {
			pb := data.Progress(c, a.progVal).Label("Indexing").Height(14).ScanPhase(ph)
			if a.progPct {
				pb.ShowPercent()
			}
			if a.progTicks {
				pb.ShowTicks()
			}
			pb.Render()
		}, func() {
			forms.Slider(c, "pr-val", &a.progVal).Label("VAL").Render()
			controlRow(c, t, "显示百分比", func() {
				forms.Toggle(c.Key("pr-pct"), "", &a.progPct).Changed()
			})
			controlRow(c, t, "显示刻度", func() {
				forms.Toggle(c.Key("pr-tck"), "", &a.progTicks).Changed()
			})
			controlRow(c, t, "半调扫描光条", func() {
				forms.Toggle(c.Key("pr-scn"), "", &a.progScan).Changed()
			})
		})

	case "banner":
		code := fmt.Sprintf("data.DisplayBanner(c, \"MYGO-INK\").\n\tSubtitle(\"DECORATIVE PRINT PLATE · CLICKED %d\").\n\tAction(\"ENTER →\", onEnter).\n\tRender()", a.bannerClicks)
		a.variantBlock(c, t, "banner-main", "DISPLAY BANNER · 无边框装饰横幅", code, func() {
			if data.DisplayBanner(c, "MYGO-INK").
				Subtitle(fmt.Sprintf("DECORATIVE PRINT PLATE · CLICKED %d", a.bannerClicks)).
				Action("ENTER →", nil).
				Render() {
				a.bannerClicks++
			}
		}, nil)

	case "poster":
		bmp := getSamplePortraitBitmap()
		modeName := map[vfx.StylizeMode]string{
			vfx.StylizeDotMatrix: "vfx.StylizeDotMatrix",
			vfx.StylizeHalftone:  "vfx.StylizeHalftone",
			vfx.StylizeBayer:     "vfx.StylizeBayer",
			vfx.StylizeOriginal:  "vfx.StylizeOriginal",
		}[a.posterMode]
		code := fmt.Sprintf("vfx.DrawStylizedImage(p, r, anyBitmap, vfx.StylizeOptions{\n\tMode:       %s,\n\tCellSize:   %.1f,\n\tStrength:   %.2f,\n\tSaturation: %.2f,\n\tContrast:   %.2f,\n})", modeName, a.posterCell, a.posterStr, a.posterSat, a.posterCon)
		a.variantBlock(c, t, "poster-play", "DYNAMIC DOT MATRIX · 任意图片实时着色器", code, func() {
			bg := ui.RGB(17, 18, 18)
			fg := ui.RGB(228, 230, 228)
			ui.Box(c).Size(240, 280).Draw(func(p *ui.Painter, r ui.Rect) {
				vfx.DrawStylizedImage(p, r, bmp, vfx.StylizeOptions{
					Mode:       a.posterMode,
					CellSize:   a.posterCell,
					Strength:   a.posterStr,
					Levels:     6,
					Saturation: a.posterSat,
					Contrast:   a.posterCon,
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
					if actions.Button(c.Key("pm-"+m.lbl), m.lbl).Ghost().Compact().Active(a.posterMode == m.val).Clicked() {
						a.posterMode = m.val
					}
				}
			})
			forms.Slider(c, "ps-cell", &a.posterCell).Label("CELL").Range(1, 5).ValueText(fmt.Sprintf("%.1fpx", a.posterCell)).Render()
			forms.Slider(c, "ps-str", &a.posterStr).Label("STR").Range(0, 1).Render()
			forms.Slider(c, "ps-sat", &a.posterSat).Label("SAT").Range(0, 1.6).Render()
			forms.Slider(c, "ps-con", &a.posterCon).Label("CON").Range(0.6, 1.8).Render()
		})

	case "input":
		code := fmt.Sprintf("forms.Input(c, &val).Placeholder(\"搜索...\").Prefix(%q)", a.inpPrefix)
		if a.inpSearch {
			code += ".ShowSearch()"
		}
		if a.inpClearable {
			code += ".Clearable()"
		}
		if a.inpDisabled {
			code += ".Disabled(true)"
		}
		code += ".Render()"
		a.variantBlock(c, t, "inp-main", "INPUT · 凹槽输入框", code, func() {
			ib := forms.Input(c, &a.inpText).Placeholder("搜索组件...").Prefix(a.inpPrefix).Disabled(a.inpDisabled)
			if a.inpSearch {
				ib.ShowSearch()
			}
			if a.inpClearable {
				ib.Clearable()
			}
			ib.Render()
		}, func() {
			controlRow(c, t, "搜索图标", func() {
				forms.Toggle(c.Key("in-src"), "", &a.inpSearch).Changed()
			})
			controlRow(c, t, "可清空", func() {
				forms.Toggle(c.Key("in-clr"), "", &a.inpClearable).Changed()
			})
			controlRow(c, t, "禁用状态", func() {
				forms.Toggle(c.Key("in-dis"), "", &a.inpDisabled).Changed()
			})
		})

	case "controls":
		code := "forms.Checkbox(c, \"启用纸纹\", &chk).Changed()\nforms.Toggle(c, \"暗色模式\", &tog).Changed()"
		a.variantBlock(c, t, "ctrl-main", "CHECKBOX & TOGGLE", code, func() {
			forms.Checkbox(c.Key("st-chk"), "启用 1.5px 有序抖动底纹", &a.chkVal).Disabled(a.ctrlDisabled).Changed()
			forms.Toggle(c.Key("st-tog"), "启用全局纸纹叠加", &a.togVal).Disabled(a.ctrlDisabled).Changed()
		}, func() {
			controlRow(c, t, "禁用状态", func() {
				forms.Toggle(c.Key("ct-dis"), "", &a.ctrlDisabled).Changed()
			})
		})

	case "card":
		data.Card(c).Flat().IndexLabel("ALL VARIANTS MATRIX").Children(func() {
			ui.Row(c).FillWidth().Gap(t.Space(3)).Children(func() {
				data.Card(c).Elevated().IndexLabel("ELEVATED").Selected(a.cardSelected).Children(func() {
					ui.Text(c, "扁平主卡（v2.0 零投影）。").FontSize(12).TextColor(pal.TextMuted)
				}).Grow(1)
				data.Card(c).Sunken().IndexLabel("SUNKEN").Children(func() {
					ui.Text(c, "凹槽背景容器。").FontSize(12).TextColor(pal.TextMuted)
				}).Grow(1)
				data.Card(c).Accent().IndexLabel("ACCENT").Children(func() {
					ui.Text(c, "钴蓝强调卡。").FontSize(12).TextColor(pal.AccentText)
				}).Grow(1)
			})
		})
		a.variantBlock(c, t, "card-sel", "CARD · 选中态", "data.Card(c).Elevated().IndexLabel(\"DOC-01\").Selected(true).Children(fn)", func() {
			data.Card(c).Elevated().IndexLabel("DOC-01").Selected(a.cardSelected).Children(func() {
				ui.Text(c, "选中态使用 2px 钴蓝实线描边。").FontSize(13).TextColor(pal.TextMuted)
			})
		}, func() {
			controlRow(c, t, "选中态", func() {
				forms.Toggle(c.Key("cd-sel"), "", &a.cardSelected).Changed()
			})
		})

	case "badge":
		a.variantBlock(c, t, "badge-all", "BADGE & STAMP · 全部变体", "data.Badge(c, \"TAG\").Tag()\ndata.Badge(c, \"PROOFED\").Stamp()", func() {
			ui.Row(c).Gap(t.Space(2.5)).Wrap().AlignItems(ui.Center).Children(func() {
				data.Badge(c, "TAG").Tag()
				data.Badge(c, "INVERSE").Inverse()
				data.Badge(c, "PROOFED").Stamp()
				data.Badge(c, "OK").Success()
				data.Badge(c, "WARN").Warning()
				data.Badge(c, "ERR").Danger()
			})
		}, nil)

	case "divider":
		a.variantBlock(c, t, "div-all", "DIVIDER · 全部样式", "data.Divider(c).Perforated().Label(\"SECTION\").Render()", func() {
			data.Divider(c).Solid().Render()
			data.Divider(c).Dashed().Render()
			data.Divider(c).Perforated().Render()
			data.Divider(c).Label("SECTION 01").Render()
		}, nil)

	case "tabs":
		items := []navigation.TabItem{
			{Label: "Overview", Code: "01"},
			{Label: "Tokens", Code: "02"},
			{Label: "Motion", Code: "03"},
		}
		a.variantBlock(c, t, "tabs-main", "TABS · 索引页签", "navigation.Tabs(c, items, &selected).Render()", func() {
			navigation.Tabs(c, items, &a.tabIdx).Render()
			ui.Text(c, fmt.Sprintf("Active tab: %s", items[a.tabIdx].Label)).Font(t.Typography.Mono).FontSize(11).TextColor(pal.TextMuted)
		}, nil)

	case "modal":
		a.variantBlock(c, t, "mod-main", "MODAL · 浮层最高档 ElevationLG", "overlay.Modal(c, &open).Title(\"确认\").ShowClose().Children(fn)", func() {
			if actions.Button(c.Key("open-mod"), "打开 Modal").Primary().Icon(lucide.Layers()).Clicked() {
				a.modalOpen = true
			}
		}, nil)

	case "drawer":
		a.variantBlock(c, t, "drw-main", "DRAWER · 贴边抽屉 ElevationLG", "overlay.Drawer(c, &open).Title(\"检查\").Left().Children(fn)", func() {
			ui.Row(c).Gap(t.Space(2.5)).Children(func() {
				if actions.Button(c.Key("open-drw-r"), "打开右侧 Drawer").Primary().Clicked() {
					a.drawerLeft = false
					a.drawerOpen = true
				}
				if actions.Button(c.Key("open-drw-l"), "打开左侧 Drawer").Secondary().Clicked() {
					a.drawerLeft = true
					a.drawerOpen = true
				}
			})
		}, nil)

	case "tooltip":
		a.variantBlock(c, t, "tip-main", "TOOLTIP · ElevationSM 提示签", "overlay.TooltipCard(c, \"⌘K · Command Palette\")", func() {
			overlay.TooltipCard(c, "⌘K · Command Palette")
		}, nil)

	case "alert":
		a.variantBlock(c, t, "alt-main", "ALERT · 全包围语义提醒", "feedback.Alert(c, \"设计规范已更新\").Title(\"Notice\").Success().Dismissible().Render()", func() {
			if a.alertVisible {
				if feedback.Alert(c.Key("a-s"), "设计规范已同步至 v2.0").Title("已更新").Success().Dismissible().Render() {
					a.alertVisible = false
				}
			} else if actions.Button(c.Key("a-re"), "恢复 Alert").Secondary().Clicked() {
				a.alertVisible = true
			}
			feedback.Alert(c.Key("a-w"), "请勿在暗色模式下使用纯白外边框").Warning().Render()
			feedback.Alert(c.Key("a-d"), "连接远程索引服务失败").Danger().Render()
		}, nil)

	case "toast":
		a.variantBlock(c, t, "tst-main", "TOAST · ElevationMD 浮层通知", "feedback.Toast(c, \"已写入工作区\").Code(\"SAVED\").Success().Closable().Render()", func() {
			if a.toastVisible {
				if feedback.Toast(c.Key("t-ok"), "设计规范变更已写入本地工作区").Code("SAVED").Success().Closable().Render() {
					a.toastVisible = false
				}
			} else if actions.Button(c.Key("t-re"), "显示 Toast").Primary().Clicked() {
				a.toastVisible = true
			}
			feedback.Toast(c.Key("t-er"), "无法连接远程索引服务").Code("ERROR").Danger().Render()
		}, nil)
	}
}

func main() {
	app := newStorybookApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "mygo-ink — Component Storybook v2.0",
			Width:     1260,
			Height:    880,
			MinWidth:  940,
			MinHeight: 620,
			Content:   ui.View(app.view),
			Page:      mygo.PageOptions{DevTools: mygo.DevToolsEnabled},
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
