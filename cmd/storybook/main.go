// Command storybook launches the interactive mygo-ink v2.0 Component Storybook.
// Uses pure Props + ui.Element APIs, unified 1.5px Border/BorderWidth chrome,
// collapsed-by-default Controls & native ui/editor snippets, and ink/lucide icons.
//
//	go run ./cmd/storybook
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
	{"button", "ACTIONS", "Button", "ink/actions", "0px 直角扁平按钮（Props 结构体 API），按压时整体垂直微沉 0.5px，支持 Primary / Secondary / Ghost / Danger / Link。"},
	{"iconbutton", "ACTIONS", "IconButton & Toggle", "ink/actions", "紧凑正方形纯图标按钮与带反色激活态的 ToggleButton，内置无障碍 Label 支持。"},
	{"input", "FORMS", "Input", "ink/forms", "白底 0px 输入框，支持搜索图标、前缀、清空、聚焦全选及 Default / Warning / Error / Disabled 状态。"},
	{"controls", "FORMS", "Checkbox & Switch", "ink/forms", "扁平方形复选框与 30×16 紧凑开关，禁用态统一安静灰化（无斜纹）。"},
	{"slider", "FORMS", "Slider", "ink/forms", "克制的 4px 纯实色滑块与 0px 方块滑柄，跨帧持久追踪真实轨道宽度。"},
	{"select", "FORMS", "Select", "ink/forms", "0px 白底单框下拉选择器（基于原生 ui.SelectBase），展开悬浮菜单使用 ElevationSM 浮层投影。"},
	{"radio", "FORMS", "RadioGroup", "ink/forms", "锐利 0px 单选框组（基于原生 ui.RadioBase），支持方向键导航、横向/纵向排布与禁用态。"},
	{"textarea", "FORMS", "Textarea", "ink/forms", "多行白底文本域（基于原生 ui.TextAreaBase），支持 Warning / Error / Disabled 与单框聚焦。"},
	{"card", "DATA", "Card", "ink/data", "扁平纸张堆叠容器（Elevated / Flat / Sunken / Accent），固定 38px 页眉半调带与原生 Border()。"},
	{"badge", "DATA", "Badge & Stamp", "ink/data", "等宽标签、反相芯片、双线校样印章与语义状态签。"},
	{"progress", "DATA", "Progress & Scan", "ink/data", "主题色实填 + 纯垂直 1.5px Bayer 4×4 有序抖动扫描光条，支持可选精密刻度尺。"},
	{"banner", "DATA", "DisplayBanner", "ink/data", "无边框无投影的融合网点装饰板，带光学轮廓文字防淹没；仅右侧操作芯片可交互。"},
	{"divider", "DATA", "Divider", "ink/data", "页内文档类实线、虚线与纸票打孔分割线，支持居中索引文字。"},
	{"accordion", "DATA", "Accordion", "ink/data", "折叠面板组（基于原生 ui.AccordionBase），1.5px 边框分割与 Lucide 箭头切换。"},
	{"tabs", "NAVIGATION", "Tabs", "ink/navigation", "索引卡页签组，原生 BorderWidth 对齐连续基线，选中态无多余外阴影。"},
	{"segmented", "NAVIGATION", "Segmented", "ink/navigation", "分段切换控件（基于原生 ui.SegmentedBase），反色选中态与锐利 0px 轮廓。"},
	{"modal", "OVERLAY", "Modal", "ink/overlay", "居中模态对话框，使用浮层最高档 ElevationLG（y+10, spr 24），支持 Esc 与遮罩点击关闭。"},
	{"drawer", "OVERLAY", "Drawer", "ink/overlay", "贴边抽屉浮层（支持左右），使用 ElevationLG 垂直 IGN 渐隐阴影。"},
	{"tooltip", "OVERLAY", "Tooltip", "ink/overlay", "高对比反相提示签（ElevationSM 浮层阴影）。"},
	{"popover", "OVERLAY", "Popover", "ink/overlay", "锚点悬浮面板（基于原生 ui.PopoverBase），使用 ElevationSM 阴影与 Esc 关闭。"},
	{"menu", "OVERLAY", "Menu", "ink/overlay", "动作下拉菜单（基于原生 ui.MenuBase），支持 Lucide 图标、等宽快捷键与危险项。"},
	{"alert", "FEEDBACK", "Alert", "ink/feedback", "全包围语义提醒条，支持 Info / Success / Warning / Danger 与关闭。"},
	{"toast", "FEEDBACK", "Toast", "ink/feedback", "浮动通知卡片，使用 ElevationMD（y+6, spr 14 垂直 IGN 渐隐阴影）。"},
	{"poster", "VFX", "DotMatrix Poster", "ink/vfx", "动态着色器海报效果（StylizeDotMatrix），传入任意 *ui.Bitmap 即可实时生成圆点矩阵/半调/抖动。"},
	{"surface", "VFX", "Surface", "ink/data", "全局纸纹底纹容器（默认开启纸纹），集中控制整站背景的纸质感开关与透明度。"},
	{"vfx-texture", "VFX", "Texture", "ink/vfx", "程序化纹理原语容器（Halftone / Fused / Risograph / DotField / PaperGrain）。"},
	{"vfx-gradient", "VFX", "Gradient", "ink/vfx", "Bayer 4×4 有序抖动渐变原语（LinearRight / LinearDown / Diagonal / Radial）。"},
	{"vfx-shadow", "VFX", "Shadow", "ink/vfx", "单遍 Shadow → Fill → Stroke 阴影容器（ShadowBloom / CrispBayer / Solid）。"},
	{"vfx-filter", "VFX", "Filter", "ink/vfx", "基于 MyGo 原生 shader.LayerEffect 的子树后处理滤镜容器。"},
}

type storybookApp struct {
	active       int
	dark         bool
	grainOn      bool
	copiedKey    string
	copiedAt     time.Time
	openControls map[string]bool
	openCode     map[string]bool
	codeEditors  map[string]*codeCache
	tabIdx       int
	modalOpen    bool
	drawerOpen   bool
	drawerLeft   bool
	alertVisible bool
	toastVisible bool

	// Interactive per-story Controls state.
	btnCompact   bool
	btnDisabled  bool
	btnWithIcon  bool
	btnLabel     string
	iconBtnIdx   int
	iconBtnDis   bool
	toggleDemoA  bool
	toggleDemoB  bool
	inpText      string
	inpPrefix    string
	inpSearch    bool
	inpClearable bool
	inpDisabled  bool
	inpState     forms.ValidationState
	chkVal       bool
	togVal       bool
	ctrlDisabled bool
	sliderVal    float32
	sliderDis    bool
	selectVal    string
	selectDis    bool
	selectState  forms.ValidationState
	radioVal     string
	textareaVal  string
	accOpenA     bool
	accOpenB     bool
	accNoBorder  bool
	segIdx       int
	popOpen      bool
	menuOpen     bool
	menuLast     string
	cardSelected bool
	progVal      float32
	progTicks    bool
	progPct      bool
	progScan     bool
	bannerClicks int
	posterMode   vfx.StylizeMode
	posterCell   float32
	posterSat    float32
	posterCon    float32
	posterStr    float32
	vfxTexDens   float32
	vfxTexSpace  float32
	vfxGradLvl   float32
	vfxShSpread  float32
	vfxShDens    float32
	vfxFilMode   vfx.StylizeMode
	vfxFilSat    float32
	vfxFilCell   float32
}

