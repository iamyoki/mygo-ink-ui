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

func overlayStories() []storyModule {
	modalOpen := false
	modalClearCache := true

	drawerOpen := false
	drawerLeft := false
	drawerProgress := float32(0.66)

	popOpen := false
	menuOpen := false
	menuLast := ""

	return []storyModule{
		{
			ID:       "modal",
			Category: "OVERLAY",
			Name:     "Modal",
			Pkg:      "ink/overlay",
			Summary:  "居中模态对话框，使用浮层最高档 ElevationLG（y+10, spr 24），支持 Esc 与遮罩点击关闭。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				host.variantBlock(c, t, "mod-main", "MODAL · 浮层最高档 ElevationLG", `overlay.Modal(c, &open, body, overlay.ModalProps{Title: "确认", ShowClose: true})`, func() {
					if actions.Button(c.Key("open-mod"), "打开 Modal", actions.ButtonProps{Variant: actions.Primary, Icon: lucide.Layers()}).Clicked() {
						modalOpen = true
					}
				}, nil)
			},
			RenderOverlay: func(c *ui.Context, _ *storybookApp, t theme.Tokens) {
				pal := t.Palette
				overlay.Modal(c, &modalOpen, func() {
					ui.Text(c, "使用 ElevationLG（y+10, spread 24, 0.85px 亚像素 IGN 渐隐阴影），支持 Esc 及点击遮罩关闭。").
						Font(t.Typography.Sans).FontSize(t.Typography.ControlSize).LineHeight(1.5).TextColor(pal.TextMuted)
					forms.Checkbox(c.Key("m-chk"), "同时清空本地临时缓存", &modalClearCache)
				}, overlay.ModalProps{
					Title:      "确认归档当前校样",
					IndexLabel: "DIALOG · ELEVATION LG",
					ShowClose:  true,
					Footer: func() {
						if actions.Button(c.Key("m-cancel"), "取消").Clicked() {
							modalOpen = false
						}
						if actions.Button(c.Key("m-ok"), "确认归档", actions.ButtonProps{Variant: actions.Primary}).Clicked() {
							modalOpen = false
						}
					},
				})
			},
		},
		{
			ID:       "drawer",
			Category: "OVERLAY",
			Name:     "Drawer",
			Pkg:      "ink/overlay",
			Summary:  "贴边抽屉浮层（支持左右），使用 ElevationLG 垂直 IGN 渐隐阴影。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				host.variantBlock(c, t, "drw-main", "DRAWER · 贴边抽屉 ElevationLG", `overlay.Drawer(c, &open, body, overlay.DrawerProps{Title: "检查", Side: overlay.DrawerLeft})`, func() {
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
				}, nil)
			},
			RenderOverlay: func(c *ui.Context, _ *storybookApp, t theme.Tokens) {
				pal := t.Palette
				side := overlay.DrawerRight
				if drawerLeft {
					side = overlay.DrawerLeft
				}
				overlay.Drawer(c, &drawerOpen, func() {
					ui.Text(c, "抽屉从窗口边缘贴靠滑出，使用 ElevationLG 垂直 IGN 渐隐阴影。").
						Font(t.Typography.Sans).FontSize(t.Typography.ControlSize).LineHeight(1.5).TextColor(pal.TextMuted)
					data.Divider(c, data.DividerProps{Style: data.DividerPerforated})
					forms.Switch(c.Key("d-side"), "切换为左侧抽屉", &drawerLeft)
					data.Progress(c, drawerProgress, data.ProgressProps{Label: "示例进度", ShowPercent: true, ShowTicks: true, Scan: true})
				}, overlay.DrawerProps{
					Title:      "组件检查抽屉",
					IndexLabel: "DRAWER · ELEVATION LG",
					Side:       side,
					Footer: func() {
						if actions.Button(c.Key("d-done"), "完成", actions.ButtonProps{Variant: actions.Primary}).Clicked() {
							drawerOpen = false
						}
					},
				})
			},
		},
		{
			ID:       "tooltip",
			Category: "OVERLAY",
			Name:     "Tooltip",
			Pkg:      "ink/overlay",
			Summary:  "高对比反相提示签（ElevationSM 浮层阴影）。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				host.variantBlock(c, t, "tip-main", "TOOLTIP · ElevationSM 提示签", `overlay.TooltipCard(c, "⌘K · Command Palette")`, func() {
					overlay.TooltipCard(c, "⌘K · Command Palette")
				}, nil)
			},
		},
		{
			ID:       "popover",
			Category: "OVERLAY",
			Name:     "Popover",
			Pkg:      "ink/overlay",
			Summary:  "锚点悬浮面板（基于原生 ui.PopoverBase），使用 ElevationSM 阴影与 Esc 关闭。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				host.variantBlock(c, t, "pop-main", "POPOVER · 锚点悬浮面板", "overlay.Popover(c, anchor, &open, body)", func() {
					anchor := actions.Button(c.Key("pop-trig"), "打开 Popover", actions.ButtonProps{Variant: actions.Secondary})
					if anchor.Clicked() {
						popOpen = !popOpen
					}
					overlay.Popover(c, anchor, &popOpen, func() {
						ui.Text(c, "悬浮面板").Font(t.Typography.Sans).FontSize(13).FontWeight(600).TextColor(pal.Text)
						ui.Text(c, "基于原生 ui.PopoverBase，自动锚点定位与 Esc 关闭。").FontSize(12).TextColor(pal.TextMuted)
						if actions.Button(c.Key("pop-ok"), "知道了", actions.ButtonProps{Variant: actions.Primary, Compact: true}).Clicked() {
							popOpen = false
						}
					}, overlay.PopoverProps{Width: 260})
				}, nil)
			},
		},
		{
			ID:       "menu",
			Category: "OVERLAY",
			Name:     "Menu",
			Pkg:      "ink/overlay",
			Summary:  "动作下拉菜单（基于原生 ui.MenuBase），支持 Lucide 图标、等宽快捷键与危险项。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				host.variantBlock(c, t, "menu-main", "MENU · 动作下拉菜单", `overlay.Menu(c, &open, "更多操作", items)`, func() {
					ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
						overlay.Menu(c, &menuOpen, "更多操作", []overlay.MenuItem{
							{Label: "复制", Icon: lucide.Copy(), Shortcut: "⌘C", OnClick: func() { menuLast = "复制" }},
							{Label: "设置", Icon: lucide.Settings(), Shortcut: "⌘,", OnClick: func() { menuLast = "设置" }},
							{Separator: true},
							{Label: "删除（禁用）", Icon: lucide.Trash2(), Disabled: true},
							{Label: "永久删除", Icon: lucide.Trash2(), Danger: true, OnClick: func() { menuLast = "永久删除" }},
						})
						if menuLast != "" {
							ui.Text(c, "Last: "+menuLast).Font(t.Typography.Mono).FontSize(11).TextColor(pal.TextMuted)
						}
					})
				}, nil)
			},
		},
	}
}
