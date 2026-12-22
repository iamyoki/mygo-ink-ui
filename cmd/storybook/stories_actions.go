package main

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func actionsStories() []storyModule {
	btnLabel := "确认提交"
	btnCompact := false
	btnWithIcon := false
	btnDisabled := false

	iconIdx := 0
	iconDis := false
	toggleA := true
	toggleB := false

	return []storyModule{
		{
			ID:       "button",
			Category: "ACTIONS",
			Name:     "Button",
			Pkg:      "ink/actions",
			Summary:  "0px 直角扁平按钮（Props 结构体 API），按压时整体垂直微沉 0.5px，支持 Primary / Secondary / Ghost / Danger / Link。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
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
					code := fmt.Sprintf("actions.Button(c, %q, actions.ButtonProps{Variant: %s", btnLabel, vv.vrName)
					if btnCompact {
						code += ", Compact: true"
					}
					if btnWithIcon {
						code += ", Icon: lucide.FileText()"
					}
					if btnDisabled {
						code += ", Disabled: true"
					}
					code += "})"
					host.variantBlock(c, t, vv.id, vv.title, code, func() {
						bp := actions.ButtonProps{Variant: vv.variant, Compact: btnCompact, Disabled: btnDisabled}
						if btnWithIcon {
							bp.Icon = lucide.FileText()
						}
						actions.Button(c.Key("pv-"+vv.id), btnLabel, bp)
					}, func() {
						ui.Column(c).FillWidth().Gap(t.Space(1.5)).Padding(0, 0, t.Space(2), 0).Children(func() {
							ui.Text(c, "按钮文案").Font(t.Typography.Sans).FontSize(12).FontWeight(500).TextColor(pal.TextMuted)
							forms.Input(c.Key("ct-lbl-"+vv.id), &btnLabel, forms.InputProps{Label: "按钮文案", SelectAllFocus: true})
						})
						controlRow(c, t, "紧凑尺寸", func() { forms.Switch(c.Key("ct-cmp-"+vv.id), "", &btnCompact) })
						controlRow(c, t, "显示图标", func() { forms.Switch(c.Key("ct-ico-"+vv.id), "", &btnWithIcon) })
						controlRow(c, t, "禁用状态", func() { forms.Switch(c.Key("ct-dis-"+vv.id), "", &btnDisabled) })
					})
				}
			},
		},
		{
			ID:       "iconbutton",
			Category: "ACTIONS",
			Name:     "IconButton & Toggle",
			Pkg:      "ink/actions",
			Summary:  "紧凑正方形纯图标按钮与带反色激活态的 ToggleButton，内置无障碍 Label 支持。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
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
				cur := iconChoices[iconIdx%len(iconChoices)]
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

				host.variantBlock(c, t, "ib-toggle", "TOGGLEBUTTON · 工具栏切换按钮", `actions.ToggleButton(c, lucide.Code(), "Toggle code", &open)`, func() {
					ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
						actions.ToggleButton(c.Key("tgb-a"), lucide.Code(), "Code", &toggleA, actions.ButtonProps{Disabled: iconDis})
						actions.ToggleButton(c.Key("tgb-b"), lucide.SlidersHorizontal(), "Controls", &toggleB, actions.ButtonProps{Disabled: iconDis})
					})
				}, func() {
					controlRow(c, t, "禁用状态", func() { forms.Switch(c.Key("tgb-dis"), "", &iconDis) })
				})

				code := fmt.Sprintf("actions.IconButton(c, %s, %q, actions.ButtonProps{Variant: actions.Primary", cur.code, cur.name)
				if iconDis {
					code += ", Disabled: true"
				}
				code += "})"
				host.variantBlock(c, t, "ib-play", "ICONBUTTON · 交互预览", code, func() {
					ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
						actions.IconButton(c.Key("ibp-p"), cur.fn(), cur.name+" Primary", actions.ButtonProps{Variant: actions.Primary, Disabled: iconDis})
						actions.IconButton(c.Key("ibp-s"), cur.fn(), cur.name+" Secondary", actions.ButtonProps{Variant: actions.Secondary, Disabled: iconDis})
						actions.IconButton(c.Key("ibp-g"), cur.fn(), cur.name+" Ghost", actions.ButtonProps{Variant: actions.Ghost, Disabled: iconDis})
						actions.IconButton(c.Key("ibp-d"), cur.fn(), cur.name+" Danger", actions.ButtonProps{Variant: actions.Danger, Disabled: iconDis})
					})
				}, func() {
					ui.Column(c).FillWidth().Gap(t.Space(1.5)).Padding(0, 0, t.Space(2), 0).Children(func() {
						ui.Text(c, "图标").Font(t.Typography.Sans).FontSize(12).FontWeight(500).TextColor(pal.TextMuted)
						ui.Row(c).FillWidth().Wrap().Gap(t.Space(1)).Children(func() {
							for i, ch := range iconChoices {
								if actions.Button(c.Key("ibc-"+ch.name), ch.name, actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: iconIdx == i}).Clicked() {
									iconIdx = i
								}
							}
						})
					})
					controlRow(c, t, "禁用状态", func() { forms.Switch(c.Key("ib-dis"), "", &iconDis) })
				})
			},
		},
	}
}
