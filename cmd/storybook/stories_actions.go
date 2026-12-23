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
	btnLabel := "Submit"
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

	bgVariant := actions.Secondary
	bgCompact := false
	bgDisabled := false
	bgActive := false
	bgLast := ""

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

	bgCode := func() string {
		fields := []string{}
		if bgVariant != actions.Secondary {
			fields = append(fields, snippetField("Variant", actionVariantName(bgVariant)))
		}
		if bgCompact {
			fields = append(fields, "Compact: true")
		}
		if bgDisabled {
			fields = append(fields, "Disabled: true")
		}
		fields = append(fields, snippetField("Label", snippetQuote("Document actions")))
		activeField := ", Active: true"
		if !bgActive {
			activeField = ""
		}
		items := `var last string
items := []actions.ButtonGroupItem{
	{ID: "copy", Label: "Copy", Icon: lucide.Copy(), OnClick: func() { last = "Copy" }},
	{ID: "export", Label: "Export", Icon: lucide.Download()` + activeField + `, OnClick: func() { last = "Export" }},
	{ID: "share", Label: "Share", Icon: lucide.FileText(), OnClick: func() { last = "Share" }},
}`
		return items + "\n" + snippetCall("actions.ButtonGroup(c, items", "actions.ButtonGroupProps", fields...)
	}

	return []storyModule{
		{
			ID:       "button",
			Category: "ACTIONS",
			Name:     "Button",
			Pkg:      "ink/actions",
			Summary:   "0px flat print-brutalist button (Props struct API) with 0.5px press sink and Primary / Secondary / Ghost / Danger / Link variants.",
			SummaryZH: "0px 直角扁平按钮（Props 结构体 API），按压时整体垂直微沉 0.5px，支持 Primary / Secondary / Ghost / Danger / Link。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "button-usage", buttonCode, func() {
					btnLabel = "Submit"
					btnVariant = actions.Primary
					btnCompact = false
					btnWithIcon = false
					btnDisabled = false
					btnActive = false
				}, func() {
					controlRow(c, t, "Label", func() {
						forms.Input(c, &btnLabel, forms.InputProps{Placeholder: "Label", SelectAllFocus: true})
					})
					controlRow(c, t, "Variant", func() {
						choiceButtons(c, "btn-var", []choiceItem{
							{"Primary", btnVariant == actions.Primary, func() { btnVariant = actions.Primary }},
							{"Secondary", btnVariant == actions.Secondary, func() { btnVariant = actions.Secondary }},
							{"Ghost", btnVariant == actions.Ghost, func() { btnVariant = actions.Ghost }},
							{"Danger", btnVariant == actions.Danger, func() { btnVariant = actions.Danger }},
							{"Link", btnVariant == actions.Link, func() { btnVariant = actions.Link }},
						})
					})
					controlSwitch(c, t, "Compact", "btn-cmp", &btnCompact)
					controlSwitch(c, t, "Icon", "btn-ico", &btnWithIcon)
					controlSwitch(c, t, "Disabled", "btn-dis", &btnDisabled)
					controlSwitch(c, t, "Active", "btn-act", &btnActive)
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

				host.exampleCard(c, t, "button-primary-icon", tr(c, "PRIMARY · Icon action", "PRIMARY · 带图标主操作"), `actions.Button(c, "Submit", actions.ButtonProps{
	Variant: actions.Primary,
	Icon:    lucide.FileText(),
})`, func() {
					actions.Button(c, "Submit", actions.ButtonProps{Variant: actions.Primary, Icon: lucide.FileText()})
				})

				host.exampleCard(c, t, "button-secondary-compact", tr(c, "SECONDARY · Compact button", "SECONDARY · 紧凑次级按钮"), `actions.Button(c, "Print proof", actions.ButtonProps{
	Variant: actions.Secondary,
	Compact: true,
	Icon:    lucide.Printer(),
})`, func() {
					actions.Button(c, "Print proof", actions.ButtonProps{Variant: actions.Secondary, Compact: true, Icon: lucide.Printer()})
				})

				host.exampleCard(c, t, "button-danger", tr(c, "DANGER · Destructive action", "DANGER · 危险操作"), `actions.Button(c, "Delete file", actions.ButtonProps{
	Variant: actions.Danger,
	Icon:    lucide.X(),
})`, func() {
					actions.Button(c, "Delete file", actions.ButtonProps{Variant: actions.Danger, Icon: lucide.X()})
				})

				host.exampleCard(c, t, "button-link", tr(c, "LINK · Text link", "LINK · 文本链接"), `actions.Button(c, "View spec", actions.ButtonProps{
	Variant: actions.Link,
})`, func() {
					ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
						actions.Button(c, "View spec", actions.ButtonProps{Variant: actions.Link})
						actions.Button(c, "Disabled", actions.ButtonProps{Variant: actions.Link, Disabled: true})
					})
				})
			},
		},
		{
			ID:       "iconbutton",
			Category: "ACTIONS",
			Name:     "IconButton & Toggle",
			Pkg:      "ink/actions",
			Summary:   "Compact square icon-only button and inverted-active ToggleButton with built-in accessible Label support.",
			SummaryZH: "紧凑正方形纯图标按钮与带反色激活态的 ToggleButton，内置无障碍 Label 支持。",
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
					controlRow(c, t, "Icon", func() {
						ui.Row(c).FillWidth().Wrap().Gap(4).Children(func() {
							for i, ch := range iconChoices {
								if actions.Button(c.Key("ibc-"+ch.name), ch.name, actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: iconIdx == i}).Clicked() {
									iconIdx = i
								}
							}
						})
					})
					controlRow(c, t, "Variant", func() {
						choiceButtons(c, "ib-var", []choiceItem{
							{"Primary", iconVariant == actions.Primary, func() { iconVariant = actions.Primary }},
							{"Secondary", iconVariant == actions.Secondary, func() { iconVariant = actions.Secondary }},
							{"Ghost", iconVariant == actions.Ghost, func() { iconVariant = actions.Ghost }},
							{"Danger", iconVariant == actions.Danger, func() { iconVariant = actions.Danger }},
						})
					})
					controlSwitch(c, t, "Disabled", "ib-dis", &iconDis)
					controlSwitch(c, t, "Toggle A", "tgb-a", &toggleA)
					controlSwitch(c, t, "Toggle B", "tgb-b", &toggleB)
					controlSwitch(c, t, "Toggle Disabled", "tgb-dis", &toggleDis)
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

				host.exampleCard(c, t, "toggle-toolbar", tr(c, "TOGGLEBUTTON · Toolbar toggle", "TOGGLEBUTTON · 工具栏切换"), `actions.ToggleButton(c, lucide.Code(), "Code", &showCode)
actions.ToggleButton(c, lucide.SlidersHorizontal(), "Controls", &showControls)`, func() {
					a, b := true, false
					ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
						actions.ToggleButton(c, lucide.Code(), "Code", &a)
						actions.ToggleButton(c, lucide.SlidersHorizontal(), "Controls", &b)
					})
				})

				host.exampleCard(c, t, "iconbutton-ghost", tr(c, "ICONBUTTON · Ghost search & disabled", "ICONBUTTON · Ghost 搜索与禁用"), `actions.IconButton(c, lucide.Search(), "Search", actions.ButtonProps{Variant: actions.Ghost})
actions.IconButton(c, lucide.Search(), "Search Disabled", actions.ButtonProps{Variant: actions.Ghost, Disabled: true})`, func() {
					ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
						actions.IconButton(c, lucide.Search(), "Search", actions.ButtonProps{Variant: actions.Ghost})
						actions.IconButton(c, lucide.Search(), "Search Disabled", actions.ButtonProps{Variant: actions.Ghost, Disabled: true})
					})
				})
			},
		},
		{
			ID:       "buttongroup",
			Category: "ACTIONS",
			Name:     "ButtonGroup",
			Pkg:      "ink/actions",
			Summary:   "Horizontal group of related buttons sharing a single 1.5px outline and dividers with Primary / Secondary / Ghost variants plus active and disabled states.",
			SummaryZH: "水平排列的相关按钮组，共享单一 1.5px 外轮廓与相邻分隔线，支持 Primary / Secondary / Ghost 等变体及激活、禁用态。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "buttongroup-usage", bgCode, func() {
					bgVariant = actions.Secondary
					bgCompact = false
					bgDisabled = false
					bgActive = false
					bgLast = ""
				}, func() {
					controlRow(c, t, "Variant", func() {
						choiceButtons(c, "bg-var", []choiceItem{
							{"Primary", bgVariant == actions.Primary, func() { bgVariant = actions.Primary }},
							{"Secondary", bgVariant == actions.Secondary, func() { bgVariant = actions.Secondary }},
							{"Ghost", bgVariant == actions.Ghost, func() { bgVariant = actions.Ghost }},
							{"Danger", bgVariant == actions.Danger, func() { bgVariant = actions.Danger }},
						})
					})
					controlSwitch(c, t, "Compact", "bg-cmp", &bgCompact)
					controlSwitch(c, t, "Disabled", "bg-dis", &bgDisabled)
					controlSwitch(c, t, "Active", "bg-act", &bgActive)
				}, func() {
					ui.Column(c).AlignItems(ui.Center).Gap(t.Space(2)).Children(func() {
						actions.ButtonGroup(c, []actions.ButtonGroupItem{
							{ID: "usage-copy", Label: "Copy", Icon: lucide.Copy(), OnClick: func() { bgLast = "Copy" }},
							{ID: "usage-export", Label: "Export", Icon: lucide.Download(), Active: bgActive, OnClick: func() { bgLast = "Export" }},
							{ID: "usage-share", Label: "Share", Icon: lucide.FileText(), OnClick: func() { bgLast = "Share" }},
						}, actions.ButtonGroupProps{
							Variant:  bgVariant,
							Compact:  bgCompact,
							Disabled: bgDisabled,
							Label:    "Document actions",
						})
						if bgLast != "" {
							ui.Text(c, tr(c, "Last clicked: ", "最近点击：")+bgLast).
								Font(t.Typography.Mono).
								FontSize(t.Typography.CaptionSize).
								TextColor(t.Palette.TextMuted)
						}
					})
				})

				sectionTitle(c, t, "Examples")
				mat := []matrixCell{
					{"Primary", func() {
						actions.ButtonGroup(c, []actions.ButtonGroupItem{
							{ID: "mp-1", Label: "Save"},
							{ID: "mp-2", Label: "Publish"},
							{ID: "mp-3", Label: "Archive"},
						}, actions.ButtonGroupProps{Variant: actions.Primary, Compact: true, Label: "Primary group"})
					}},
					{"Secondary", func() {
						actions.ButtonGroup(c, []actions.ButtonGroupItem{
							{ID: "ms-1", Label: "Save"},
							{ID: "ms-2", Label: "Publish"},
							{ID: "ms-3", Label: "Archive"},
						}, actions.ButtonGroupProps{Variant: actions.Secondary, Compact: true, Label: "Secondary group"})
					}},
					{"Ghost", func() {
						actions.ButtonGroup(c, []actions.ButtonGroupItem{
							{ID: "mg-1", Label: "Save"},
							{ID: "mg-2", Label: "Publish"},
							{ID: "mg-3", Label: "Archive"},
						}, actions.ButtonGroupProps{Variant: actions.Ghost, Compact: true, Label: "Ghost group"})
					}},
					{"Active", func() {
						actions.ButtonGroup(c, []actions.ButtonGroupItem{
							{ID: "ma-1", Label: "Left"},
							{ID: "ma-2", Label: "Center", Active: true},
							{ID: "ma-3", Label: "Right"},
						}, actions.ButtonGroupProps{Variant: actions.Secondary, Compact: true, Label: "Active group"})
					}},
					{"With Disabled", func() {
						actions.ButtonGroup(c, []actions.ButtonGroupItem{
							{ID: "md-1", Label: "Save"},
							{ID: "md-2", Label: "Locked", Disabled: true},
							{ID: "md-3", Label: "Archive"},
						}, actions.ButtonGroupProps{Variant: actions.Secondary, Compact: true, Label: "Partially disabled group"})
					}},
					{"Danger", func() {
						actions.ButtonGroup(c, []actions.ButtonGroupItem{
							{ID: "mdr-1", Label: "Delete"},
							{ID: "mdr-2", Label: "Clear"},
						}, actions.ButtonGroupProps{Variant: actions.Danger, Compact: true, Label: "Danger group"})
					}},
				}
				host.matrixCard(c, t, "buttongroup-matrix", `actions.ButtonGroup(c, []actions.ButtonGroupItem{
	{Label: "Save"},
	{Label: "Publish"},
	{Label: "Archive"},
}, actions.ButtonGroupProps{Variant: actions.Primary})`, 3, mat)

				host.exampleCard(c, t, "buttongroup-primary", tr(c, "PRIMARY · Action group", "PRIMARY · 主操作组"), `actions.ButtonGroup(c, []actions.ButtonGroupItem{
	{Label: "Save", Icon: lucide.FileText()},
	{Label: "Publish", Icon: lucide.Download()},
}, actions.ButtonGroupProps{Variant: actions.Primary, Label: "Primary actions"})`, func() {
					actions.ButtonGroup(c, []actions.ButtonGroupItem{
						{ID: "ex-p1", Label: "Save", Icon: lucide.FileText()},
						{ID: "ex-p2", Label: "Publish", Icon: lucide.Download()},
					}, actions.ButtonGroupProps{Variant: actions.Primary, Label: "Primary actions"})
				})

				host.exampleCard(c, t, "buttongroup-ghost-compact", tr(c, "GHOST · Compact text group", "GHOST · 紧凑文本组"), `actions.ButtonGroup(c, []actions.ButtonGroupItem{
	{Label: "Left"},
	{Label: "Center", Active: true},
	{Label: "Right"},
}, actions.ButtonGroupProps{Variant: actions.Ghost, Compact: true, Label: "Alignment"})`, func() {
					actions.ButtonGroup(c, []actions.ButtonGroupItem{
						{ID: "ex-g1", Label: "Left"},
						{ID: "ex-g2", Label: "Center", Active: true},
						{ID: "ex-g3", Label: "Right"},
					}, actions.ButtonGroupProps{Variant: actions.Ghost, Compact: true, Label: "Alignment"})
				})
			},
		},
	}
}