func newStorybookApp() *storybookApp {
	return &storybookApp{
		grainOn:      true,
		alertVisible: true,
		toastVisible: true,
		btnLabel:     "确认提交",
		toggleDemoA:  true,
		inpText:      "亮色 × 钴蓝",
		inpPrefix:    "KEY",
		inpSearch:    true,
		inpClearable: true,
		chkVal:       true,
		togVal:       true,
		sliderVal:    0.62,
		selectVal:    "cobalt",
		radioVal:     "light",
		textareaVal:  "Sharp Print Brutalism × Restrained E-Ink.\n基于 MyGo 原生组件封装，键盘导航与无障碍开箱即用。",
		accOpenA:     true,
		segIdx:       1,
		progVal:      0.66,
		progTicks:    true,
		progPct:      true,
		progScan:     true,
		posterMode:   vfx.StylizeDotMatrix,
		posterCell:   2.0,
		posterSat:    0.0,
		posterCon:    1.45,
		posterStr:    1.0,
		vfxTexDens:   0.32,
		vfxTexSpace:  3.2,
		vfxGradLvl:   6,
		vfxShSpread:  14,
		vfxShDens:    0.85,
		vfxFilMode:   vfx.StylizeBayer,
		vfxFilSat:    0.0,
		vfxFilCell:   1.0,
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

	root := data.Surface(c, func() {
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

		overlay.Modal(c, &a.modalOpen, func() {
			ui.Text(c, "使用 ElevationLG（y+10, spread 24, 0.85px 亚像素 IGN 渐隐阴影），支持 Esc 及点击遮罩关闭。").
				Font(t.Typography.Sans).FontSize(t.Typography.ControlSize).LineHeight(1.5).TextColor(pal.TextMuted)
			forms.Checkbox(c.Key("m-chk"), "同时清空本地临时缓存", &a.chkVal)
		}, overlay.ModalProps{
			Title:      "确认归档当前校样",
			IndexLabel: "DIALOG · ELEVATION LG",
			ShowClose:  true,
			Footer: func() {
				if actions.Button(c.Key("m-cancel"), "取消").Clicked() {
					a.modalOpen = false
				}
				if actions.Button(c.Key("m-ok"), "确认归档", actions.ButtonProps{Variant: actions.Primary}).Clicked() {
					a.modalOpen = false
					a.toastVisible = true
				}
			},
		})

		side := overlay.DrawerRight
		if a.drawerLeft {
			side = overlay.DrawerLeft
		}
		overlay.Drawer(c, &a.drawerOpen, func() {
			ui.Text(c, "抽屉从窗口边缘贴靠滑出，使用 ElevationLG 垂直 IGN 渐隐阴影。").
				Font(t.Typography.Sans).FontSize(t.Typography.ControlSize).LineHeight(1.5).TextColor(pal.TextMuted)
			data.Divider(c, data.DividerProps{Style: data.DividerPerforated})
			forms.Switch(c.Key("d-side"), "切换为左侧抽屉", &a.drawerLeft)
			data.Progress(c, a.progVal, data.ProgressProps{Label: "示例进度", ShowPercent: true, ShowTicks: true, Scan: true})
		}, overlay.DrawerProps{
			Title:      "组件检查抽屉",
			IndexLabel: "DRAWER · ELEVATION LG",
			Side:       side,
			Footer: func() {
				if actions.Button(c.Key("d-done"), "完成", actions.ButtonProps{Variant: actions.Primary}).Clicked() {
					a.drawerOpen = false
				}
			},
		})
	}, data.SurfaceProps{Tokens: &t})
	root.Fill()
}

func (a *storybookApp) topBar(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	ui.Row(c).
		FillWidth().
		Padding(t.Space(2.5), t.Space(5)).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Background(pal.Surface).
		BorderWidth(0, 0, t.Metrics.BorderDefault, 0).
		BorderColor(pal.Border).
		Children(func() {
			ui.Row(c).Gap(t.Space(2.5)).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "mygo-ink").Font(t.Typography.Serif).FontSize(18).Bold().LetterSpacing(-0.2).TextColor(pal.Text)
				data.Badge(c, "v2.0")
			})

			themeIcon := lucide.Moon()
			themeLabel := "切换暗色主题"
			if a.dark {
				themeIcon = lucide.Sun()
				themeLabel = "切换亮色主题"
			}
			if actions.IconButton(c.Key("sb-theme"), themeIcon, themeLabel, actions.ButtonProps{Variant: actions.Ghost}).Clicked() {
				a.dark = !a.dark
			}
		})
}

