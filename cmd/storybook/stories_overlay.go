package main

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/overlay"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func drawerSideName(s overlay.DrawerSide) string {
	if s == overlay.DrawerLeft {
		return "overlay.DrawerLeft"
	}
	return "overlay.DrawerRight"
}

func overlayStories() []storyModule {
	modalOpen := false
	modalTitle := "确认归档当前校样"
	modalIndex := "DIALOG · ELEVATION LG"
	modalWidth := float32(480)
	modalShowClose := true
	modalClearCache := true

	drawerOpen := false
	drawerLeft := false
	drawerTitle := "组件检查抽屉"
	drawerIndex := "DRAWER · ELEVATION LG"
	drawerWidth := float32(380)
	drawerProgress := float32(0.66)

	tipText := "⌘K · Command Palette"

	popOpen := false
	popWidth := float32(260)

	menuOpen := false
	menuLast := ""
	menuTrigger := "更多操作"
	menuMinWidth := float32(200)

	exModalOpen := false
	exDrawerOpen := false
	exPopOpen := false
	exMenuOpen := false

	modalCode := func() string {
		fields := []string{
			snippetField("Title", snippetQuote(modalTitle)),
		}
		if modalIndex != "" {
			fields = append(fields, snippetField("IndexLabel", snippetQuote(modalIndex)))
		}
		if modalWidth != 480 {
			fields = append(fields, snippetField("Width", snippetFloat(modalWidth)))
		}
		if modalShowClose {
			fields = append(fields, "ShowClose: true")
		}
		return snippetCall("overlay.Modal(c, &open, body", "overlay.ModalProps", fields...)
	}

	drawerCode := func() string {
		fields := []string{
			snippetField("Title", snippetQuote(drawerTitle)),
		}
		if drawerIndex != "" {
			fields = append(fields, snippetField("IndexLabel", snippetQuote(drawerIndex)))
		}
		if drawerWidth != 380 {
			fields = append(fields, snippetField("Width", snippetFloat(drawerWidth)))
		}
		if drawerLeft {
			fields = append(fields, snippetField("Side", drawerSideName(overlay.DrawerLeft)))
		}
		return snippetCall("overlay.Drawer(c, &open, body", "overlay.DrawerProps", fields...)
	}

	tipCode := func() string {
		if tipText == "⌘K · Command Palette" {
			return "overlay.TooltipCard(c, \"⌘K · Command Palette\")"
		}
		return "overlay.TooltipCard(c, " + snippetQuote(tipText) + ")"
	}

	popCode := func() string {
		fields := []string{}
		if popWidth != 260 {
			fields = append(fields, snippetField("Width", snippetFloat(popWidth)))
		}
		return snippetCall("overlay.Popover(c, anchor, &open, body", "overlay.PopoverProps", fields...)
	}

	menuCode := func() string {
		fields := []string{"MinWidth: " + snippetFloat(menuMinWidth)}
		return snippetCall("overlay.Menu(c, &open, "+snippetQuote(menuTrigger)+", items", "overlay.MenuProps", fields...)
	}

	menuItems := func() []overlay.MenuItem {
		return []overlay.MenuItem{
			{Label: "复制", Icon: lucide.Copy(), Shortcut: "⌘C", OnClick: func() { menuLast = "复制" }},
			{Label: "设置", Icon: lucide.Settings(), Shortcut: "⌘,", OnClick: func() { menuLast = "设置" }},
			{Separator: true},
			{Label: "删除（禁用）", Icon: lucide.Trash2(), Disabled: true},
			{Label: "永久删除", Icon: lucide.Trash2(), Danger: true, OnClick: func() { menuLast = "永久删除" }},
		}
	}

	return []storyModule{
		{
			ID:       "modal",
			Category: "OVERLAY",
			Name:     "Modal",
			Pkg:      "ink/overlay",
			Summary:   "Centered modal dialog using the highest overlay tier ElevationLG (y+10, spread 24) with Escape and backdrop dismissal.",
			SummaryZH: "居中模态对话框，使用浮层最高档 ElevationLG（y+10, spr 24），支持 Esc 与遮罩点击关闭。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "mod-main", modalCode, func() {
					modalTitle = "确认归档当前校样"
					modalIndex = "DIALOG · ELEVATION LG"
					modalWidth = 480
					modalShowClose = true
					modalClearCache = true
				}, func() {
					controlRow(c, t, "Title", func() {
						forms.Input(c, &modalTitle, forms.InputProps{Placeholder: "Dialog title"})
					})
					controlRow(c, t, "IndexLabel", func() {
						forms.Input(c, &modalIndex, forms.InputProps{Placeholder: "DIALOG · ELEVATION LG"})
					})
					controlRow(c, t, "Width", func() {
						forms.Slider(c, "md-w", &modalWidth, forms.SliderProps{Min: 320, Max: 720, ValueText: snippetFloat(modalWidth) + "px"})
					})
					controlSwitch(c, t, "ShowClose", "md-sc", &modalShowClose)
					controlRow(c, t, "Body Checkbox", func() {
						forms.Checkbox(c.Key("m-chk"), "同时清空本地临时缓存", &modalClearCache)
					})
				}, func() {
					if actions.Button(c.Key("open-mod"), "打开 Modal", actions.ButtonProps{
						Variant: actions.Primary,
						Icon:    lucide.Layers(),
					}).Clicked() {
						modalOpen = true
					}
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "modal-matrix", `overlay.Modal(c, &open, body, overlay.ModalProps{
	Title:      "确认归档当前校样",
	IndexLabel: "DIALOG · ELEVATION LG",
	ShowClose:  true,
	Footer: func() {
		actions.Button(c, "取消")
		actions.Button(c, "确认归档", actions.ButtonProps{Variant: actions.Primary})
	},
})`, 2, []matrixCell{
					{"Dialog · 480px", func() {
						if actions.Button(c.Key("mx-mod-open"), "打开默认 Modal", actions.ButtonProps{Variant: actions.Secondary}).Clicked() {
							exModalOpen = true
						}
					}},
					{"Dialog · 360px + Close", func() {
						if actions.Button(c.Key("mx-mod-open2"), "打开窄 Modal", actions.ButtonProps{Variant: actions.Ghost, Compact: true}).Clicked() {
							exModalOpen = true
						}
					}},
				})

				host.exampleCard(c, t, "modal-confirm", tr(c, "MODAL · Archive confirmation", "MODAL · 确认归档"), `overlay.Modal(c, &open, func() {
	ui.Text(c, "使用 ElevationLG 垂直 IGN 渐隐阴影").TextColor(pal.TextMuted)
	forms.Checkbox(c, "同时清空本地临时缓存", &clearCache)
}, overlay.ModalProps{
	Title:      "确认归档当前校样",
	IndexLabel: "DIALOG · ELEVATION LG",
	ShowClose:  true,
	Footer: func() {
		actions.Button(c, "取消")
		actions.Button(c, "确认归档", actions.ButtonProps{Variant: actions.Primary})
	},
})`, func() {
					if actions.Button(c.Key("ex-mod-open"), "打开确认对话框", actions.ButtonProps{Variant: actions.Primary}).Clicked() {
						modalOpen = true
					}
				})
				_ = pal
			},
			RenderOverlay: func(c *ui.Context, _ *storybookApp, t theme.Tokens) {
				pal := t.Palette
				overlay.Modal(c, &modalOpen, func() {
					ui.Text(c, "使用 ElevationLG（y+10, spread 24, 0.85px 亚像素 IGN 渐隐阴影），支持 Esc 及点击遮罩关闭。").
						Font(t.Typography.Sans).FontSize(t.Typography.BodySize).LineHeight(1.5).TextColor(pal.TextMuted)
					forms.Checkbox(c.Key("m-chk"), "同时清空本地临时缓存", &modalClearCache)
				}, overlay.ModalProps{
					Title:      modalTitle,
					IndexLabel: modalIndex,
					Width:      modalWidth,
					ShowClose:  modalShowClose,
					Footer: func() {
						if actions.Button(c.Key("m-cancel"), "取消").Clicked() {
						}
						if actions.Button(c.Key("m-ok"), "确认归档", actions.ButtonProps{Variant: actions.Primary}).Clicked() {
						}
					},
				})
				overlay.Modal(c, &exModalOpen, func() {
					ui.Text(c, "示例对话框内容").Font(t.Typography.Sans).FontSize(t.Typography.BodySize).TextColor(pal.TextMuted)
				}, overlay.ModalProps{Title: "确认归档当前校样", IndexLabel: "DIALOG", ShowClose: true})
			},
		},
		{
			ID:       "drawer",
			Category: "OVERLAY",
			Name:     "Drawer",
			Pkg:      "ink/overlay",
			Summary:   "Edge-docked drawer sheet (left or right) using ElevationLG vertical IGN fading shadow.",
			SummaryZH: "贴边抽屉浮层（支持左右），使用 ElevationLG 垂直 IGN 渐隐阴影。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "drw-main", drawerCode, func() {
					drawerLeft = false
					drawerTitle = "组件检查抽屉"
					drawerIndex = "DRAWER · ELEVATION LG"
					drawerWidth = 380
					drawerProgress = 0.66
				}, func() {
					controlRow(c, t, "Title", func() {
						forms.Input(c, &drawerTitle, forms.InputProps{Placeholder: "Drawer title"})
					})
					controlRow(c, t, "IndexLabel", func() {
						forms.Input(c, &drawerIndex, forms.InputProps{Placeholder: "DRAWER · ELEVATION LG"})
					})
					controlRow(c, t, "Width", func() {
						forms.Slider(c, "drw-w", &drawerWidth, forms.SliderProps{Min: 280, Max: 560, ValueText: snippetFloat(drawerWidth) + "px"})
					})
					controlRow(c, t, "Side", func() {
						choiceButtons(c, "drw-side", []choiceItem{
							{"Right", !drawerLeft, func() { drawerLeft = false }},
							{"Left", drawerLeft, func() { drawerLeft = true }},
						})
					})
					controlRow(c, t, "Progress", func() {
						forms.Slider(c, "drw-prog", &drawerProgress, forms.SliderProps{Min: 0, Max: 1, ValueText: snippetFloat(drawerProgress)})
					})
				}, func() {
					ui.Row(c).Gap(t.Space(2.5)).Children(func() {
						if actions.Button(c.Key("open-drw-r"), "打开右侧 Drawer", actions.ButtonProps{Variant: actions.Primary}).Clicked() {
							drawerLeft = false
							drawerOpen = true
						}
						if actions.Button(c.Key("open-drw-l"), "打开左侧 Drawer").Clicked() {
							drawerLeft = true
							drawerOpen = true
						}
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "drawer-matrix", `overlay.Drawer(c, &open, body, overlay.DrawerProps{
	Title:      "组件检查抽屉",
	IndexLabel: "DRAWER · ELEVATION LG",
	Side:       overlay.DrawerRight,
})`, 2, []matrixCell{
					{"DrawerRight", func() {
						if actions.Button(c.Key("mx-drw-r"), "右侧抽屉", actions.ButtonProps{Variant: actions.Secondary}).Clicked() {
							drawerLeft = false
							exDrawerOpen = true
						}
					}},
					{"DrawerLeft", func() {
						if actions.Button(c.Key("mx-drw-l"), "左侧抽屉", actions.ButtonProps{Variant: actions.Secondary}).Clicked() {
							drawerLeft = true
							exDrawerOpen = true
						}
					}},
				})

				host.exampleCard(c, t, "drawer-inspect", tr(c, "DRAWER · Component inspector", "DRAWER · 组件检查"), `overlay.Drawer(c, &open, func() {
	ui.Text(c, "抽屉从窗口边缘贴靠滑出").TextColor(pal.TextMuted)
	data.Divider(c, data.DividerProps{Style: data.DividerPerforated})
	data.Progress(c, 0.66, data.ProgressProps{Label: "示例进度", ShowPercent: true, ShowTicks: true, Scan: true})
}, overlay.DrawerProps{
	Title:      "组件检查抽屉",
	IndexLabel: "DRAWER · ELEVATION LG",
	Side:       overlay.DrawerRight,
})`, func() {
					if actions.Button(c.Key("ex-drw-open"), "打开检查抽屉", actions.ButtonProps{Variant: actions.Primary}).Clicked() {
						drawerLeft = false
						drawerOpen = true
					}
				})
				_ = pal
			},
			RenderOverlay: func(c *ui.Context, _ *storybookApp, t theme.Tokens) {
				pal := t.Palette
				side := overlay.DrawerRight
				if drawerLeft {
					side = overlay.DrawerLeft
				}
				overlay.Drawer(c, &drawerOpen, func() {
					ui.Text(c, "抽屉从窗口边缘贴靠滑出，使用 ElevationLG 垂直 IGN 渐隐阴影。").
						Font(t.Typography.Sans).FontSize(t.Typography.BodySize).LineHeight(1.5).TextColor(pal.TextMuted)
					data.Divider(c, data.DividerProps{Style: data.DividerPerforated})
					forms.Switch(c.Key("d-side"), "切换为左侧抽屉", &drawerLeft)
					data.Progress(c, drawerProgress, data.ProgressProps{Label: "示例进度", ShowPercent: true, ShowTicks: true, Scan: true})
				}, overlay.DrawerProps{
					Title:      drawerTitle,
					IndexLabel: drawerIndex,
					Width:      drawerWidth,
					Side:       side,
					Footer: func() {
						actions.Button(c.Key("d-done"), "完成", actions.ButtonProps{Variant: actions.Primary}).Clicked()
					},
				})
				overlay.Drawer(c, &exDrawerOpen, func() {
					ui.Text(c, "示例抽屉内容").Font(t.Typography.Sans).FontSize(t.Typography.BodySize).TextColor(pal.TextMuted)
				}, overlay.DrawerProps{Title: "组件检查抽屉", IndexLabel: "DRAWER", Side: side})
			},
		},
		{
			ID:       "tooltip",
			Category: "OVERLAY",
			Name:     "Tooltip",
			Pkg:      "ink/overlay",
			Summary:   "High-contrast inverted tooltip card using ElevationSM overlay shadow.",
			SummaryZH: "高对比反相提示签（ElevationSM 浮层阴影）。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "tip-main", tipCode, func() {
					tipText = "⌘K · Command Palette"
				}, func() {
					controlRow(c, t, "Text", func() {
						forms.Input(c, &tipText, forms.InputProps{Placeholder: "⌘K · Command Palette"})
					})
				}, func() {
					overlay.TooltipCard(c, tipText)
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "tooltip-matrix", `overlay.TooltipCard(c, "⌘K · Command Palette")
overlay.TooltipCard(c, "复制成功")`, 2, []matrixCell{
					{"Shortcut", func() { overlay.TooltipCard(c, "⌘K · Command Palette") }},
					{"Status", func() { overlay.TooltipCard(c, "复制成功") }},
				})

				host.exampleCard(c, t, "tooltip-shortcut", tr(c, "TOOLTIP · Shortcut hint", "TOOLTIP · 快捷键提示"), `overlay.TooltipCard(c, "⌘K · Command Palette")`, func() {
					overlay.TooltipCard(c, "⌘K · Command Palette")
				})
			},
		},
		{
			ID:       "popover",
			Category: "OVERLAY",
			Name:     "Popover",
			Pkg:      "ink/overlay",
			Summary:   "Anchored floating panel built on ui.PopoverBase with ElevationSM shadow and Escape dismissal.",
			SummaryZH: "锚点悬浮面板（基于原生 ui.PopoverBase），使用 ElevationSM 阴影与 Esc 关闭。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "pop-main", popCode, func() {
					popWidth = 260
				}, func() {
					controlRow(c, t, "Width", func() {
						forms.Slider(c, "pop-w", &popWidth, forms.SliderProps{Min: 180, Max: 420, ValueText: snippetFloat(popWidth) + "px"})
					})
				}, func() {
					anchor := actions.Button(c.Key("pop-trig"), "打开 Popover", actions.ButtonProps{Variant: actions.Secondary})
					if anchor.Clicked() {
						popOpen = !popOpen
					}
					overlay.Popover(c, anchor, &popOpen, func() {
						ui.Text(c, "悬浮面板").Font(t.Typography.Sans).FontSize(t.Typography.BodySize).FontWeight(600).TextColor(pal.Text)
						ui.Text(c, "基于原生 ui.PopoverBase，自动锚点定位与 Esc 关闭。").Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
						if actions.Button(c.Key("pop-ok"), "知道了", actions.ButtonProps{Variant: actions.Primary, Compact: true}).Clicked() {
						}
					}, overlay.PopoverProps{Width: popWidth})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "popover-matrix", `overlay.Popover(c, anchor, &open, body, overlay.PopoverProps{Width: 260})`, 2, []matrixCell{
					{"Popover · 260px", func() {
						a := actions.Button(c.Key("mx-pop-a"), "打开 Popover", actions.ButtonProps{Variant: actions.Secondary})
						if a.Clicked() {
							exPopOpen = !exPopOpen
						}
						overlay.Popover(c, a, &exPopOpen, func() {
							ui.Text(c, "悬浮面板").Font(t.Typography.Sans).FontSize(t.Typography.BodySize).TextColor(pal.Text)
						}, overlay.PopoverProps{Width: 260})
					}},
					{"Popover · 320px", func() {
						a := actions.Button(c.Key("mx-pop-b"), "打开宽 Popover", actions.ButtonProps{Variant: actions.Ghost, Compact: true})
						if a.Clicked() {
							exPopOpen = !exPopOpen
						}
						overlay.Popover(c, a, &exPopOpen, func() {
							ui.Text(c, "更宽面板").Font(t.Typography.Sans).FontSize(t.Typography.BodySize).TextColor(pal.Text)
						}, overlay.PopoverProps{Width: 320})
					}},
				})

				host.exampleCard(c, t, "popover-anchor", tr(c, "POPOVER · Anchored panel", "POPOVER · 锚点面板"), `overlay.Popover(c, anchor, &open, func() {
	ui.Text(c, "悬浮面板").TextColor(pal.Text)
	ui.Text(c, "自动锚点定位与 Esc 关闭").TextColor(pal.TextMuted)
}, overlay.PopoverProps{Width: 260})`, func() {
					a := actions.Button(c.Key("ex-pop-a"), "打开 Popover", actions.ButtonProps{Variant: actions.Secondary})
					if a.Clicked() {
						popOpen = !popOpen
					}
					overlay.Popover(c, a, &popOpen, func() {
						ui.Text(c, "悬浮面板").Font(t.Typography.Sans).FontSize(t.Typography.BodySize).TextColor(pal.Text)
					}, overlay.PopoverProps{Width: 260})
				})
			},
		},
		{
			ID:       "menu",
			Category: "OVERLAY",
			Name:     "Menu",
			Pkg:      "ink/overlay",
			Summary:   "Action dropdown menu built on ui.MenuBase with Lucide icons, monospace shortcuts, and danger items.",
			SummaryZH: "动作下拉菜单（基于原生 ui.MenuBase），支持 Lucide 图标、等宽快捷键与危险项。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "menu-main", menuCode, func() {
					menuTrigger = "更多操作"
					menuMinWidth = 200
				}, func() {
					controlRow(c, t, "Label", func() {
						forms.Input(c, &menuTrigger, forms.InputProps{Placeholder: "Actions"})
					})
					controlRow(c, t, "MinWidth", func() {
						forms.Slider(c, "menu-mw", &menuMinWidth, forms.SliderProps{Min: 140, Max: 320, ValueText: snippetFloat(menuMinWidth) + "px"})
					})
				}, func() {
					ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
						overlay.Menu(c, &menuOpen, menuTrigger, menuItems(), overlay.MenuProps{MinWidth: menuMinWidth})
						if menuLast != "" {
							ui.Text(c, "Last: "+menuLast).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
						}
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "menu-matrix", `overlay.Menu(c, &open, "更多操作", []overlay.MenuItem{
	{Label: "复制", Icon: lucide.Copy(), Shortcut: "⌘C"},
	{Label: "永久删除", Icon: lucide.Trash2(), Danger: true},
}, overlay.MenuProps{MinWidth: 200})`, 2, []matrixCell{
					{"Actions", func() {
						overlay.Menu(c, &exMenuOpen, "更多操作", menuItems())
					}},
					{"Compact", func() {
						overlay.Menu(c, &exMenuOpen, "菜单", menuItems(), overlay.MenuProps{MinWidth: 180})
					}},
				})

				host.exampleCard(c, t, "menu-actions", tr(c, "MENU · Action dropdown", "MENU · 动作下拉菜单"), `overlay.Menu(c, &open, "更多操作", []overlay.MenuItem{
	{Label: "复制", Icon: lucide.Copy(), Shortcut: "⌘C"},
	{Label: "设置", Icon: lucide.Settings(), Shortcut: "⌘,"},
	{Separator: true},
	{Label: "删除（禁用）", Icon: lucide.Trash2(), Disabled: true},
	{Label: "永久删除", Icon: lucide.Trash2(), Danger: true},
})`, func() {
					overlay.Menu(c, &menuOpen, "更多操作", menuItems())
				})
				_ = pal
			},
		},
	}
}
