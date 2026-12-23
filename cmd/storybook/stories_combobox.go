package main

import (
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func comboboxStories() []storyModule {
	opts := []forms.SelectOption{
		{Value: "cobalt", Label: "Cobalt Blue · 钴蓝"},
		{Value: "pine", Label: "Pine Green · 松绿"},
		{Value: "ochre", Label: "Ochre · 赭黄"},
		{Value: "coral", Label: "Coral · 珊瑚"},
		{Value: "archived", Label: "Archived · 已归档", Disabled: true},
	}

	cbVal := "cobalt"
	cbLabel := "主题色"
	cbPlaceholder := "搜索主题色..."
	cbDesc := "输入关键词过滤选项"
	cbErr := ""
	cbDisabled := false
	cbState := forms.StateDefault
	cbWidth := float32(0)

	cbCode := func() string {
		fields := []string{}
		if cbLabel != "" {
			fields = append(fields, snippetField("Label", snippetQuote(cbLabel)))
		}
		if cbPlaceholder != "" {
			fields = append(fields, snippetField("Placeholder", snippetQuote(cbPlaceholder)))
		}
		if cbDesc != "" {
			fields = append(fields, snippetField("Description", snippetQuote(cbDesc)))
		}
		if cbErr != "" {
			fields = append(fields, snippetField("Error", snippetQuote(cbErr)))
		}
		if cbDisabled {
			fields = append(fields, "Disabled: true")
		}
		if f := validationStateField(cbState); f != "" {
			fields = append(fields, f)
		}
		if cbWidth > 0 {
			fields = append(fields, snippetField("Width", snippetFloat(cbWidth)))
		}
		return snippetCall("forms.Combobox(c, \"theme\", &value, options", "forms.ComboboxProps", fields...)
	}

	return []storyModule{
		{
			ID:       "combobox",
			Category: "FORMS",
			Name:     "Combobox",
			Pkg:      "ink/forms",
			Summary:   "Searchable selector filtering options in an ElevationSM floating panel with keyboard navigation, hover highlight, clear action, and compact EmptyState.",
			SummaryZH: "可搜索选择器：输入框过滤选项并展开 ElevationSM 浮层面板，支持键盘导航、悬停高亮、清空与紧凑无匹配空态。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "combobox-usage", cbCode, func() {
					cbVal = "cobalt"
					cbLabel = "主题色"
					cbPlaceholder = "搜索主题色..."
					cbDesc = "输入关键词过滤选项"
					cbErr = ""
					cbDisabled = false
					cbState = forms.StateDefault
					cbWidth = 0
				}, func() {
					controlRow(c, t, "Label", func() {
						forms.Input(c, &cbLabel, forms.InputProps{Placeholder: "主题色"})
					})
					controlRow(c, t, "Placeholder", func() {
						forms.Input(c, &cbPlaceholder, forms.InputProps{Placeholder: "搜索主题色..."})
					})
					controlRow(c, t, "Description", func() {
						forms.Input(c, &cbDesc, forms.InputProps{Placeholder: "辅助说明文案"})
					})
					controlRow(c, t, "Error", func() {
						forms.Input(c, &cbErr, forms.InputProps{Placeholder: "留空表示无错误"})
					})
					controlRow(c, t, "State", func() {
						choiceButtons(c, "cb-state", []choiceItem{
							{"Default", cbState == forms.StateDefault, func() { cbState = forms.StateDefault }},
							{"Warning", cbState == forms.StateWarning, func() { cbState = forms.StateWarning }},
							{"Error", cbState == forms.StateError, func() { cbState = forms.StateError }},
						})
					})
					controlSwitch(c, t, "Disabled", "cb-dis", &cbDisabled)
					controlRow(c, t, "Value", func() {
						choiceButtons(c, "cb-val", []choiceItem{
							{"Cobalt", cbVal == "cobalt", func() { cbVal = "cobalt" }},
							{"Pine", cbVal == "pine", func() { cbVal = "pine" }},
							{"Ochre", cbVal == "ochre", func() { cbVal = "ochre" }},
							{"Clear", cbVal == "", func() { cbVal = "" }},
						})
					})
					controlRow(c, t, "Width", func() {
						vt := "Auto"
						if cbWidth > 0 {
							vt = snippetFloat(cbWidth) + "px"
						}
						forms.Slider(c, "cb-w", &cbWidth, forms.SliderProps{Min: 0, Max: 380, ValueText: vt})
					})
				}, func() {
					forms.Combobox(c, "pv-cb", &cbVal, opts, forms.ComboboxProps{
						Label:       cbLabel,
						Placeholder: cbPlaceholder,
						Description: cbDesc,
						Error:       cbErr,
						Disabled:    cbDisabled,
						State:       cbState,
						Width:       cbWidth,
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "combobox-matrix", `forms.Combobox(c, "theme", &value, options, forms.ComboboxProps{
	Label:       "主题色",
	Placeholder: "搜索主题色...",
})
forms.Combobox(c, "theme", &value, options, forms.ComboboxProps{
	State: forms.StateWarning,
})
forms.Combobox(c, "theme", &value, options, forms.ComboboxProps{
	Error: "请选择有效项",
})
forms.Combobox(c, "theme", &value, options, forms.ComboboxProps{
	Disabled: true,
})`, 2, []matrixCell{
					{"Default", func() {
						v := "cobalt"
						forms.Combobox(c, "mx-cb-d", &v, opts, forms.ComboboxProps{
							Label:       "主题色",
							Placeholder: "搜索主题色...",
						})
					}},
					{"Unselected", func() {
						v := ""
						forms.Combobox(c, "mx-cb-u", &v, opts, forms.ComboboxProps{
							Label:       "主题色",
							Placeholder: "搜索主题色...",
						})
					}},
					{"Error", func() {
						v := "ochre"
						forms.Combobox(c, "mx-cb-e", &v, opts, forms.ComboboxProps{
							Label: "主题色",
							Error: "请选择有效项",
						})
					}},
					{"Disabled", func() {
						v := "cobalt"
						forms.Combobox(c, "mx-cb-x", &v, opts, forms.ComboboxProps{
							Label:    "主题色",
							Disabled: true,
						})
					}},
				})

				host.exampleCard(c, t, "combobox-search", tr(c, "COMBOBOX · Filter & keyboard select", "COMBOBOX · 输入过滤与键盘选择"), `forms.Combobox(c, "theme", &value, options, forms.ComboboxProps{
	Label:       "主题色",
	Placeholder: "搜索主题色...",
	Description: "输入关键词过滤选项",
})`, func() {
					v := "cobalt"
					forms.Combobox(c, "ex-cb-s", &v, opts, forms.ComboboxProps{
						Label:       "主题色",
						Placeholder: "搜索主题色...",
						Description: "输入关键词过滤选项",
					})
				})

				host.exampleCard(c, t, "combobox-error", tr(c, "COMBOBOX · Error validation", "COMBOBOX · 错误校验态"), `forms.Combobox(c, "theme", &value, options, forms.ComboboxProps{
	Label:       "主题色",
	Placeholder: "搜索主题色...",
	Error:       "请选择有效项",
})`, func() {
					v := "ochre"
					forms.Combobox(c, "ex-cb-e", &v, opts, forms.ComboboxProps{
						Label:       "主题色",
						Placeholder: "搜索主题色...",
						Error:       "请选择有效项",
					})
				})
			},
		},
	}
}
