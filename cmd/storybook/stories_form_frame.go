package main

import (
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func formFrameStories() []storyModule {
	ffVal := "12"
	ffLabel := "重量 Weight"
	ffPlaceholder := "输入重量"
	ffPrefix := "$"
	ffSuffix := "kg"
	ffDesc := "用于账单与收据的单位换算"
	ffErr := "金额必须大于 0"
	ffClearable := true
	ffDisabled := false
	ffState := forms.StateDefault
	ffWidth := float32(0)

	ffCode := func() string {
		fields := []string{}
		if ffLabel != "" {
			fields = append(fields, snippetField("Label", snippetQuote(ffLabel)))
		}
		fields = append(fields,
			snippetField("Placeholder", snippetQuote(ffPlaceholder)),
			snippetField("Prefix", snippetQuote(ffPrefix)),
			snippetField("Suffix", snippetQuote(ffSuffix)),
		)
		if ffClearable {
			fields = append(fields, "Clearable: true")
		}
		if ffDesc != "" {
			fields = append(fields, snippetField("Description", snippetQuote(ffDesc)))
		}
		if ffErr != "" {
			fields = append(fields, snippetField("Error", snippetQuote(ffErr)))
		}
		if ffDisabled {
			fields = append(fields, "Disabled: true")
		}
		if f := validationStateField(ffState); f != "" {
			fields = append(fields, f)
		}
		if ffWidth > 0 {
			fields = append(fields, snippetField("Width", snippetFloat(ffWidth)))
		}
		return snippetCall("forms.Input(c, &value", "forms.InputProps", fields...)
	}

	selectOpts := []forms.SelectOption{
		{Value: "cobalt", Label: "Cobalt Blue · 钴蓝"},
		{Value: "pine", Label: "Pine Green · 松绿"},
		{Value: "ochre", Label: "Ochre · 赭黄"},
	}
	radioOpts := []forms.RadioOption{
		{Value: "starter", Label: "Starter"},
		{Value: "pro", Label: "Pro"},
	}

	return []storyModule{
		{
			ID:       "form-frame",
			Category: "FORMS",
			Name:     "Form Frame",
			Pkg:      "ink/forms",
			Summary:   "Unified Form Frame chrome: Label above, muted Description and Danger Error below, quiet gray disabled dimming, automatic error border, and symmetric Input Suffix.",
			SummaryZH: "字段配套并入 Form Frame：Label 渲染在控件上方，Description 以 muted caption、Error 以 Danger caption 渲染在控件下方；禁用态整体安静灰化，Error 非空自动切换错误边框；Input 支持对称 Suffix 单位提示。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "form-frame-usage", ffCode, func() {
					ffVal = "12"
					ffLabel = "重量 Weight"
					ffPlaceholder = "输入重量"
					ffPrefix = "$"
					ffSuffix = "kg"
					ffDesc = "用于账单与收据的单位换算"
					ffErr = "金额必须大于 0"
					ffClearable = true
					ffDisabled = false
					ffState = forms.StateDefault
					ffWidth = 0
				}, func() {
					controlRow(c, t, "Label", func() {
						forms.Input(c, &ffLabel, forms.InputProps{Placeholder: "No label"})
					})
					controlRow(c, t, "Prefix", func() {
						forms.Input(c, &ffPrefix, forms.InputProps{Placeholder: "No prefix"})
					})
					controlRow(c, t, "Suffix", func() {
						forms.Input(c, &ffSuffix, forms.InputProps{Placeholder: "No suffix"})
					})
					controlRow(c, t, "Description", func() {
						forms.Input(c, &ffDesc, forms.InputProps{Placeholder: "Helper text"})
					})
					controlRow(c, t, "Error", func() {
						forms.Input(c, &ffErr, forms.InputProps{Placeholder: "Empty means valid"})
					})
					controlRow(c, t, "State", func() {
						choiceButtons(c, "ff-state", []choiceItem{
							{"Default", ffState == forms.StateDefault, func() { ffState = forms.StateDefault }},
							{"Warning", ffState == forms.StateWarning, func() { ffState = forms.StateWarning }},
							{"Error", ffState == forms.StateError, func() { ffState = forms.StateError }},
						})
					})
					controlSwitch(c, t, "Clearable", "ff-clr", &ffClearable)
					controlSwitch(c, t, "Disabled", "ff-dis", &ffDisabled)
					controlRow(c, t, "Width", func() {
						vt := "Auto"
						if ffWidth > 0 {
							vt = snippetFloat(ffWidth) + "px"
						}
						forms.Slider(c, "ff-w", &ffWidth, forms.SliderProps{Min: 0, Max: 420, ValueText: vt})
					})
				}, func() {
					forms.Input(c, &ffVal, forms.InputProps{
						Label:       ffLabel,
						Placeholder: ffPlaceholder,
						Prefix:      ffPrefix,
						Suffix:      ffSuffix,
						Clearable:   ffClearable,
						Description: ffDesc,
						Error:       ffErr,
						Disabled:    ffDisabled,
						State:       ffState,
						Width:       ffWidth,
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "form-frame-matrix", `forms.Input(c, &value, forms.InputProps{
	Prefix:      "$",
	Suffix:      "kg",
	Description: "用于账单与收据的单位换算",
})
forms.Input(c, &value, forms.InputProps{
	State: forms.StateWarning,
	Error: "金额必须大于 0",
})
forms.Textarea(c, &note, forms.TextareaProps{
	Description: "最多 200 字",
	Error:       "内容过短",
})
forms.Select(c, "theme", &value, options, forms.SelectProps{
	Description: "选择主题色",
	Error:       "请选择有效项",
})
forms.RadioGroup(c, &value, options, forms.RadioGroupProps{
	Label:       "Plan",
	Description: "可随时取消",
	Error:       "必须选择一项",
})`, 2, []matrixCell{
					{"Input · Suffix 单位", func() {
						v := "12"
						forms.Input(c, &v, forms.InputProps{
							Prefix:      "$",
							Suffix:      "kg",
							Clearable:   true,
							Description: "用于账单与收据的单位换算",
							Width:       180,
						})
					}},
					{"Input · 错误自动校验态", func() {
						v := "-3"
						forms.Input(c, &v, forms.InputProps{
							Prefix:      "$",
							Suffix:      "kg",
							State:       forms.StateWarning,
							Error:       "金额必须大于 0",
							Description: "Error 优先于警告态",
							Width:       180,
						})
					}},
					{"Input · 禁用优先", func() {
						v := "0"
						forms.Input(c, &v, forms.InputProps{
							Suffix:      "kg",
							Disabled:    true,
							Description: "禁用态保持安静灰化",
							Width:       180,
						})
					}},
					{"Textarea · 说明与错误", func() {
						v := "太短"
						forms.Textarea(c, &v, forms.TextareaProps{
							Description: "最多 200 字",
							Error:       "内容过短",
							MinHeight:   68,
							Width:       180,
						})
					}},
					{"Select · 说明与错误", func() {
						v := "cobalt"
						forms.Select(c, "mx-ff-sel", &v, selectOpts, forms.SelectProps{
							Description: "选择主题色",
							Error:       "请选择有效项",
							Width:       180,
						})
					}},
					{"RadioGroup · 说明与错误", func() {
						v := "starter"
						forms.RadioGroup(c, &v, radioOpts, forms.RadioGroupProps{
							Label:       "Plan",
							Description: "可随时取消",
							Error:       "必须选择一项",
							Width:       180,
						})
					}},
				})

				host.exampleCard(c, t, "form-frame-suffix", tr(c, "FORM FRAME · Suffix & error message", "FORM FRAME · 单位后缀与错误提示"), `forms.Input(c, &weight, forms.InputProps{
	Prefix:      "$",
	Suffix:      "kg",
	Clearable:   true,
	Description: "用于账单与收据的单位换算",
	Error:       "金额必须大于 0",
})`, func() {
					v := "12"
					forms.Input(c, &v, forms.InputProps{
						Prefix:      "$",
						Suffix:      "kg",
						Clearable:   true,
						Description: "用于账单与收据的单位换算",
						Error:       "金额必须大于 0",
					})
				})

				host.exampleCard(c, t, "form-frame-radio", tr(c, "FORM FRAME · RadioGroup chrome", "FORM FRAME · 单选组字段配套"), `forms.RadioGroup(c, &plan, options, forms.RadioGroupProps{
	Label:       "Plan",
	Description: "可随时取消",
	Error:       "必须选择一项",
})`, func() {
					v := "pro"
					forms.RadioGroup(c, &v, radioOpts, forms.RadioGroupProps{
						Label:       "Plan",
						Description: "可随时取消",
						Error:       "必须选择一项",
					})
				})
			},
		},
	}
}
