package main

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func actionVariantName(v actions.Variant) string {
	switch v {
	case actions.Primary:
		return "actions.Primary"
	case actions.Ghost:
		return "actions.Ghost"
	case actions.Danger:
		return "actions.Danger"
	case actions.Link:
		return "actions.Link"
	default:
		return "actions.Secondary"
	}
}

func actionVariantLabel(v actions.Variant) string {
	switch v {
	case actions.Primary:
		return "Primary"
	case actions.Ghost:
		return "Ghost"
	case actions.Danger:
		return "Danger"
	case actions.Link:
		return "Link"
	default:
		return "Secondary"
	}
}

func actionsStories() []storyModule {
	btnLabel := "确认提交"
	btnVariant := actions.Primary
	btnCompact := false
	btnWithIcon := false
	btnDisabled := false
	btnActive := false

	iconIdx := 0
	iconVariant := actions.Primary
	iconDis := false
	toggleA := true
	toggleB := false
	toggleDis := false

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

	buttonCode := func() string {
		fields := []string{}
		if btnVariant != actions.Secondary {
			fields = append(fields, snippetField("Variant", actionVariantName(btnVariant)))
		}
		if btnCompact {
			fields = append(fields, "Compact: true")
		}
		if btnWithIcon {
			fields = append(fields, "Icon: lucide.FileText()")
		}
		if btnDisabled {
			fields = append(fields, "Disabled: true")
		}
		if btnActive {
			fields = append(fields, "Active: true")
		}
		call := "actions.Button(c, \"" + btnLabel + "\""
		return snippetCall(call, "actions.ButtonProps", fields...)
	}

	iconCode := func() string {
		cur := iconChoices[iconIdx%len(iconChoices)]
		iFields := []string{}
		if iconVariant != actions.Secondary {
			iFields = append(iFields, snippetField("Variant", actionVariantName(iconVariant)))
		}
		if iconDis {
			iFields = append(iFields, "Disabled: true")
		}
		line1 := snippetCall("actions.IconButton(c, "+cur.code+", \""+cur.name+"\"", "actions.ButtonProps", iFields...)
		tFields := []string{}
		if toggleDis {
			tFields = append(tFields, "Disabled: true")
		}
		line2 := snippetCall("actions.ToggleButton(c, lucide.Code(), \"Code\", &open", "actions.ButtonProps", tFields...)
		return line1 + "\n" + line2
	}

	return []storyModule{
		{
			ID:       "button",
			Category: "ACTIONS",
			Name:     "Button",
			Pkg:      "ink/actions",
			Summary:  "0px 直角扁平按钮（Props 结构体 API），按压时整体垂直微沉 0.5px，支持 Primary / Secondary / Ghost / Danger / Link。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "button-usage", buttonCode, func() {
					btnLabel = "确认提交"
					btnVariant = actions.Primary
					btnCompact = false
					btnWithIcon = false
					btnDisabled = false
					btnActive = false
				}, func() {
					controlRow(c, t, "按钮文案", func() {
						forms.Input(c, &btnLabel, forms.InputProps{Placeholder: "按钮文案", SelectAllFocus: true})
					})
					controlRow(c, t, "变体 Variant", func() {
						choiceButtons(c, "btn-var", []choiceItem{
							{"Primary", btnVariant == actions.Primary, func() { btnVariant = actions.Primary }},
							{"Secondary", btnVariant == actions.Secondary, func() { btnVariant = actions.Secondary }},
							{"Ghost", btnVariant == actions.Ghost, func() { btnVariant = actions.Ghost }},
							{"Danger", btnVariant == actions.Danger, func() { btnVariant = actions.Danger }},
							{"Link", btnVariant == actions.Link, func() { btnVariant = actions.Link }},
						})
					})
					controlRow(c, t, "紧凑尺寸 Compact", func() { forms.Switch(c.Key("btn-cmp"), "", &btnCompact) })
					controlRow(c, t, "显示图标 Icon", func() { forms.Switch(c.Key("btn-ico"), "", &btnWithIcon) })
					controlRow(c, t, "禁用状态 Disabled", func() { forms.Switch(c.Key("btn-dis"), "", &btnDisabled) })
					controlRow(c, t, "激活状态 Active", func() { forms.Switch(c.Key("btn-act"), "", &btnActive) })
				}, func() {
					bp := actions.ButtonProps{
						Variant:  btnVariant,
						Compact:  btnCompact,
						Disabled: btnDisabled,
						Active:   btnActive,
						Icon:     nil,
					}
					if btnWithIcon {
						bp.Icon = lucide.FileText()
					}
					actions.Button(c, btnLabel, bp)
				})

				sectionTitle(c, t, "Examples")
				mat := []matrixCell{}
				for _, v := range []actions.Variant{actions.Primary, actions.Secondary, actions.Ghost, actions.Danger, actions.Link} {
					vr := v
					mat = append(mat, matrixCell{
						Label: actionVariantLabel(vr),
						Preview: func() {
							ui.Row(c).FillWidth().Wrap().Gap(t.Space(1.5)).AlignItems(ui.Center).Children(func() {
								actions.Button(c, actionVariantLabel(vr), actions.ButtonProps{Variant: vr})
								actions.Button(c, "Disabled", actions.ButtonProps{Variant: vr, Disabled: true})
							})
						},
					})
				}
				host.matrixCard(c, t, "button-matrix", `for _, v := range []actions.Variant{actions.Primary, actions.Secondary, actions.Ghost, actions.Danger, actions.Link} {
	actions.Button(c, label, actions.ButtonProps{Variant: v})
	actions.Button(c, "Disabled", actions.ButtonProps{Variant: v, Disabled: true})
}`, 3, mat)

				host.exampleCard(c, t, "button-primary-icon", "PRIMARY · 带图标主操作", `actions.Button(c, "确认提交", actions.ButtonProps{
	Variant: actions.Primary,
	Icon:    lucide.FileText(),
})`, func() {
					actions.Button(c, "确认提交", actions.ButtonProps{Variant: actions.Primary, Icon: lucide.FileText()})
				})

				host.exampleCard(c, t, "button-secondary-compact", "SECONDARY · 紧凑次级按钮", `actions.Button(c, "打印校样", actions.ButtonProps{
	Variant: actions.Secondary,
	Compact: true,
	Icon:    lucide.Printer(),
})`, func() {
					actions.Button(c, "打印校样", actions.ButtonProps{Variant: actions.Secondary, Compact: true, Icon: lucide.Printer()})
				})

				host.exampleCard(c, t, "button-danger", "DANGER · 危险操作", `actions.Button(c, "删除文档", actions.ButtonProps{
	Variant: actions.Danger,
	Icon:    lucide.X(),
})`, func() {
					actions.Button(c, "删除文档", actions.ButtonProps{Variant: actions.Danger, Icon: lucide.X()})
				})

				host.exampleCard(c, t, "button-link", "LINK · 文本链接", `actions.Button(c, "查看规范", actions.ButtonProps{
	Variant: actions.Link,
})`, func() {
					ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
						actions.Button(c, "查看规范", actions.ButtonProps{Variant: actions.Link})
						actions.Button(c, "已禁用", actions.ButtonProps{Variant: actions.Link, Disabled: true})
					})
				})
			},
		},
		{
			ID:       "iconbutton",
			Category: "ACTIONS",
			Name:     "IconButton & Toggle",
			Pkg:      "ink/actions",
			Summary:  "紧凑正方形纯图标按钮与带反色激活态的 ToggleButton，内置无障碍 Label 支持。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "iconbutton-usage", iconCode, func() {
					iconIdx = 0
					iconVariant = actions.Primary
					iconDis = false
					toggleA = true
					toggleB = false
					toggleDis = false
				}, func() {
					controlRow(c, t, "图标", func() {
						ui.Row(c).FillWidth().Wrap().Gap(4).Children(func() {
							for i, ch := range iconChoices {
								if actions.Button(c.Key("ibc-"+ch.name), ch.name, actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: iconIdx == i}).Clicked() {
									iconIdx = i
								}
							}
						})
					})
					controlRow(c, t, "IconButton 变体", func() {
						choiceButtons(c, "ib-var", []choiceItem{
							{"Primary", iconVariant == actions.Primary, func() { iconVariant = actions.Primary }},
							{"Secondary", iconVariant == actions.Secondary, func() { iconVariant = actions.Secondary }},
							{"Ghost", iconVariant == actions.Ghost, func() { iconVariant = actions.Ghost }},
							{"Danger", iconVariant == actions.Danger, func() { iconVariant = actions.Danger }},
						})
					})
					controlRow(c, t, "禁用状态 Disabled", func() { forms.Switch(c.Key("ib-dis"), "", &iconDis) })
					controlRow(c, t, "Toggle A 激活", func() { forms.Switch(c.Key("tgb-a"), "", &toggleA) })
					controlRow(c, t, "Toggle B 激活", func() { forms.Switch(c.Key("tgb-b"), "", &toggleB) })
					controlRow(c, t, "Toggle 禁用", func() { forms.Switch(c.Key("tgb-dis"), "", &toggleDis) })
				}, func() {
					cur := iconChoices[iconIdx%len(iconChoices)]
					ui.Row(c).Gap(t.Space(4)).AlignItems(ui.Center).Children(func() {
						actions.IconButton(c.Key("pv-ib"), cur.fn(), cur.name, actions.ButtonProps{Variant: iconVariant, Disabled: iconDis})
						actions.ToggleButton(c.Key("pv-tga"), lucide.Code(), "Code", &toggleA, actions.ButtonProps{Disabled: toggleDis})
						actions.ToggleButton(c.Key("pv-tgb"), lucide.SlidersHorizontal(), "Controls", &toggleB, actions.ButtonProps{Disabled: toggleDis})
					})
				})

				sectionTitle(c, t, "Examples")
				mat := []matrixCell{}
				for _, preset := range []struct {
					label string
					ic    *ui.SVG
					name  string
					vr    actions.Variant
				}{
					{"Primary", lucide.FileText(), "FileText", actions.Primary},
					{"Secondary", lucide.Printer(), "Printer", actions.Secondary},
					{"Ghost", lucide.Search(), "Search", actions.Ghost},
					{"Danger", lucide.X(), "X", actions.Danger},
				} {
					pr := preset
					mat = append(mat, matrixCell{
						Label: pr.label,
						Preview: func() {
							ui.Row(c).FillWidth().Wrap().Gap(t.Space(1.5)).AlignItems(ui.Center).Children(func() {
								actions.IconButton(c, pr.ic, pr.name, actions.ButtonProps{Variant: pr.vr})
								actions.IconButton(c, pr.ic, pr.name+" Disabled", actions.ButtonProps{Variant: pr.vr, Disabled: true})
							})
						},
					})
				}
				host.matrixCard(c, t, "iconbutton-matrix", `for _, v := range []actions.Variant{actions.Primary, actions.Secondary, actions.Ghost, actions.Danger} {
	actions.IconButton(c, lucide.FileText(), "Icon", actions.ButtonProps{Variant: v})
	actions.IconButton(c, lucide.FileText(), "Disabled", actions.ButtonProps{Variant: v, Disabled: true})
}`, 4, mat)

				host.exampleCard(c, t, "toggle-toolbar", "TOGGLEBUTTON · 工具栏切换", `actions.ToggleButton(c, lucide.Code(), "Code", &showCode)
actions.ToggleButton(c, lucide.SlidersHorizontal(), "Controls", &showControls)`, func() {
					a, b := true, false
					ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
						actions.ToggleButton(c, lucide.Code(), "Code", &a)
						actions.ToggleButton(c, lucide.SlidersHorizontal(), "Controls", &b)
					})
				})

				host.exampleCard(c, t, "iconbutton-ghost", "ICONBUTTON · Ghost 搜索与禁用", `actions.IconButton(c, lucide.Search(), "Search", actions.ButtonProps{Variant: actions.Ghost})
actions.IconButton(c, lucide.Search(), "Search Disabled", actions.ButtonProps{Variant: actions.Ghost, Disabled: true})`, func() {
					ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
						actions.IconButton(c, lucide.Search(), "Search", actions.ButtonProps{Variant: actions.Ghost})
						actions.IconButton(c, lucide.Search(), "Search Disabled", actions.ButtonProps{Variant: actions.Ghost, Disabled: true})
					})
				})
			},
		},
	}
}
