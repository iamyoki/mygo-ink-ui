package main

import (
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func checkboxGroupStories() []storyModule {
	selected := []string{"cobalt"}
	label := "Theme preferences"
	desc := "Select one or more interface themes"
	errText := ""
	horizontal := false
	disabled := false
	state := forms.StateDefault
	width := float32(0)

	options := []forms.CheckboxOption{
		{Value: "cobalt", Label: "Cobalt Blue"},
		{Value: "pine", Label: "Pine Green"},
		{Value: "ochre", Label: "Ochre"},
		{Value: "archived", Label: "Archived", Disabled: true},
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
					label = "Theme preferences"
					desc = "Select one or more interface themes"
					errText = ""
					horizontal = false
					disabled = false
					state = forms.StateDefault
					width = 0
				}, func() {
					controlRow(c, t, "Label", func() {
						forms.Input(c, &label, forms.InputProps{Placeholder: "Theme preferences"})
					})
					controlRow(c, t, "Description", func() {
						forms.Input(c, &desc, forms.InputProps{Placeholder: "Helper text"})
					})
					controlRow(c, t, "Error", func() {
						forms.Input(c, &errText, forms.InputProps{Placeholder: "Empty means valid"})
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
	Label:       "Theme preferences",
	Description: "Select one or more interface themes",
})
forms.CheckboxGroup(c, &selected, options, forms.CheckboxGroupProps{
	Label:      "Theme preferences",
	Horizontal: true,
})
forms.CheckboxGroup(c, &selected, options, forms.CheckboxGroupProps{
	Label: "Theme preferences",
	Error: "Select at least one theme",
})
forms.CheckboxGroup(c, &selected, options, forms.CheckboxGroupProps{
	Label:    "Theme preferences",
	Disabled: true,
})`, 2, []matrixCell{
					{tr(c, "Vertical", "纵向多选"), func() {
						v := []string{"cobalt", "pine"}
						forms.CheckboxGroup(c, &v, options, forms.CheckboxGroupProps{
							Label:       "Theme preferences",
							Description: "Select one or more interface themes",
						})
					}},
					{tr(c, "Horizontal", "横向排布"), func() {
						v := []string{"pine"}
						forms.CheckboxGroup(c, &v, options, forms.CheckboxGroupProps{
							Label:      "Theme preferences",
							Horizontal: true,
						})
					}},
					{tr(c, "Error", "错误校验态"), func() {
						v := []string{}
						forms.CheckboxGroup(c, &v, options, forms.CheckboxGroupProps{
							Label: "Theme preferences",
							Error: "Select at least one theme",
						})
					}},
					{tr(c, "Disabled", "组级禁用"), func() {
						v := []string{"cobalt"}
						forms.CheckboxGroup(c, &v, options, forms.CheckboxGroupProps{
							Label:    "Theme preferences",
							Disabled: true,
						})
					}},
				})

				host.exampleCard(c, t, "checkbox-group-error", tr(c, "CHECKBOXGROUP · Error state", "CHECKBOXGROUP · 字段错误态"), `forms.CheckboxGroup(c, &topics, options, forms.CheckboxGroupProps{
	Label:       "Topics",
	Description: "Select at least one topic",
	Error:       "Select at least one topic",
})`, func() {
					v := []string{}
					forms.CheckboxGroup(c, &v, []forms.CheckboxOption{
						{Value: "news", Label: "Product updates"},
						{Value: "design", Label: "Design system"},
						{Value: "release", Label: "Release notes"},
					}, forms.CheckboxGroupProps{
						Label:       "Topics",
						Description: "Select at least one topic",
						Error:       "Select at least one topic",
					})
				})

				host.exampleCard(c, t, "checkbox-group-horizontal", tr(c, "CHECKBOXGROUP · Horizontal layout", "CHECKBOXGROUP · 横向排布"), `forms.CheckboxGroup(c, &formats, formats, forms.CheckboxGroupProps{
	Label:      "Export formats",
	Horizontal: true,
})`, func() {
					v := []string{"pdf"}
					forms.CheckboxGroup(c, &v, []forms.CheckboxOption{
						{Value: "pdf", Label: "PDF"},
						{Value: "svg", Label: "SVG"},
						{Value: "png", Label: "PNG"},
					}, forms.CheckboxGroupProps{
						Label:      "Export formats",
						Horizontal: true,
					})
				})
			},
		},
	}
}
