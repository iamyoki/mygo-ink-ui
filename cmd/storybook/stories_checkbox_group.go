package main

import (
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func checkboxGroupStories() []storyModule {
	selected := []string{"cobalt"}
	label := "主题偏好"
	desc := "可同时选择多项界面主题"
	errText := ""
	horizontal := false
	disabled := false
	state := forms.StateDefault
	width := float32(0)

	options := []forms.CheckboxOption{
		{Value: "cobalt", Label: "Cobalt Blue · 钴蓝"},
		{Value: "pine", Label: "Pine Green · 松绿"},
		{Value: "ochre", Label: "Ochre · 赭黄"},
		{Value: "archived", Label: "Archived · 已归档", Disabled: true},
	}

	code := func() string {
		fields := []string{
			snippetField("Label", snippetQuote(label)),
		}
		if horizontal {
			fields = append(fields, "Horizontal: true")
		}
		if disabled {
			fields = append(fields, "Disabled: true")
		}
		if desc != "" {
			fields = append(fields, snippetField("Description", snippetQuote(desc)))
		}
		if errText != "" {
			fields = append(fields, snippetField("Error", snippetQuote(errText)))
		}
		if f := validationStateField(state); f != "" {
			fields = append(fields, f)
		}
		if width > 0 {
			fields = append(fields, snippetField("Width", snippetFloat(width)))
		}
		return snippetCall("forms.CheckboxGroup(c, &selected, options", "forms.CheckboxGroupProps", fields...)
	}

	return []storyModule{
		{
			ID:       "checkbox-group",
			Category: "FORMS",
			Name:     "CheckboxGroup",
			Pkg:      "ink/forms",
			Summary:   "0px multi-select checkbox group bound to *[]string with vertical/horizontal layout, group-level disable, and Form Frame Label/Description/Error chrome.",
			SummaryZH: "0px 多选复选框组，绑定 *[]string，支持纵向/横向排布、组级禁用以及 Form Frame 的 Label / Description / Error 字段配套。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "checkbox-group-usage", code, func() {
					selected = []string{"cobalt"}
					label = "主题偏好"
					desc = "可同时选择多项界面主题"
					errText = ""
					horizontal = false
					disabled = false
					state = forms.StateDefault
					width = 0
				}, func() {
					controlRow(c, t, "Label", func() {
						forms.Input(c, &label, forms.InputProps{Placeholder: "主题偏好"})
					})
					controlRow(c, t, "Description", func() {
						forms.Input(c, &desc, forms.InputProps{Placeholder: "辅助说明文案"})
					})
					controlRow(c, t, "Error", func() {
						forms.Input(c, &errText, forms.InputProps{Placeholder: "留空表示无错误"})
					})
					controlSwitch(c, t, "Horizontal", "cg-hor", &horizontal)
					controlSwitch(c, t, "Disabled", "cg-dis", &disabled)
					controlRow(c, t, "State", func() {
						choiceButtons(c, "cg-state", []choiceItem{
							{"Default", state == forms.StateDefault, func() { state = forms.StateDefault }},
							{"Warning", state == forms.StateWarning, func() { state = forms.StateWarning }},
							{"Error", state == forms.StateError, func() { state = forms.StateError }},
						})
					})
					controlRow(c, t, "Width", func() {
						vt := "Auto"
						if width > 0 {
							vt = snippetFloat(width) + "px"
						}
						forms.Slider(c, "cg-w", &width, forms.SliderProps{Min: 0, Max: 420, ValueText: vt})
					})
				}, func() {
					forms.CheckboxGroup(c, &selected, options, forms.CheckboxGroupProps{
						Label:       label,
						Horizontal:  horizontal,
						Disabled:    disabled,
						State:       state,
						Width:       width,
						Description: desc,
						Error:       errText,
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "checkbox-group-matrix", `forms.CheckboxGroup(c, &selected, options, forms.CheckboxGroupProps{
	Label:       "主题偏好",
	Description: "可同时选择多项界面主题",
})
forms.CheckboxGroup(c, &selected, options, forms.CheckboxGroupProps{
	Label:      "主题偏好",
	Horizontal: true,
})
forms.CheckboxGroup(c, &selected, options, forms.CheckboxGroupProps{
	Label: "主题偏好",
	Error: "请至少选择一项主题",
})
forms.CheckboxGroup(c, &selected, options, forms.CheckboxGroupProps{
	Label:    "主题偏好",
	Disabled: true,
})`, 2, []matrixCell{
					{"纵向多选 Vertical", func() {
						v := []string{"cobalt", "pine"}
						forms.CheckboxGroup(c, &v, options, forms.CheckboxGroupProps{
							Label:       "主题偏好",
							Description: "可同时选择多项界面主题",
						})
					}},
					{"横向排布 Horizontal", func() {
						v := []string{"pine"}
						forms.CheckboxGroup(c, &v, options, forms.CheckboxGroupProps{
							Label:      "主题偏好",
							Horizontal: true,
						})
					}},
					{"错误自动校验态 Error", func() {
						v := []string{}
						forms.CheckboxGroup(c, &v, options, forms.CheckboxGroupProps{
							Label: "主题偏好",
							Error: "请至少选择一项主题",
						})
					}},
					{"组级禁用 Disabled", func() {
						v := []string{"cobalt"}
						forms.CheckboxGroup(c, &v, options, forms.CheckboxGroupProps{
							Label:    "主题偏好",
							Disabled: true,
						})
					}},
				})

				host.exampleCard(c, t, "checkbox-group-error", tr(c, "CHECKBOXGROUP · Error state", "CHECKBOXGROUP · 字段错误态"), `forms.CheckboxGroup(c, &topics, options, forms.CheckboxGroupProps{
	Label:       "订阅主题",
	Description: "至少选择一项，可多选",
	Error:       "请至少选择一项主题",
})`, func() {
					v := []string{}
					forms.CheckboxGroup(c, &v, []forms.CheckboxOption{
						{Value: "news", Label: "产品动态"},
						{Value: "design", Label: "设计系统"},
						{Value: "release", Label: "版本发布"},
					}, forms.CheckboxGroupProps{
						Label:       "订阅主题",
						Description: "至少选择一项，可多选",
						Error:       "请至少选择一项主题",
					})
				})

				host.exampleCard(c, t, "checkbox-group-horizontal", tr(c, "CHECKBOXGROUP · Horizontal layout", "CHECKBOXGROUP · 横向排布"), `forms.CheckboxGroup(c, &formats, formats, forms.CheckboxGroupProps{
	Label:      "导出格式",
	Horizontal: true,
})`, func() {
					v := []string{"pdf"}
					forms.CheckboxGroup(c, &v, []forms.CheckboxOption{
						{Value: "pdf", Label: "PDF"},
						{Value: "svg", Label: "SVG"},
						{Value: "png", Label: "PNG"},
					}, forms.CheckboxGroupProps{
						Label:      "导出格式",
						Horizontal: true,
					})
				})
			},
		},
	}
}