func (a *storybookApp) sidebar(c *ui.Context, t theme.Tokens) {
	pal := t.Palette

	ui.Scroll(c).Width(232).FillHeight().Background(pal.Surface).
		BorderWidth(0, t.Metrics.BorderDefault, 0, 0).
		BorderColor(pal.Border).
		Children(func() {
			ui.Column(c).FillWidth().Padding(t.Space(3)).Gap(t.Space(0.5)).Children(func() {
				lastCat := ""
				for i, st := range stories {
					if st.category != lastCat {
						if lastCat != "" {
							ui.Box(c).Height(t.Space(2.5))
						}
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
						Justify(ui.Start).
						AlignItems(ui.Center).
						Padding(7, 10).
						Cursor(ui.CursorPointer)
					hovered := row.Hovered() && !selected
					if row.Clicked() {
						a.active = i
					}
					row.Draw(func(p *ui.Painter, r ui.Rect) {
						if hovered {
							p.Fill(r, pal.SurfaceHover, 0)
						}
					})
					row.Children(func() {
						fg := pal.Text
						fw := 500
						if selected {
							fg = pal.Accent
							fw = 600
						}
						ui.Text(c, st.name).
							Font(t.Typography.Sans).
							FontSize(t.Typography.ControlSize).
							FontWeight(fw).
							SingleLine().
							TextColor(fg)
					})
				}
			})
		})
}

func (a *storybookApp) storyHeader(c *ui.Context, t theme.Tokens, st story) {
	pal := t.Palette
	ui.Column(c).FillWidth().Gap(t.Space(2)).Selectable().Children(func() {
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

// variantBlock delegates directly to data.Card so header height (38px), halftone band,
// Border(), and dark-mode BorderSubtle rim are 100% identical to every other card.
func (a *storybookApp) variantBlock(c *ui.Context, t theme.Tokens, key, title, code string, preview func(), controls func()) {
	pal := t.Palette
	bw := t.Metrics.BorderDefault

	if a.openControls == nil {
		a.openControls = map[string]bool{}
	}
	if a.openCode == nil {
		a.openCode = map[string]bool{}
	}
	showControls := controls != nil && a.openControls[key]
	showCode := a.openCode[key]

	data.Card(c.Key("blk-"+key), func() {
		ui.Row(c).FillWidth().AlignItems(ui.Stretch).Children(func() {
			ui.Column(c).Grow(1).Children(func() {
				ui.Column(c).FillWidth().Grow(1).MinHeight(132).Padding(t.Space(6)).AlignItems(ui.Center).Justify(ui.Center).Gap(t.Space(3)).Children(preview)
				if showCode {
					a.renderCodeBlock(c, key, code)
				}
			})

			if showControls {
				ui.Column(c).
					Width(268).
					Padding(t.Space(4)).
					Gap(t.Space(2.5)).
					Background(pal.Background).
					BorderWidth(0, 0, 0, bw).
					BorderColor(pal.Border).
					Children(func() {
						ui.Text(c, "CONTROLS").Font(t.Typography.Mono).FontSize(10).FontWeight(600).LetterSpacing(0.8).Padding(0, 0, t.Space(1), 0).TextColor(pal.TextMuted)
						controls()
					})
			}
		})
	}, data.CardProps{
		Variant:    data.CardFlat,
		IndexLabel: title,
		Padding:    data.Float(0),
		Gap:        data.Float(0),
		HeaderRight: func() {
			ui.Row(c).Gap(t.Space(1)).AlignItems(ui.Center).Children(func() {
				actions.ToggleButton(c.Key("tg-code-"+key), lucide.Code(), "Toggle code", boolPtr(a.openCode, key))
				if controls != nil {
					actions.ToggleButton(c.Key("tg-ctl-"+key), lucide.SlidersHorizontal(), "Toggle controls", boolPtr(a.openControls, key))
				}
			})
		},
	})
}

func boolPtr(m map[string]bool, k string) *bool {
	v := m[k]
	return &v
}

// toggleMap returns a ToggleButton bound directly to a map[string]bool entry.
func (a *storybookApp) variantBlockBind(c *ui.Context, t theme.Tokens, key, title, code string, preview func(), controls func()) {
	pal := t.Palette
	bw := t.Metrics.BorderDefault

	if a.openControls == nil {
		a.openControls = map[string]bool{}
	}
	if a.openCode == nil {
		a.openCode = map[string]bool{}
	}
	codeOn := a.openCode[key]
	ctlOn := a.openControls[key]

	data.Card(c.Key("blk-"+key), func() {
		ui.Row(c).FillWidth().AlignItems(ui.Stretch).Children(func() {
			ui.Column(c).Grow(1).Children(func() {
				ui.Column(c).FillWidth().Grow(1).MinHeight(132).Padding(t.Space(4)).AlignItems(ui.Center).Justify(ui.Center).Gap(t.Space(3)).Children(preview)
				if a.openCode[key] {
					a.renderCodeBlock(c, key, code)
				}
			})

			if controls != nil && a.openControls[key] {
				ui.Column(c).
					Width(268).
					Padding(t.Space(4)).
					Gap(t.Space(2.5)).
					Background(pal.Background).
					BorderWidth(0, 0, 0, bw).
					BorderColor(pal.Border).
					Children(func() {
						ui.Text(c, "CONTROLS").Font(t.Typography.Mono).FontSize(10).FontWeight(600).LetterSpacing(0.8).Padding(0, 0, t.Space(1), 0).TextColor(pal.TextMuted)
						controls()
					})
			}
		})
	}, data.CardProps{
		Variant:    data.CardFlat,
		IndexLabel: title,
		Padding:    data.Float(0),
		Gap:        data.Float(0),
		HeaderRight: func() {
			ui.Row(c).Gap(t.Space(1)).AlignItems(ui.Center).Children(func() {
				if actions.ToggleButton(c.Key("tg-code-"+key), lucide.Code(), "Toggle code", &codeOn).Clicked() {
					a.openCode[key] = codeOn
				}
				if controls != nil {
					if actions.ToggleButton(c.Key("tg-ctl-"+key), lucide.SlidersHorizontal(), "Toggle controls", &ctlOn).Clicked() {
						a.openControls[key] = ctlOn
					}
				}
			})
		},
	})
}

func (a *storybookApp) renderStory(c *ui.Context, t theme.Tokens, st story) {
	pal := t.Palette

	switch st.id {
	case "button":
		data.Card(c, func() {
			ui.Column(c).FillWidth().Gap(t.Space(4)).Children(func() {
				ui.Row(c).FillWidth().Gap(t.Space(5)).Wrap().AlignItems(ui.Center).Children(func() {
					for _, v := range []struct {
						lbl string
						vr  actions.Variant
					}{
						{"Primary", actions.Primary},
						{"Secondary", actions.Secondary},
						{"Ghost", actions.Ghost},
						{"Danger", actions.Danger},
						{"Link", actions.Link},
					} {
						vv := v
						ui.Column(c).Gap(t.Space(2)).AlignItems(ui.Start).Children(func() {
							ui.Text(c, vv.lbl).Font(t.Typography.Mono).FontSize(10).TextColor(pal.TextMuted)
							ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
								actions.Button(c.Key("mx-n-"+vv.lbl), vv.lbl, actions.ButtonProps{Variant: vv.vr})
								actions.Button(c.Key("mx-d-"+vv.lbl), "Disabled", actions.ButtonProps{Variant: vv.vr, Disabled: true})
							})
						})
					}
				})
				ui.Column(c).Gap(t.Space(2)).AlignItems(ui.Start).Children(func() {
					ui.Text(c, "With Icon").Font(t.Typography.Mono).FontSize(10).TextColor(pal.TextMuted)
					ui.Row(c).FillWidth().Gap(t.Space(3)).Wrap().AlignItems(ui.Center).Children(func() {
						actions.Button(c.Key("mxi-p"), "Primary", actions.ButtonProps{Variant: actions.Primary, Icon: lucide.FileText()})
						actions.Button(c.Key("mxi-s"), "Secondary", actions.ButtonProps{Variant: actions.Secondary, Icon: lucide.Printer()})
						actions.Button(c.Key("mxi-g"), "Ghost", actions.ButtonProps{Variant: actions.Ghost, Icon: lucide.Search()})
						actions.Button(c.Key("mxi-d"), "Danger", actions.ButtonProps{Variant: actions.Danger, Icon: lucide.X()})
						actions.Button(c.Key("mxi-l"), "Link", actions.ButtonProps{Variant: actions.Link, Icon: lucide.FileText()})
						actions.Button(c.Key("mxi-pd"), "Disabled", actions.ButtonProps{Variant: actions.Primary, Icon: lucide.FileText(), Disabled: true})
					})
				})
			})
		}, data.CardProps{Variant: data.CardFlat, IndexLabel: "ALL VARIANTS MATRIX", HeaderNote: "5 × 2 STATES"})

		for _, v := range []struct {
			id      string
			title   string
			vrName  string
			variant actions.Variant
		}{
			{"btn-pri", "PRIMARY · 主操作", "actions.Primary", actions.Primary},
			{"btn-sec", "SECONDARY · 次级默认", "actions.Secondary", actions.Secondary},
			{"btn-gho", "GHOST · 轻量无边框", "actions.Ghost", actions.Ghost},
			{"btn-dng", "DANGER · 危险操作", "actions.Danger", actions.Danger},
			{"btn-lnk", "LINK · 文本链接", "actions.Link", actions.Link},
		} {
			vv := v
			code := fmt.Sprintf("actions.Button(c, %q, actions.ButtonProps{Variant: %s", a.btnLabel, vv.vrName)
			if a.btnCompact {
				code += ", Compact: true"
			}
			if a.btnWithIcon {
				code += ", Icon: lucide.FileText()"
			}
			if a.btnDisabled {
				code += ", Disabled: true"
			}
			code += "})"
			a.variantBlockBind(c, t, vv.id, vv.title, code, func() {
				bp := actions.ButtonProps{Variant: vv.variant, Compact: a.btnCompact, Disabled: a.btnDisabled}
				if a.btnWithIcon {
					bp.Icon = lucide.FileText()
				}
				actions.Button(c.Key("pv-"+vv.id), a.btnLabel, bp)
			}, func() {
				ui.Column(c).FillWidth().Gap(t.Space(1.5)).Padding(0, 0, t.Space(2), 0).Children(func() {
					ui.Text(c, "按钮文案").Font(t.Typography.Sans).FontSize(12).FontWeight(500).TextColor(pal.TextMuted)
					forms.Input(c.Key("ct-lbl-"+vv.id), &a.btnLabel, forms.InputProps{Label: "按钮文案", SelectAllFocus: true})
				})
				controlRow(c, t, "紧凑尺寸", func() {
					forms.Switch(c.Key("ct-cmp-"+vv.id), "", &a.btnCompact)
				})
				controlRow(c, t, "显示图标", func() {
					forms.Switch(c.Key("ct-ico-"+vv.id), "", &a.btnWithIcon)
				})
				controlRow(c, t, "禁用状态", func() {
					forms.Switch(c.Key("ct-dis-"+vv.id), "", &a.btnDisabled)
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
		data.Card(c, func() {
			ui.Row(c).FillWidth().Gap(t.Space(5)).Wrap().AlignItems(ui.Center).Children(func() {
				for _, v := range []struct {
					lbl string
					ic  *ui.SVG
					vr  actions.Variant
				}{
					{"Primary", lucide.FileText(), actions.Primary},
					{"Secondary", lucide.Printer(), actions.Secondary},
					{"Ghost", lucide.Search(), actions.Ghost},
					{"Danger", lucide.X(), actions.Danger},
				} {
					vv := v
					ui.Column(c).Gap(t.Space(2)).AlignItems(ui.Start).Children(func() {
						ui.Text(c, vv.lbl).Font(t.Typography.Mono).FontSize(10).TextColor(pal.TextMuted)
						ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
							actions.IconButton(c.Key("ibmx-n-"+vv.lbl), vv.ic, vv.lbl, actions.ButtonProps{Variant: vv.vr})
							actions.IconButton(c.Key("ibmx-d-"+vv.lbl), vv.ic, vv.lbl+" Disabled", actions.ButtonProps{Variant: vv.vr, Disabled: true})
						})
					})
				}
			})
		}, data.CardProps{Variant: data.CardFlat, IndexLabel: "ALL VARIANTS MATRIX", HeaderNote: "ICON ONLY · 4 × 2"})

		a.variantBlockBind(c, t, "ib-toggle", "TOGGLEBUTTON · 工具栏切换按钮", "actions.ToggleButton(c, lucide.Code(), \"Toggle code\", &open)", func() {
			ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
				actions.ToggleButton(c.Key("tgb-a"), lucide.Code(), "Code", &a.toggleDemoA, actions.ButtonProps{Disabled: a.iconBtnDis})
				actions.ToggleButton(c.Key("tgb-b"), lucide.SlidersHorizontal(), "Controls", &a.toggleDemoB, actions.ButtonProps{Disabled: a.iconBtnDis})
			})
		}, func() {
			controlRow(c, t, "禁用状态", func() {
				forms.Switch(c.Key("tgb-dis"), "", &a.iconBtnDis)
			})
		})

		code := fmt.Sprintf("actions.IconButton(c, %s, %q, actions.ButtonProps{Variant: actions.Primary", cur.code, cur.name)
		if a.iconBtnDis {
			code += ", Disabled: true"
		}
		code += "})"
		a.variantBlockBind(c, t, "ib-play", "ICONBUTTON · 交互预览", code, func() {
			ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
				actions.IconButton(c.Key("ibp-p"), cur.fn(), cur.name+" Primary", actions.ButtonProps{Variant: actions.Primary, Disabled: a.iconBtnDis})
				actions.IconButton(c.Key("ibp-s"), cur.fn(), cur.name+" Secondary", actions.ButtonProps{Variant: actions.Secondary, Disabled: a.iconBtnDis})
				actions.IconButton(c.Key("ibp-g"), cur.fn(), cur.name+" Ghost", actions.ButtonProps{Variant: actions.Ghost, Disabled: a.iconBtnDis})
				actions.IconButton(c.Key("ibp-d"), cur.fn(), cur.name+" Danger", actions.ButtonProps{Variant: actions.Danger, Disabled: a.iconBtnDis})
			})
		}, func() {
			ui.Column(c).FillWidth().Gap(t.Space(1.5)).Padding(0, 0, t.Space(2), 0).Children(func() {
				ui.Text(c, "图标").Font(t.Typography.Sans).FontSize(12).FontWeight(500).TextColor(pal.TextMuted)
				ui.Row(c).FillWidth().Wrap().Gap(t.Space(1)).Children(func() {
					for i, ch := range iconChoices {
						if actions.Button(c.Key("ibc-"+ch.name), ch.name, actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: a.iconBtnIdx == i}).Clicked() {
							a.iconBtnIdx = i
						}
					}
				})
			})
			controlRow(c, t, "禁用状态", func() {
				forms.Switch(c.Key("ib-dis"), "", &a.iconBtnDis)
			})
		})

	case "select":
		opts := []forms.SelectOption{
			{Value: "cobalt", Label: "Cobalt Blue · 钴蓝"},
			{Value: "pine", Label: "Pine Green · 松绿"},
			{Value: "ochre", Label: "Ochre · 赭黄"},
			{Value: "disabled", Label: "Archived · 已归档", Disabled: true},
		}
		data.Card(c, func() {
			v1, v2, v3, v4 := "cobalt", "pine", "ochre", "cobalt"
			ui.Column(c).FillWidth().Gap(t.Space(2.5)).Children(func() {
				forms.Select(c, "mx-sel-d", &v1, opts)
				forms.Select(c, "mx-sel-w", &v2, opts, forms.SelectProps{State: forms.StateWarning})
				forms.Select(c, "mx-sel-e", &v3, opts, forms.SelectProps{State: forms.StateError})
				forms.Select(c, "mx-sel-x", &v4, opts, forms.SelectProps{Disabled: true})
			})
		}, data.CardProps{Variant: data.CardFlat, IndexLabel: "ALL STATES MATRIX", HeaderNote: "4 STATES"})
		code := `forms.Select(c, "accent", &val, options, forms.SelectProps{Placeholder: "选择主题色"})`
		a.variantBlockBind(c, t, "select-play", "SELECT · 下拉选择器", code, func() {
			forms.Select(c, "pv-sel", &a.selectVal, opts, forms.SelectProps{
				Placeholder: "选择主题色",
				Disabled:    a.selectDis,
				State:       a.selectState,
			})
		}, func() {
			controlRow(c, t, "禁用状态", func() { forms.Switch(c.Key("sel-dis"), "", &a.selectDis) })
			ui.Row(c).FillWidth().Gap(4).Children(func() {
				if actions.Button(c.Key("ss-d"), "默认", actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: a.selectState == forms.StateDefault}).Clicked() {
					a.selectState = forms.StateDefault
				}
				if actions.Button(c.Key("ss-w"), "警告", actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: a.selectState == forms.StateWarning}).Clicked() {
					a.selectState = forms.StateWarning
				}
				if actions.Button(c.Key("ss-e"), "错误", actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: a.selectState == forms.StateError}).Clicked() {
					a.selectState = forms.StateError
				}
			})
		})

	case "radio":
		opts := []forms.RadioOption{
			{Value: "light", Label: "亮色 · Neutral Paper"},
			{Value: "dark", Label: "暗色 · Carbon Charcoal"},
			{Value: "auto", Label: "跟随系统（禁用示例）", Disabled: true},
		}
		a.variantBlockBind(c, t, "radio-main", "RADIOGROUP · 单选框组", "forms.RadioGroup(c, &val, options)", func() {
			forms.RadioGroup(c, &a.radioVal, opts)
		}, nil)
		a.variantBlockBind(c, t, "radio-h", "RADIOGROUP · 横向排布", "forms.RadioGroup(c, &val, options, forms.RadioGroupProps{Horizontal: true})", func() {
			forms.RadioGroup(c, &a.radioVal, opts, forms.RadioGroupProps{Horizontal: true})
		}, nil)

	case "textarea":
		data.Card(c, func() {
			tDef, tWrn, tErr, tDis := "正常多行内容", "警告提示内容", "校验失败内容", "已禁用多行输入"
			ui.Column(c).FillWidth().Gap(t.Space(2.5)).Children(func() {
				forms.Textarea(c.Key("ta-d"), &tDef, forms.TextareaProps{MinHeight: 68})
				forms.Textarea(c.Key("ta-w"), &tWrn, forms.TextareaProps{MinHeight: 68, State: forms.StateWarning})
				forms.Textarea(c.Key("ta-e"), &tErr, forms.TextareaProps{MinHeight: 68, State: forms.StateError})
				forms.Textarea(c.Key("ta-x"), &tDis, forms.TextareaProps{MinHeight: 68, Disabled: true})
			})
		}, data.CardProps{Variant: data.CardFlat, IndexLabel: "ALL STATES MATRIX", HeaderNote: "4 STATES"})
		a.variantBlockBind(c, t, "ta-main", "TEXTAREA · 多行输入", `forms.Textarea(c, &note, forms.TextareaProps{Placeholder: "输入说明..."})`, func() {
			forms.Textarea(c, &a.textareaVal, forms.TextareaProps{Placeholder: "输入说明..."})
		}, nil)

	case "accordion":
		code := fmt.Sprintf("data.Accordion(c, items, data.AccordionProps{Borderless: %v})", a.accNoBorder)
		a.variantBlockBind(c, t, "acc-main", "ACCORDION · 折叠面板", code, func() {
			data.Accordion(c, []data.AccordionItem{
				{Title: "视觉原则 · Flat Paper Stack", Open: &a.accOpenA, Body: func() {
					ui.Text(c, "普通卡片/按钮/输入框零投影；仅浮层使用垂直向下 IGN 渐隐阴影。").FontSize(13).TextColor(pal.TextMuted)
				}},
				{Title: "组件 API · Props 结构体", Open: &a.accOpenB, Body: func() {
					ui.Text(c, "全库统一可选尾参 props ...XxxProps，直接返回原生 ui.Element。").FontSize(13).TextColor(pal.TextMuted)
				}},
			}, data.AccordionProps{Borderless: a.accNoBorder})
		}, func() {
			controlRow(c, t, "隐藏外边框", func() { forms.Switch(c.Key("acc-nb"), "", &a.accNoBorder) })
		})

	case "segmented":
		a.variantBlockBind(c, t, "seg-main", "SEGMENTED · 分段切换", `navigation.Segmented(c, &idx, []string{"Day", "Week", "Month"})`, func() {
			navigation.Segmented(c, &a.segIdx, []string{"Day", "Week", "Month", "Year"})
		}, nil)

	case "popover":
		a.variantBlockBind(c, t, "pop-main", "POPOVER · 锚点悬浮面板", "overlay.Popover(c, anchor, &open, body)", func() {
			anchor := actions.Button(c.Key("pop-trig"), "打开 Popover", actions.ButtonProps{Variant: actions.Secondary})
			if anchor.Clicked() {
				a.popOpen = !a.popOpen
			}
			overlay.Popover(c, anchor, &a.popOpen, func() {
				ui.Text(c, "悬浮面板").Font(t.Typography.Sans).FontSize(13).FontWeight(600).TextColor(pal.Text)
				ui.Text(c, "基于原生 ui.PopoverBase，自动锚点定位与 Esc 关闭。").FontSize(12).TextColor(pal.TextMuted)
				actions.Button(c.Key("pop-ok"), "知道了", actions.ButtonProps{Variant: actions.Primary, Compact: true})
			}, overlay.PopoverProps{Width: 260})
		}, nil)

	case "menu":
		a.variantBlockBind(c, t, "menu-main", "MENU · 动作下拉菜单", `overlay.Menu(c, &open, "更多操作", items)`, func() {
			ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
				overlay.Menu(c, &a.menuOpen, "更多操作", []overlay.MenuItem{
					{Label: "复制", Icon: lucide.Copy(), Shortcut: "⌘C", OnClick: func() { a.menuLast = "复制" }},
					{Label: "设置", Icon: lucide.Settings(), Shortcut: "⌘,", OnClick: func() { a.menuLast = "设置" }},
					{Separator: true},
					{Label: "删除（禁用）", Icon: lucide.Trash2(), Disabled: true},
					{Label: "永久删除", Icon: lucide.Trash2(), Danger: true, OnClick: func() { a.menuLast = "永久删除" }},
				})
				if a.menuLast != "" {
					ui.Text(c, "Last: "+a.menuLast).Font(t.Typography.Mono).FontSize(11).TextColor(pal.TextMuted)
				}
			})
		}, nil)

	case "slider":
		data.Card(c, func() {
			v1, v2 := float32(0.35), float32(0.75)
			forms.Slider(c, "mx-s1", &v1, forms.SliderProps{Label: "NORMAL"})
			forms.Slider(c, "mx-s2", &v2, forms.SliderProps{Label: "LOCKED", Disabled: true})
		}, data.CardProps{Variant: data.CardFlat, IndexLabel: "ALL VARIANTS MATRIX"})
		code := `forms.Slider(c, "gain", &val, forms.SliderProps{Label: "GAIN"`
		if a.sliderDis {
			code += ", Disabled: true"
		}
		code += "})"
		a.variantBlockBind(c, t, "slider-play", "SLIDER · 实色克制滑块", code, func() {
			forms.Slider(c, "pv-sl", &a.sliderVal, forms.SliderProps{Label: "GAIN", Disabled: a.sliderDis})
		}, func() {
			controlRow(c, t, "禁用状态", func() {
				forms.Switch(c.Key("sl-dis"), "", &a.sliderDis)
			})
		})

	case "progress":
		data.Card(c, func() {
			data.Progress(c, 0.35, data.ProgressProps{Label: "Accent", ShowPercent: true})
			data.Progress(c, 0.68, data.ProgressProps{Label: "Scanning Dither Beam", ShowPercent: true, Scan: true})
			data.Progress(c, 0.85, data.ProgressProps{Label: "Success", Tone: data.ProgressSuccess, ShowPercent: true})
			data.Progress(c, 0.55, data.ProgressProps{Label: "Danger", Tone: data.ProgressDanger, ShowPercent: true})
		}, data.CardProps{Variant: data.CardFlat, IndexLabel: "ALL VARIANTS MATRIX"})
		code := fmt.Sprintf("data.Progress(c, %.2f, data.ProgressProps{Label: \"Indexing\", ShowPercent: %v, ShowTicks: %v, Scan: %v})", a.progVal, a.progPct, a.progTicks, a.progScan)
		a.variantBlockBind(c, t, "prog-play", "PROGRESS · 垂直半调扫描光条", code, func() {
			data.Progress(c, a.progVal, data.ProgressProps{
				Label:       "Indexing",
				Height:      14,
				ShowPercent: a.progPct,
				ShowTicks:   a.progTicks,
				Scan:        a.progScan,
			})
		}, func() {
			forms.Slider(c, "pr-val", &a.progVal, forms.SliderProps{Label: "VAL"})
			controlRow(c, t, "显示百分比", func() { forms.Switch(c.Key("pr-pct"), "", &a.progPct) })
			controlRow(c, t, "显示刻度", func() { forms.Switch(c.Key("pr-tck"), "", &a.progTicks) })
			controlRow(c, t, "半调扫描光条", func() { forms.Switch(c.Key("pr-scn"), "", &a.progScan) })
		})

	case "banner":
		code := fmt.Sprintf("data.DisplayBanner(c, \"MYGO-INK\", data.DisplayBannerProps{\n\tSubtitle: \"DECORATIVE PRINT PLATE · CLICKED %d\",\n\tAction:   \"ENTER →\",\n})", a.bannerClicks)
		a.variantBlockBind(c, t, "banner-main", "DISPLAY BANNER · 无边框装饰横幅", code, func() {
			data.DisplayBanner(c, "MYGO-INK", data.DisplayBannerProps{
				Subtitle: fmt.Sprintf("DECORATIVE PRINT PLATE · CLICKED %d", a.bannerClicks),
				Action:   "ENTER →",
				OnAction: func() { a.bannerClicks++ },
			})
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
		a.variantBlockBind(c, t, "poster-play", "DYNAMIC DOT MATRIX · 任意图片实时着色器", code, func() {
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
					if actions.Button(c.Key("pm-"+m.lbl), m.lbl, actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: a.posterMode == m.val}).Clicked() {
						a.posterMode = m.val
					}
				}
			})
			forms.Slider(c, "ps-cell", &a.posterCell, forms.SliderProps{Label: "CELL", Min: 1, Max: 5, ValueText: fmt.Sprintf("%.1fpx", a.posterCell)})
			forms.Slider(c, "ps-str", &a.posterStr, forms.SliderProps{Label: "STR"})
			forms.Slider(c, "ps-sat", &a.posterSat, forms.SliderProps{Label: "SAT", Max: 1.6})
			forms.Slider(c, "ps-con", &a.posterCon, forms.SliderProps{Label: "CON", Min: 0.6, Max: 1.8})
		})

	case "input":
		data.Card(c, func() {
			sPlain, sPre, sSrc, sClr, sWrn, sErr, sDis := "默认无前缀", "带前缀示例", "带搜索图标", "带清空按钮", "警告状态", "错误状态", "已禁用"
			ui.Column(c).FillWidth().Gap(t.Space(2.5)).Children(func() {
				forms.Input(c.Key("mx-ip"), &sPlain, forms.InputProps{Placeholder: "请输入内容..."})
				forms.Input(c.Key("mx-ipr"), &sPre, forms.InputProps{Prefix: "KEY"})
				forms.Input(c.Key("mx-is"), &sSrc, forms.InputProps{ShowSearch: true, Clearable: true})
				forms.Input(c.Key("mx-ic"), &sClr, forms.InputProps{Prefix: "TAG", ShowSearch: true, Clearable: true})
				forms.Input(c.Key("mx-iw"), &sWrn, forms.InputProps{Prefix: "WRN", State: forms.StateWarning})
				forms.Input(c.Key("mx-ie"), &sErr, forms.InputProps{Prefix: "ERR", State: forms.StateError})
				forms.Input(c.Key("mx-ix"), &sDis, forms.InputProps{Prefix: "DIS", Disabled: true})
			})
		}, data.CardProps{Variant: data.CardFlat, IndexLabel: "COMMON COMBINATIONS", HeaderNote: "7 CASES"})
		code := fmt.Sprintf("forms.Input(c, &val, forms.InputProps{\n\tPlaceholder: \"搜索组件...\",\n\tPrefix:      %q,\n\tShowSearch:  %v,\n\tClearable:   %v,\n\tDisabled:    %v,\n})", a.inpPrefix, a.inpSearch, a.inpClearable, a.inpDisabled)
		a.variantBlockBind(c, t, "inp-main", "INPUT · 白底输入框", code, func() {
			forms.Input(c, &a.inpText, forms.InputProps{
				Placeholder: "搜索组件...",
				Prefix:      a.inpPrefix,
				ShowSearch:  a.inpSearch,
				Clearable:   a.inpClearable,
				Disabled:    a.inpDisabled,
				State:       a.inpState,
			})
		}, func() {
			controlRow(c, t, "搜索图标", func() { forms.Switch(c.Key("in-src"), "", &a.inpSearch) })
			controlRow(c, t, "可清空", func() { forms.Switch(c.Key("in-clr"), "", &a.inpClearable) })
			controlRow(c, t, "禁用状态", func() { forms.Switch(c.Key("in-dis"), "", &a.inpDisabled) })
			ui.Row(c).FillWidth().Gap(4).Children(func() {
				if actions.Button(c.Key("is-d"), "默认", actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: a.inpState == forms.StateDefault}).Clicked() {
					a.inpState = forms.StateDefault
				}
				if actions.Button(c.Key("is-w"), "警告", actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: a.inpState == forms.StateWarning}).Clicked() {
					a.inpState = forms.StateWarning
				}
				if actions.Button(c.Key("is-e"), "错误", actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: a.inpState == forms.StateError}).Clicked() {
					a.inpState = forms.StateError
				}
			})
		})

	case "controls":
		code := "forms.Checkbox(c, \"启用纸纹\", &chk)\nforms.Switch(c, \"暗色模式\", &tog)"
		a.variantBlockBind(c, t, "ctrl-main", "CHECKBOX & SWITCH", code, func() {
			forms.Checkbox(c.Key("st-chk"), "启用 1.5px 有序抖动底纹", &a.chkVal, forms.CheckProps{Disabled: a.ctrlDisabled})
			forms.Switch(c.Key("st-tog"), "启用全局纸纹叠加", &a.togVal, forms.CheckProps{Disabled: a.ctrlDisabled})
		}, func() {
			controlRow(c, t, "禁用状态", func() { forms.Switch(c.Key("ct-dis"), "", &a.ctrlDisabled) })
		})

	case "card":
		data.Card(c, func() {
			ui.Row(c).FillWidth().Gap(t.Space(3)).Children(func() {
				data.Card(c, func() {
					ui.Text(c, "扁平主卡（v2.0 零投影）。").FontSize(12).TextColor(pal.TextMuted)
				}, data.CardProps{IndexLabel: "ELEVATED", Selected: a.cardSelected}).Grow(1)
				data.Card(c, func() {
					ui.Text(c, "凹槽背景容器。").FontSize(12).TextColor(pal.TextMuted)
				}, data.CardProps{Variant: data.CardSunken, IndexLabel: "SUNKEN"}).Grow(1)
				data.Card(c, func() {
					ui.Text(c, "钴蓝强调卡。").FontSize(12).TextColor(pal.AccentText)
				}, data.CardProps{Variant: data.CardAccent, IndexLabel: "ACCENT"}).Grow(1)
			})
		}, data.CardProps{Variant: data.CardFlat, IndexLabel: "ALL VARIANTS MATRIX"})
		a.variantBlockBind(c, t, "card-sel", "CARD · 选中态", `data.Card(c, body, data.CardProps{IndexLabel: "DOC-01", Selected: true})`, func() {
			data.Card(c, func() {
				ui.Text(c, "选中态使用 2px 钴蓝实线描边。").FontSize(13).TextColor(pal.TextMuted)
			}, data.CardProps{IndexLabel: "DOC-01", Selected: a.cardSelected})
		}, func() {
			controlRow(c, t, "选中态", func() { forms.Switch(c.Key("cd-sel"), "", &a.cardSelected) })
		})

	case "badge":
		a.variantBlockBind(c, t, "badge-all", "BADGE & STAMP · 全部变体", "data.Badge(c, \"TAG\")\ndata.Badge(c, \"PROOFED\", data.BadgeProps{Variant: data.BadgeStamp})", func() {
			ui.Row(c).Gap(t.Space(2.5)).Wrap().AlignItems(ui.Center).Children(func() {
				data.Badge(c, "TAG")
				data.Badge(c, "INVERSE", data.BadgeProps{Variant: data.BadgeInverse})
				data.Badge(c, "PROOFED", data.BadgeProps{Variant: data.BadgeStamp})
				data.Badge(c, "OK", data.BadgeProps{Variant: data.BadgeSuccess})
				data.Badge(c, "WARN", data.BadgeProps{Variant: data.BadgeWarning})
				data.Badge(c, "ERR", data.BadgeProps{Variant: data.BadgeDanger})
			})
		}, nil)

	case "divider":
		a.variantBlockBind(c, t, "div-all", "DIVIDER · 全部样式", `data.Divider(c, data.DividerProps{Style: data.DividerPerforated, Label: "SECTION"})`, func() {
			data.Divider(c)
			data.Divider(c, data.DividerProps{Style: data.DividerDashed})
			data.Divider(c, data.DividerProps{Style: data.DividerPerforated})
			data.Divider(c, data.DividerProps{Label: "SECTION 01"})
		}, nil)

	case "tabs":
		items := []navigation.TabItem{
			{Label: "Overview", Code: "01"},
			{Label: "Tokens", Code: "02"},
			{Label: "Motion", Code: "03"},
		}
		a.variantBlockBind(c, t, "tabs-main", "TABS · 索引页签", "navigation.Tabs(c, items, &selected)", func() {
			navigation.Tabs(c, items, &a.tabIdx)
			ui.Text(c, fmt.Sprintf("Active tab: %s", items[a.tabIdx].Label)).Font(t.Typography.Mono).FontSize(11).TextColor(pal.TextMuted)
		}, nil)

	case "modal":
		a.variantBlockBind(c, t, "mod-main", "MODAL · 浮层最高档 ElevationLG", `overlay.Modal(c, &open, body, overlay.ModalProps{Title: "确认", ShowClose: true})`, func() {
			if actions.Button(c.Key("open-mod"), "打开 Modal", actions.ButtonProps{Variant: actions.Primary, Icon: lucide.Layers()}).Clicked() {
				a.modalOpen = true
			}
		}, nil)

	case "drawer":
		a.variantBlockBind(c, t, "drw-main", "DRAWER · 贴边抽屉 ElevationLG", `overlay.Drawer(c, &open, body, overlay.DrawerProps{Title: "检查", Side: overlay.DrawerLeft})`, func() {
			ui.Row(c).Gap(t.Space(2.5)).Children(func() {
				if actions.Button(c.Key("open-drw-r"), "打开右侧 Drawer", actions.ButtonProps{Variant: actions.Primary}).Clicked() {
					a.drawerLeft = false
					a.drawerOpen = true
				}
				if actions.Button(c.Key("open-drw-l"), "打开左侧 Drawer").Clicked() {
					a.drawerLeft = true
					a.drawerOpen = true
				}
			})
		}, nil)

	case "tooltip":
		a.variantBlockBind(c, t, "tip-main", "TOOLTIP · ElevationSM 提示签", `overlay.TooltipCard(c, "⌘K · Command Palette")`, func() {
			overlay.TooltipCard(c, "⌘K · Command Palette")
		}, nil)

	case "alert":
		a.variantBlockBind(c, t, "alt-main", "ALERT · 全包围语义提醒", `feedback.Alert(c, "设计规范已更新", feedback.AlertProps{Title: "Notice", Tone: feedback.ToneSuccess, Dismissible: true})`, func() {
			if a.alertVisible {
				feedback.Alert(c.Key("a-s"), "设计规范已同步至 v2.0", feedback.AlertProps{
					Title:       "已更新",
					Tone:        feedback.ToneSuccess,
					Dismissible: true,
					OnDismiss:   func() { a.alertVisible = false },
				})
			} else if actions.Button(c.Key("a-re"), "恢复 Alert").Clicked() {
				a.alertVisible = true
			}
			feedback.Alert(c.Key("a-w"), "请勿在暗色模式下使用纯白外边框", feedback.AlertProps{Tone: feedback.ToneWarning})
			feedback.Alert(c.Key("a-d"), "连接远程索引服务失败", feedback.AlertProps{Tone: feedback.ToneDanger})
		}, nil)

	case "surface":
		grainOn := true
		grainOff := false
		statusLabel := "全局纸纹已开启（默认）"
		if !a.grainOn {
			statusLabel = "全局纸纹已关闭"
		}
		a.variantBlockBind(c, t, "surf-global", "SURFACE · 全局纸纹开关", "data.Surface(c, func() {\n\t// 应用主内容\n}, data.SurfaceProps{Tokens: &t})", func() {
			data.Surface(c, func() {
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Padding(t.Space(4)).Children(func() {
					ui.Column(c).Gap(t.Space(1)).Children(func() {
						ui.Text(c, "纸纹背景（Surface）").FontSize(14).Bold().TextColor(pal.Text)
						ui.Text(c, statusLabel).Font(t.Typography.Mono).FontSize(11).TextColor(pal.TextMuted)
					})
					forms.Switch(c.Key("surf-global-grain"), "", &a.grainOn)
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
			controlRow(c, t, "全局纸纹", func() { forms.Switch(c.Key("surf-ctl-grain"), "", &a.grainOn) })
		})

	case "vfx-texture":
		a.variantBlockBind(c, t, "vfx-tex", "TEXTURE · 程序化网点与底纹", `vfx.Texture(c, fn, vfx.TextureProps{Variant: vfx.TextureHalftone, Color: pal.Text, Density: 0.32, Spacing: 3.2})`, func() {
			ui.Row(c).FillWidth().Gap(t.Space(3)).Children(func() {
				texCard := func(label string, p vfx.TextureProps) {
					ui.Column(c).Grow(1).Gap(t.Space(1.5)).Children(func() {
						vfx.Texture(c, nil, p).FillWidth().Height(88).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
						ui.Text(c, label).Font(t.Typography.Mono).FontSize(11).TextColor(pal.TextMuted)
					})
				}
				texCard("Halftone", vfx.TextureProps{Variant: vfx.TextureHalftone, Color: pal.Text, Density: a.vfxTexDens, Spacing: a.vfxTexSpace, Background: pal.Surface})
				texCard("Fused", vfx.TextureProps{Variant: vfx.TextureFused, Color: pal.Text, Density: a.vfxTexDens + 0.18, Spacing: a.vfxTexSpace, Background: pal.Surface})
				texCard("Risograph", vfx.TextureProps{Variant: vfx.TextureRisograph, Color: pal.Accent, GrainAmount: 0.045})
				texCard("DotField", vfx.TextureProps{Variant: vfx.TextureDotField, Color: pal.Text, CellSize: 1.5, Seed: 7, Background: pal.Surface})
			})
		}, func() {
			controlRow(c, t, "密度", func() {
				forms.Slider(c.Key("vfx-tex-d"), "", &a.vfxTexDens, forms.SliderProps{Min: 0.08, Max: 0.72}).Width(140)
			})
			controlRow(c, t, "间距", func() {
				forms.Slider(c.Key("vfx-tex-s"), "", &a.vfxTexSpace, forms.SliderProps{Min: 2.0, Max: 6.0}).Width(140)
			})
		})

	case "vfx-gradient":
		a.variantBlockBind(c, t, "vfx-grad", "GRADIENT · BAYER 4×4 有序抖动渐变", `vfx.Gradient(c, fn, vfx.GradientProps{Mode: vfx.GradientLinearRight, ColorA: pal.Surface, ColorB: pal.Accent, Levels: 6})`, func() {
			ui.Row(c).FillWidth().Gap(t.Space(3)).Children(func() {
				gradCard := func(label string, mode vfx.GradientMode, colA, colB ui.Color) {
					ui.Column(c).Grow(1).Gap(t.Space(1.5)).Children(func() {
						vfx.Gradient(c, nil, vfx.GradientProps{Mode: mode, ColorA: colA, ColorB: colB, CellSize: 1.5, Levels: a.vfxGradLvl}).FillWidth().Height(88).BorderWidth(t.Metrics.BorderDefault).BorderColor(pal.Border)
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
				forms.Slider(c.Key("vfx-gr-l"), "", &a.vfxGradLvl, forms.SliderProps{Min: 2, Max: 12}).Width(140)
			})
		})

	case "vfx-shadow":
		a.variantBlockBind(c, t, "vfx-sh", "SHADOW · 单遍阴影容器", `vfx.Shadow(c, fn, vfx.ShadowProps{Variant: vfx.ShadowBloom, OffsetY: 6, Spread: 14, Color: pal.ShadowSM, Fill: pal.Surface, BorderColor: pal.Border, BorderWidth: 1.5})`, func() {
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
						Spread:      a.vfxShSpread,
						Density:     a.vfxShDens,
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
				forms.Slider(c.Key("vfx-sh-sp"), "", &a.vfxShSpread, forms.SliderProps{Min: 4, Max: 28}).Width(140)
			})
			controlRow(c, t, "密度", func() {
				forms.Slider(c.Key("vfx-sh-d"), "", &a.vfxShDens, forms.SliderProps{Min: 0.2, Max: 1.0}).Width(140)
			})
		})

	case "vfx-filter":
		modeIdx := int(a.vfxFilMode)
		a.variantBlockBind(c, t, "vfx-fil", "FILTER · 子树后处理滤镜", `vfx.Filter(c, fn, vfx.FilterProps{Mode: vfx.StylizeBayer, CellSize: 1.5, Strength: 1, Levels: 4, Saturation: 0, Contrast: 1.2, DarkColor: pal.Text, LightColor: pal.Surface})`, func() {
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
				Mode:       a.vfxFilMode,
				CellSize:   a.vfxFilCell,
				Strength:   0.78,
				Levels:     4,
				Saturation: a.vfxFilSat,
				Desaturate: a.vfxFilSat <= 0.01,
				Contrast:   1.18,
				DarkColor:  pal.Text,
				LightColor: pal.Surface,
			}).FillWidth()
		}, func() {
			controlRow(c, t, "模式", func() {
				if navigation.Segmented(c.Key("vfx-fil-mode"), &modeIdx, []string{"原图", "Bayer", "半调", "圆点"}).Changed() {
					a.vfxFilMode = vfx.StylizeMode(modeIdx)
				}
			})
			controlRow(c, t, "饱和度", func() {
				forms.Slider(c.Key("vfx-fil-sat"), "", &a.vfxFilSat, forms.SliderProps{Min: 0, Max: 1.5}).Width(140)
			})
			controlRow(c, t, "像素", func() {
				forms.Slider(c.Key("vfx-fil-cell"), "", &a.vfxFilCell, forms.SliderProps{Min: 1.0, Max: 3.5}).Width(140)
			})
		})

	case "toast":
		a.variantBlockBind(c, t, "tst-main", "TOAST · ElevationMD 浮层通知", `feedback.Toast(c, "已写入工作区", feedback.ToastProps{Code: "SAVED", Tone: feedback.ToneSuccess, Closable: true})`, func() {
			if a.toastVisible {
				feedback.Toast(c.Key("t-ok"), "设计规范变更已写入本地工作区", feedback.ToastProps{
					Code:     "SAVED",
					Tone:     feedback.ToneSuccess,
					Closable: true,
					OnClose:  func() { a.toastVisible = false },
				})
			} else if actions.Button(c.Key("t-re"), "显示 Toast", actions.ButtonProps{Variant: actions.Primary}).Clicked() {
				a.toastVisible = true
			}
			feedback.Toast(c.Key("t-er"), "无法连接远程索引服务", feedback.ToastProps{Code: "ERROR", Tone: feedback.ToneDanger})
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
