package main

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func validationStateName(s forms.ValidationState) string {
	switch s {
	case forms.StateWarning:
		return "forms.StateWarning"
	case forms.StateError:
		return "forms.StateError"
	default:
		return "forms.StateDefault"
	}
}

func validationStateField(s forms.ValidationState) string {
	if s == forms.StateDefault {
		return ""
	}
	return "State: " + validationStateName(s)
}

func formsStories() []storyModule {
	inpText := "Light × Cobalt"
	inpPlaceholder := "Type something..."
	inpPrefix := "KEY"
	inpSuffix := ""
	inpDesc := ""
	inpErr := ""
	inpSearch := true
	inpClearable := true
	inpDisabled := false
	inpState := forms.StateDefault
	inpWidth := float32(0)

	chkVal := true
	swVal := true
	ctrlDis := false

	sliderVal := float32(0.62)
	sliderMin := float32(0)
	sliderMax := float32(1)
	sliderLabel := "GAIN"
	sliderValueText := ""
	sliderDis := false

	selectVal := "cobalt"
	selectPlaceholder := "Select theme color"
	selectDesc := ""
	selectErr := ""
	selectDis := false
	selectState := forms.StateDefault
	selectWidth := float32(0)

	radioVal := "light"
	radioLabel := "Theme"
	radioHorizontal := false
	radioDis := false
	radioState := forms.StateDefault
	radioWidth := float32(0)
	radioDesc := ""
	radioErr := ""

	textareaVal := "Sharp Print Brutalism × Restrained E-Ink.\nBuilt on MyGo native primitives with keyboard navigation and accessibility."
	taPlaceholder := "Enter notes..."
	taDesc := ""
	taErr := ""
	taDisabled := false
	taState := forms.StateDefault
	taMinH := float32(96)
	taWidth := float32(0)

	nfVal := 42.0
	nfLabel := "Quantity"
	nfDesc := ""
	nfErr := ""
	nfMin := 0.0
	nfMax := 100.0
	nfStep := 1.0
	nfPrecision := -1 // -1 means infer from Step / bounds
	nfSuffix := "kg"
	nfDisabled := false
	nfState := forms.StateDefault
	nfWidth := float32(0)

	inputCode := func() string {
		fields := []string{
			snippetField("Placeholder", snippetQuote(inpPlaceholder)),
			snippetField("Prefix", snippetQuote(inpPrefix)),
			snippetField("Suffix", snippetQuote(inpSuffix)),
			snippetField("Description", snippetQuote(inpDesc)),
			snippetField("Error", snippetQuote(inpErr)),
		}
		if inpSearch {
			fields = append(fields, "ShowSearch: true")
		}
		if inpClearable {
			fields = append(fields, "Clearable: true")
		}
		if inpDisabled {
			fields = append(fields, "Disabled: true")
		}
		if f := validationStateField(inpState); f != "" {
			fields = append(fields, f)
		}
		if inpWidth > 0 {
			fields = append(fields, snippetField("Width", snippetFloat(inpWidth)))
		}
		return snippetCall("forms.Input(c, &value", "forms.InputProps", fields...)
	}

	selectCode := func() string {
		fields := []string{}
		if selectPlaceholder != "" {
			fields = append(fields, snippetField("Placeholder", snippetQuote(selectPlaceholder)))
		}
		if selectDesc != "" {
			fields = append(fields, snippetField("Description", snippetQuote(selectDesc)))
		}
		if selectErr != "" {
			fields = append(fields, snippetField("Error", snippetQuote(selectErr)))
		}
		if selectDis {
			fields = append(fields, "Disabled: true")
		}
		if f := validationStateField(selectState); f != "" {
			fields = append(fields, f)
		}
		if selectWidth > 0 {
			fields = append(fields, snippetField("Width", snippetFloat(selectWidth)))
		}
		return snippetCall("forms.Select(c, \"theme\", &value, options", "forms.SelectProps", fields...)
	}

	sliderCode := func() string {
		fields := []string{}
		if sliderLabel != "" {
			fields = append(fields, snippetField("Label", snippetQuote(sliderLabel)))
		}
		if sliderMin != 0 {
			fields = append(fields, snippetField("Min", snippetFloat(sliderMin)))
		}
		if sliderMax != 1 {
			fields = append(fields, snippetField("Max", snippetFloat(sliderMax)))
		}
		if sliderValueText != "" {
			fields = append(fields, snippetField("ValueText", snippetQuote(sliderValueText)))
		}
		if sliderDis {
			fields = append(fields, "Disabled: true")
		}
		return snippetCall("forms.Slider(c, \"gain\", &value", "forms.SliderProps", fields...)
	}

	textareaCode := func() string {
		fields := []string{}
		if taPlaceholder != "" {
			fields = append(fields, snippetField("Placeholder", snippetQuote(taPlaceholder)))
		}
		if taDesc != "" {
			fields = append(fields, snippetField("Description", snippetQuote(taDesc)))
		}
		if taErr != "" {
			fields = append(fields, snippetField("Error", snippetQuote(taErr)))
		}
		if taDisabled {
			fields = append(fields, "Disabled: true")
		}
		if f := validationStateField(taState); f != "" {
			fields = append(fields, f)
		}
		if taMinH != 96 {
			fields = append(fields, snippetField("MinHeight", snippetFloat(taMinH)))
		}
		if taWidth > 0 {
			fields = append(fields, snippetField("Width", snippetFloat(taWidth)))
		}
		return snippetCall("forms.Textarea(c, &note", "forms.TextareaProps", fields...)
	}

	numberFieldCode := func() string {
		prelude := fmt.Sprintf("min, max := %g, %g\n", nfMin, nfMax)
		fields := []string{}
		if nfLabel != "" {
			fields = append(fields, snippetField("Label", snippetQuote(nfLabel)))
		}
		if nfSuffix != "" {
			fields = append(fields, snippetField("Suffix", snippetQuote(nfSuffix)))
		}
		if nfDesc != "" {
			fields = append(fields, snippetField("Description", snippetQuote(nfDesc)))
		}
		if nfErr != "" {
			fields = append(fields, snippetField("Error", snippetQuote(nfErr)))
		}
		fields = append(fields, "Min: &min", "Max: &max")
		if nfStep != 1 {
			fields = append(fields, snippetField("Step", fmt.Sprintf("%g", nfStep)))
		}
		if nfPrecision >= 0 {
			prelude += fmt.Sprintf("precision := %d\n", nfPrecision)
			fields = append(fields, "Precision: &precision")
		}
		if nfDisabled {
			fields = append(fields, "Disabled: true")
		}
		if f := validationStateField(nfState); f != "" {
			fields = append(fields, f)
		}
		if nfWidth > 0 {
			fields = append(fields, snippetField("Width", snippetFloat(nfWidth)))
		}
		return prelude + snippetCall("forms.NumberField(c, \"qty\", &value", "forms.NumberFieldProps", fields...)
	}

	return []storyModule{
		{
			ID:       "input",
			Category: "FORMS",
			Name:     "Input",
			Pkg:      "ink/forms",
			Summary:   "0px text input with search icon, prefix/suffix, clear action, select-all on focus, and Default / Warning / Error / Disabled states.",
			SummaryZH: "白底 0px 输入框，支持搜索图标、前缀、清空、聚焦全选及 Default / Warning / Error / Disabled 状态。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "input-usage", inputCode, func() {
					inpText = "Light × Cobalt"
					inpPlaceholder = "Type something..."
					inpPrefix = "KEY"
					inpSuffix = ""
					inpDesc = ""
					inpErr = ""
					inpSearch = true
					inpClearable = true
					inpDisabled = false
					inpState = forms.StateDefault
					inpWidth = 0
				}, func() {
					controlRow(c, t, "Placeholder", func() {
						forms.Input(c, &inpPlaceholder, forms.InputProps{Placeholder: "Placeholder..."})
					})
					controlRow(c, t, "Prefix", func() {
						forms.Input(c, &inpPrefix, forms.InputProps{Placeholder: "No prefix"})
					})
					controlRow(c, t, "Suffix", func() {
						forms.Input(c, &inpSuffix, forms.InputProps{Placeholder: "No suffix"})
					})
					controlRow(c, t, "Description", func() {
						forms.Input(c, &inpDesc, forms.InputProps{Placeholder: "Helper text"})
					})
					controlRow(c, t, "Error", func() {
						forms.Input(c, &inpErr, forms.InputProps{Placeholder: "Empty means valid"})
					})
					controlSwitch(c, t, "ShowSearch", "in-src", &inpSearch)
					controlSwitch(c, t, "Clearable", "in-clr", &inpClearable)
					controlSwitch(c, t, "Disabled", "in-dis", &inpDisabled)
					controlRow(c, t, "State", func() {
						choiceButtons(c, "in-state", []choiceItem{
							{"Default", inpState == forms.StateDefault, func() { inpState = forms.StateDefault }},
							{"Warning", inpState == forms.StateWarning, func() { inpState = forms.StateWarning }},
							{"Error", inpState == forms.StateError, func() { inpState = forms.StateError }},
						})
					})
					controlRow(c, t, "Width", func() {
						vt := "Auto"
						if inpWidth > 0 {
							vt = snippetFloat(inpWidth) + "px"
						}
						forms.Slider(c, "in-w", &inpWidth, forms.SliderProps{Min: 0, Max: 420, ValueText: vt})
					})
				}, func() {
					forms.Input(c, &inpText, forms.InputProps{
						Placeholder: inpPlaceholder,
						Prefix:      inpPrefix,
						Suffix:      inpSuffix,
						Description: inpDesc,
						Error:       inpErr,
						ShowSearch:  inpSearch,
						Clearable:   inpClearable,
						Disabled:    inpDisabled,
						State:       inpState,
						Width:       inpWidth,
					})
				})

				sectionTitle(c, t, "Examples")
				mat := []matrixCell{}
				for _, preset := range []struct {
					label string
					val   string
					props forms.InputProps
				}{
					{tr(c, "Default", "默认"), "Default value", forms.InputProps{Placeholder: "Type something..."}},
					{tr(c, "With prefix", "带前缀"), "Prefixed value", forms.InputProps{Prefix: "KEY"}},
					{tr(c, "Search + clear", "搜索 + 清空"), "Search value", forms.InputProps{ShowSearch: true, Clearable: true}},
					{tr(c, "Prefix + search", "前缀 + 搜索"), "Clearable value", forms.InputProps{Prefix: "TAG", ShowSearch: true, Clearable: true}},
					{tr(c, "Warning", "警告态"), "Warning value", forms.InputProps{Prefix: "WRN", State: forms.StateWarning}},
					{tr(c, "Error", "错误态"), "Error value", forms.InputProps{Prefix: "ERR", State: forms.StateError}},
					{tr(c, "Disabled", "禁用态"), "Disabled value", forms.InputProps{Prefix: "DIS", Disabled: true}},
				} {
					pr := preset
					mat = append(mat, matrixCell{
						Label: pr.label,
						Preview: func() {
							v := pr.val
							forms.Input(c, &v, pr.props)
						},
					})
				}
				host.matrixCard(c, t, "input-matrix", `forms.Input(c, &value, forms.InputProps{Placeholder: "Type something..."})
forms.Input(c, &value, forms.InputProps{Prefix: "KEY"})
forms.Input(c, &value, forms.InputProps{ShowSearch: true, Clearable: true})
forms.Input(c, &value, forms.InputProps{State: forms.StateWarning})
forms.Input(c, &value, forms.InputProps{State: forms.StateError})
forms.Input(c, &value, forms.InputProps{Disabled: true})`, 2, mat)

				host.exampleCard(c, t, "input-search", tr(c, "INPUT · Search & clear", "INPUT · 搜索与清空"), `forms.Input(c, &query, forms.InputProps{
	Placeholder: "Search components...",
	Prefix:      "KEY",
	ShowSearch:  true,
	Clearable:   true,
})`, func() {
					v := "Light × Cobalt"
					forms.Input(c, &v, forms.InputProps{Placeholder: "Search components...", Prefix: "KEY", ShowSearch: true, Clearable: true})
				})

				host.exampleCard(c, t, "input-error", tr(c, "INPUT · Error validation", "INPUT · 错误校验态"), `forms.Input(c, &value, forms.InputProps{
	Placeholder: "Invalid value",
	Prefix:      "ERR",
	State:       forms.StateError,
})`, func() {
					v := "Invalid badge ID"
					forms.Input(c, &v, forms.InputProps{Placeholder: "Invalid value", Prefix: "ERR", State: forms.StateError})
				})
			},
		},
		{
			ID:       "controls",
			Category: "FORMS",
			Name:     "Checkbox & Switch",
			Pkg:      "ink/forms",
			Summary:   "Flat square checkbox and 30×16 compact switch with quiet desaturated disabled styling (no hatch).",
			SummaryZH: "扁平方形复选框与 30×16 紧凑开关，禁用态统一安静灰化（无斜纹）。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "controls-usage", func() string {
					fields := []string{}
					if ctrlDis {
						fields = append(fields, "Disabled: true")
					}
					l1 := snippetCall("forms.Checkbox(c, \"Enable 1.5px ordered dither grain\", &checked", "forms.CheckProps", fields...)
					l2 := snippetCall("forms.Switch(c, \"Enable global paper grain overlay\", &enabled", "forms.CheckProps", fields...)
					return l1 + "\n" + l2
				}, func() {
					chkVal = true
					swVal = true
					ctrlDis = false
				}, func() {
					controlSwitch(c, t, "Disabled", "ct-dis", &ctrlDis)
					controlSwitch(c, t, "Checkbox Checked", "ct-chk", &chkVal)
					controlSwitch(c, t, "Switch Checked", "ct-sw", &swVal)
				}, func() {
					ui.Column(c).Gap(t.Space(3)).AlignItems(ui.Start).Children(func() {
						forms.Checkbox(c.Key("pv-chk"), "Enable 1.5px ordered dither grain", &chkVal, forms.CheckProps{Disabled: ctrlDis})
						forms.Switch(c.Key("pv-sw"), "Enable global paper grain overlay", &swVal, forms.CheckProps{Disabled: ctrlDis})
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "controls-matrix", `forms.Checkbox(c, "Enabled", &checked)
forms.Switch(c, "Paper grain", &enabled)
// Disabled state dims quietly to neutral gray`, 2, []matrixCell{
					{"Checkbox · on / off", func() {
						a, b := true, false
						ui.Column(c).Gap(t.Space(2)).Children(func() {
							forms.Checkbox(c, "Checked", &a)
							forms.Checkbox(c, "Unchecked", &b)
						})
					}},
					{"Switch · on / off", func() {
						a, b := true, false
						ui.Column(c).Gap(t.Space(2)).Children(func() {
							forms.Switch(c, "On", &a)
							forms.Switch(c, "Off", &b)
						})
					}},
				})

				host.exampleCard(c, t, "controls-disabled", tr(c, "CHECKBOX & SWITCH · Disabled state", "CHECKBOX & SWITCH · 禁用态"), `forms.Checkbox(c, "Disabled checkbox", &checked, forms.CheckProps{Disabled: true})
forms.Switch(c, "Disabled switch", &enabled, forms.CheckProps{Disabled: true})`, func() {
					a, b := true, false
					ui.Column(c).Gap(t.Space(2.5)).AlignItems(ui.Start).Children(func() {
						forms.Checkbox(c, "Disabled checkbox", &a, forms.CheckProps{Disabled: true})
						forms.Switch(c, "Disabled switch", &b, forms.CheckProps{Disabled: true})
					})
				})
			},
		},
		{
			ID:       "slider",
			Category: "FORMS",
			Name:     "Slider",
			Pkg:      "ink/forms",
			Summary:   "Restrained 4px solid track slider with a 0px square thumb tracking real track width across frames.",
			SummaryZH: "克制的 4px 纯实色滑块与 0px 方块滑柄，跨帧持久追踪真实轨道宽度。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "slider-usage", sliderCode, func() {
					sliderVal = 0.62
					sliderMin = 0
					sliderMax = 1
					sliderLabel = "GAIN"
					sliderValueText = ""
					sliderDis = false
				}, func() {
					controlRow(c, t, "Label", func() {
						forms.Input(c, &sliderLabel, forms.InputProps{Placeholder: "NORMAL"})
					})
					controlRow(c, t, "ValueText", func() {
						forms.Input(c, &sliderValueText, forms.InputProps{Placeholder: "Auto percent"})
					})
					controlRow(c, t, "Range", func() {
						choiceButtons(c, "sl-range", []choiceItem{
							{"0–1", sliderMin == 0 && sliderMax == 1, func() { sliderMin, sliderMax = 0, 1; sliderVal = 0.62 }},
							{"0–100", sliderMin == 0 && sliderMax == 100, func() { sliderMin, sliderMax = 0, 100; sliderVal = 62 }},
							{"-50–50", sliderMin == -50 && sliderMax == 50, func() { sliderMin, sliderMax = -50, 50; sliderVal = 12 }},
						})
					})
					controlSwitch(c, t, "Disabled", "sl-dis", &sliderDis)
					controlRow(c, t, "Value", func() {
						forms.Slider(c, "sl-val", &sliderVal, forms.SliderProps{Min: sliderMin, Max: sliderMax, ValueText: snippetFloat(sliderVal)})
					})
				}, func() {
					forms.Slider(c, "pv-slider", &sliderVal, forms.SliderProps{
						Label:     sliderLabel,
						Min:       sliderMin,
						Max:       sliderMax,
						ValueText: sliderValueText,
						Disabled:  sliderDis,
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "slider-matrix", `forms.Slider(c, "gain", &value, forms.SliderProps{Label: "GAIN"})
forms.Slider(c, "locked", &value, forms.SliderProps{Label: "LOCKED", Disabled: true})`, 2, []matrixCell{
					{"NORMAL", func() {
						v := float32(0.35)
						forms.Slider(c, "mx-s1", &v, forms.SliderProps{Label: "NORMAL"})
					}},
					{"LOCKED", func() {
						v := float32(0.75)
						forms.Slider(c, "mx-s2", &v, forms.SliderProps{Label: "LOCKED", Disabled: true})
					}},
				})

				host.exampleCard(c, t, "slider-range", tr(c, "SLIDER · Percentage range", "SLIDER · 百分比量程"), `forms.Slider(c, "opacity", &value, forms.SliderProps{
	Label:     "OPACITY",
	Min:       0,
	Max:       100,
	ValueText: "62%",
})`, func() {
					v := float32(62)
					forms.Slider(c, "sl-op", &v, forms.SliderProps{Label: "OPACITY", Min: 0, Max: 100, ValueText: "62%"})
				})
			},
		},
		{
			ID:       "select",
			Category: "FORMS",
			Name:     "Select",
			Pkg:      "ink/forms",
			Summary:   "0px single-border dropdown selector built on ui.SelectBase with an ElevationSM floating menu.",
			SummaryZH: "0px 白底单框下拉选择器（基于原生 ui.SelectBase），展开悬浮菜单使用 ElevationSM 浮层投影。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				opts := []forms.SelectOption{
					{Value: "cobalt", Label: "Cobalt Blue"},
					{Value: "pine", Label: "Pine Green"},
					{Value: "ochre", Label: "Ochre"},
					{Value: "disabled", Label: "Archived", Disabled: true},
				}
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "select-usage", selectCode, func() {
					selectVal = "cobalt"
					selectPlaceholder = "Select theme color"
					selectDesc = ""
					selectErr = ""
					selectDis = false
					selectState = forms.StateDefault
					selectWidth = 0
				}, func() {
					controlRow(c, t, "Placeholder", func() {
						forms.Input(c, &selectPlaceholder, forms.InputProps{Placeholder: "Select theme..."})
					})
					controlRow(c, t, "Description", func() {
						forms.Input(c, &selectDesc, forms.InputProps{Placeholder: "Helper text"})
					})
					controlRow(c, t, "Error", func() {
						forms.Input(c, &selectErr, forms.InputProps{Placeholder: "Empty means valid"})
					})
					controlSwitch(c, t, "Disabled", "sel-dis", &selectDis)
					controlRow(c, t, "State", func() {
						choiceButtons(c, "sel-state", []choiceItem{
							{"Default", selectState == forms.StateDefault, func() { selectState = forms.StateDefault }},
							{"Warning", selectState == forms.StateWarning, func() { selectState = forms.StateWarning }},
							{"Error", selectState == forms.StateError, func() { selectState = forms.StateError }},
						})
					})
					controlRow(c, t, "Width", func() {
						vt := "Auto"
						if selectWidth > 0 {
							vt = snippetFloat(selectWidth) + "px"
						}
						forms.Slider(c, "sel-w", &selectWidth, forms.SliderProps{Min: 0, Max: 360, ValueText: vt})
					})
				}, func() {
					forms.Select(c, "pv-sel", &selectVal, opts, forms.SelectProps{
						Placeholder: selectPlaceholder,
						Description: selectDesc,
						Error:       selectErr,
						Disabled:    selectDis,
						State:       selectState,
						Width:       selectWidth,
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "select-matrix", `forms.Select(c, "theme", &value, options)
forms.Select(c, "theme", &value, options, forms.SelectProps{State: forms.StateWarning})
forms.Select(c, "theme", &value, options, forms.SelectProps{State: forms.StateError})
forms.Select(c, "theme", &value, options, forms.SelectProps{Disabled: true})`, 2, []matrixCell{
					{"Default", func() {
						v := "cobalt"
						forms.Select(c, "mx-sel-d", &v, opts)
					}},
					{"Warning", func() {
						v := "pine"
						forms.Select(c, "mx-sel-w", &v, opts, forms.SelectProps{State: forms.StateWarning})
					}},
					{"Error", func() {
						v := "ochre"
						forms.Select(c, "mx-sel-e", &v, opts, forms.SelectProps{State: forms.StateError})
					}},
					{"Disabled", func() {
						v := "cobalt"
						forms.Select(c, "mx-sel-x", &v, opts, forms.SelectProps{Disabled: true})
					}},
				})

				host.exampleCard(c, t, "select-warning", tr(c, "SELECT · Warning state", "SELECT · 警告态"), `forms.Select(c, "theme", &value, options, forms.SelectProps{
	Placeholder: "Select theme color",
	State:       forms.StateWarning,
})`, func() {
					v := "pine"
					forms.Select(c, "ex-sel-w", &v, opts, forms.SelectProps{Placeholder: "Select theme color", State: forms.StateWarning})
				})
			},
		},
		{
			ID:       "radio",
			Category: "FORMS",
			Name:     "RadioGroup",
			Pkg:      "ink/forms",
			Summary:   "Sharp 0px radio group built on ui.RadioBase with arrow-key navigation, vertical/horizontal layout, and disabled state.",
			SummaryZH: "锐利 0px 单选框组（基于原生 ui.RadioBase），支持方向键导航、横向/纵向排布与禁用态。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				opts := []forms.RadioOption{
					{Value: "light", Label: "Light · Neutral Paper"},
					{Value: "dark", Label: "Dark · Carbon Charcoal"},
					{Value: "auto", Label: "System (disabled)", Disabled: true},
				}
				radioCode := func() string {
					fields := []string{}
					if radioLabel != "" {
						fields = append(fields, snippetField("Label", snippetQuote(radioLabel)))
					}
					if radioHorizontal {
						fields = append(fields, "Horizontal: true")
					}
					if radioDis {
						fields = append(fields, "Disabled: true")
					}
					if f := validationStateField(radioState); f != "" {
						fields = append(fields, f)
					}
					if radioDesc != "" {
						fields = append(fields, snippetField("Description", snippetQuote(radioDesc)))
					}
					if radioErr != "" {
						fields = append(fields, snippetField("Error", snippetQuote(radioErr)))
					}
					if radioWidth > 0 {
						fields = append(fields, snippetField("Width", snippetFloat(radioWidth)))
					}
					return snippetCall("forms.RadioGroup(c, &value, options", "forms.RadioGroupProps", fields...)
				}
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "radio-usage", radioCode, func() {
					radioVal = "light"
					radioLabel = "Theme"
					radioHorizontal = false
					radioDis = false
					radioState = forms.StateDefault
					radioWidth = 0
					radioDesc = ""
					radioErr = ""
				}, func() {
					controlRow(c, t, "Label", func() {
						forms.Input(c, &radioLabel, forms.InputProps{Placeholder: "Theme"})
					})
					controlSwitch(c, t, "Horizontal", "rd-hor", &radioHorizontal)
					controlSwitch(c, t, "Disabled", "rd-dis", &radioDis)
					controlRow(c, t, "State", func() {
						choiceButtons(c, "rd-state", []choiceItem{
							{"Default", radioState == forms.StateDefault, func() { radioState = forms.StateDefault }},
							{"Warning", radioState == forms.StateWarning, func() { radioState = forms.StateWarning }},
							{"Error", radioState == forms.StateError, func() { radioState = forms.StateError }},
						})
					})
					controlRow(c, t, "Description", func() {
						forms.Input(c, &radioDesc, forms.InputProps{Placeholder: "Helper text"})
					})
					controlRow(c, t, "Error", func() {
						forms.Input(c, &radioErr, forms.InputProps{Placeholder: "Empty means valid"})
					})
					controlRow(c, t, "Width", func() {
						vt := "Auto"
						if radioWidth > 0 {
							vt = snippetFloat(radioWidth) + "px"
						}
						forms.Slider(c, "rd-w", &radioWidth, forms.SliderProps{Min: 0, Max: 360, ValueText: vt})
					})
					controlRow(c, t, "Value", func() {
						choiceButtons(c, "rd-val", []choiceItem{
							{"Light", radioVal == "light", func() { radioVal = "light" }},
							{"Dark", radioVal == "dark", func() { radioVal = "dark" }},
						})
					})
				}, func() {
					forms.RadioGroup(c, &radioVal, opts, forms.RadioGroupProps{
						Label:       radioLabel,
						Horizontal:  radioHorizontal,
						Disabled:    radioDis,
						State:       radioState,
						Width:       radioWidth,
						Description: radioDesc,
						Error:       radioErr,
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "radio-matrix", `forms.RadioGroup(c, &value, options)
forms.RadioGroup(c, &value, options, forms.RadioGroupProps{Horizontal: true})
forms.RadioGroup(c, &value, options, forms.RadioGroupProps{Disabled: true})`, 2, []matrixCell{
					{"Vertical", func() {
						v := "light"
						forms.RadioGroup(c, &v, opts)
					}},
					{"Horizontal", func() {
						v := "dark"
						forms.RadioGroup(c, &v, opts, forms.RadioGroupProps{Horizontal: true})
					}},
					{"Disabled", func() {
						v := "light"
						forms.RadioGroup(c, &v, opts, forms.RadioGroupProps{Disabled: true})
					}},
				})

				host.exampleCard(c, t, "radio-horizontal", tr(c, "RADIOGROUP · Horizontal layout", "RADIOGROUP · 横向排布"), `forms.RadioGroup(c, &value, options, forms.RadioGroupProps{
	Horizontal: true,
})`, func() {
					v := "dark"
					forms.RadioGroup(c, &v, opts, forms.RadioGroupProps{Horizontal: true})
				})
			},
		},
		{
			ID:       "textarea",
			Category: "FORMS",
			Name:     "Textarea",
			Pkg:      "ink/forms",
			Summary:   "Multi-line text area built on ui.TextAreaBase with Warning / Error / Disabled states and single-border focus.",
			SummaryZH: "多行白底文本域（基于原生 ui.TextAreaBase），支持 Warning / Error / Disabled 与单框聚焦。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "textarea-usage", textareaCode, func() {
					textareaVal = "Sharp Print Brutalism × Restrained E-Ink.\nBuilt on MyGo native primitives with keyboard navigation and accessibility."
					taPlaceholder = "Enter notes..."
					taDesc = ""
					taErr = ""
					taDisabled = false
					taState = forms.StateDefault
					taMinH = 96
					taWidth = 0
				}, func() {
					controlRow(c, t, "Placeholder", func() {
						forms.Input(c, &taPlaceholder, forms.InputProps{Placeholder: "Enter notes..."})
					})
					controlRow(c, t, "Description", func() {
						forms.Input(c, &taDesc, forms.InputProps{Placeholder: "Helper text"})
					})
					controlRow(c, t, "Error", func() {
						forms.Input(c, &taErr, forms.InputProps{Placeholder: "Empty means valid"})
					})
					controlSwitch(c, t, "Disabled", "ta-dis", &taDisabled)
					controlRow(c, t, "State", func() {
						choiceButtons(c, "ta-state", []choiceItem{
							{"Default", taState == forms.StateDefault, func() { taState = forms.StateDefault }},
							{"Warning", taState == forms.StateWarning, func() { taState = forms.StateWarning }},
							{"Error", taState == forms.StateError, func() { taState = forms.StateError }},
						})
					})
					controlRow(c, t, "MinHeight", func() {
						forms.Slider(c, "ta-h", &taMinH, forms.SliderProps{Min: 48, Max: 200, ValueText: snippetFloat(taMinH) + "px"})
					})
					controlRow(c, t, "Width", func() {
						vt := "Auto"
						if taWidth > 0 {
							vt = snippetFloat(taWidth) + "px"
						}
						forms.Slider(c, "ta-w", &taWidth, forms.SliderProps{Min: 0, Max: 480, ValueText: vt})
					})
				}, func() {
					forms.Textarea(c, &textareaVal, forms.TextareaProps{
						Placeholder: taPlaceholder,
						Description: taDesc,
						Error:       taErr,
						Disabled:    taDisabled,
						State:       taState,
						MinHeight:   taMinH,
						Width:       taWidth,
					})
				})

				sectionTitle(c, t, "Examples")
				makeCell := func(label string, val string, props forms.TextareaProps) matrixCell {
					return matrixCell{
						Label: label,
						Preview: func() {
							v := val
							forms.Textarea(c, &v, props)
						},
					}
				}
				host.matrixCard(c, t, "textarea-matrix", `forms.Textarea(c, &value, forms.TextareaProps{MinHeight: 68})
forms.Textarea(c, &value, forms.TextareaProps{MinHeight: 68, State: forms.StateWarning})
forms.Textarea(c, &value, forms.TextareaProps{MinHeight: 68, State: forms.StateError})
forms.Textarea(c, &value, forms.TextareaProps{MinHeight: 68, Disabled: true})`, 2, []matrixCell{
					makeCell("Default", "Normal multi-line text", forms.TextareaProps{MinHeight: 68}),
					makeCell("Warning", "Warning message text", forms.TextareaProps{MinHeight: 68, State: forms.StateWarning}),
					makeCell("Error", "Invalid multi-line text", forms.TextareaProps{MinHeight: 68, State: forms.StateError}),
					makeCell("Disabled", "Disabled multi-line input", forms.TextareaProps{MinHeight: 68, Disabled: true}),
				})

				host.exampleCard(c, t, "textarea-note", tr(c, "TEXTAREA · Multi-line note", "TEXTAREA · 多行说明"), `forms.Textarea(c, &note, forms.TextareaProps{
	Placeholder: "Enter notes...",
	MinHeight:   96,
})`, func() {
					v := "Sharp Print Brutalism × Restrained E-Ink."
					forms.Textarea(c, &v, forms.TextareaProps{Placeholder: "Enter notes...", MinHeight: 96})
				})
				_ = fmt.Sprintf
				_ = actions.Primary
				_ = data.CardFlat
			},
		},
		{
			ID:       "number-field",
			Category: "FORMS",
			Name:     "NumberField",
			Pkg:      "ink/forms",
			Summary:   "Numeric input with Minus/Plus steppers, optional Min/Max/Step/Precision, Up/Down stepping, unit suffix, and automatic error border.",
			SummaryZH: "带 Minus / Plus 步进按钮的数值输入，支持 Min / Max / Step / Precision、上下方向键步进、单位后缀与错误态自动边框。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "number-field-usage", numberFieldCode, func() {
					nfVal = 42
					nfLabel = "Quantity"
					nfDesc = ""
					nfErr = ""
					nfMin = 0
					nfMax = 100
					nfStep = 1
					nfPrecision = -1
					nfSuffix = "kg"
					nfDisabled = false
					nfState = forms.StateDefault
					nfWidth = 0
				}, func() {
					controlRow(c, t, "Label", func() {
						forms.Input(c, &nfLabel, forms.InputProps{Placeholder: "Quantity"})
					})
					controlRow(c, t, "Description", func() {
						forms.Input(c, &nfDesc, forms.InputProps{Placeholder: "Helper text"})
					})
					controlRow(c, t, "Error", func() {
						forms.Input(c, &nfErr, forms.InputProps{Placeholder: "Empty means valid"})
					})
					controlRow(c, t, "Range", func() {
						choiceButtons(c, "nf-range", []choiceItem{
							{"0–100", nfMin == 0 && nfMax == 100, func() { nfMin, nfMax = 0, 100; nfVal = 42 }},
							{"0–10", nfMin == 0 && nfMax == 10, func() { nfMin, nfMax = 0, 10; nfVal = 5 }},
							{"-50–50", nfMin == -50 && nfMax == 50, func() { nfMin, nfMax = -50, 50; nfVal = 12 }},
						})
					})
					controlRow(c, t, "Step", func() {
						choiceButtons(c, "nf-step", []choiceItem{
							{"1", nfStep == 1, func() { nfStep = 1 }},
							{"0.5", nfStep == 0.5, func() { nfStep = 0.5 }},
							{"0.25", nfStep == 0.25, func() { nfStep = 0.25 }},
						})
					})
					controlRow(c, t, "Precision", func() {
						choiceButtons(c, "nf-prec", []choiceItem{
							{"Auto", nfPrecision < 0, func() { nfPrecision = -1 }},
							{"0", nfPrecision == 0, func() { nfPrecision = 0 }},
							{"2", nfPrecision == 2, func() { nfPrecision = 2 }},
							{"3", nfPrecision == 3, func() { nfPrecision = 3 }},
						})
					})
					controlRow(c, t, "Suffix", func() {
						forms.Input(c, &nfSuffix, forms.InputProps{Placeholder: "No unit"})
					})
					controlRow(c, t, "State", func() {
						choiceButtons(c, "nf-state", []choiceItem{
							{"Default", nfState == forms.StateDefault, func() { nfState = forms.StateDefault }},
							{"Warning", nfState == forms.StateWarning, func() { nfState = forms.StateWarning }},
							{"Error", nfState == forms.StateError, func() { nfState = forms.StateError }},
						})
					})
					controlSwitch(c, t, "Disabled", "nf-dis", &nfDisabled)
					controlRow(c, t, "Width", func() {
						vt := "Auto"
						if nfWidth > 0 {
							vt = snippetFloat(nfWidth) + "px"
						}
						forms.Slider(c, "nf-w", &nfWidth, forms.SliderProps{Min: 0, Max: 360, ValueText: vt})
					})
				}, func() {
					props := forms.NumberFieldProps{
						Label:       nfLabel,
						Suffix:      nfSuffix,
						Description: nfDesc,
						Error:       nfErr,
						Min:         &nfMin,
						Max:         &nfMax,
						Step:        nfStep,
						Disabled:    nfDisabled,
						State:       nfState,
						Width:       nfWidth,
					}
					if nfPrecision >= 0 {
						p := nfPrecision
						props.Precision = &p
					}
					forms.NumberField(c, "nf-pv", &nfVal, props)
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "number-field-matrix", `min, max := 0.0, 100.0
forms.NumberField(c, "qty", &value, forms.NumberFieldProps{Min: &min, Max: &max, Step: 1})
sizeMin, sizeMax := 0.0, 50.0
precision := 1
forms.NumberField(c, "size", &value, forms.NumberFieldProps{Min: &sizeMin, Max: &sizeMax, Step: 0.5, Precision: &precision, Suffix: "cm"})
forms.NumberField(c, "qty", &value, forms.NumberFieldProps{State: forms.StateWarning})
forms.NumberField(c, "qty", &value, forms.NumberFieldProps{Error: "Out of stock"})
forms.NumberField(c, "qty", &value, forms.NumberFieldProps{Disabled: true})`, 2, []matrixCell{
					{tr(c, "Default", "默认"), func() {
						v := 42.0
						min, max := 0.0, 100.0
						forms.NumberField(c, "nf-m1", &v, forms.NumberFieldProps{Min: &min, Max: &max, Step: 1})
					}},
					{tr(c, "Unit + decimal step", "单位 + 小数步长"), func() {
						v := 12.5
						min, max := 0.0, 50.0
						p := 1
						forms.NumberField(c, "nf-m2", &v, forms.NumberFieldProps{Min: &min, Max: &max, Step: 0.5, Precision: &p, Suffix: "cm"})
					}},
					{tr(c, "Warning", "警告态"), func() {
						v := 8.0
						min, max := 0.0, 10.0
						forms.NumberField(c, "nf-m3", &v, forms.NumberFieldProps{Label: "WarnQty", Min: &min, Max: &max, Step: 1, State: forms.StateWarning})
					}},
					{tr(c, "Error", "错误态"), func() {
						v := 3.0
						min, max := 0.0, 10.0
						forms.NumberField(c, "nf-m4", &v, forms.NumberFieldProps{Label: "ErrorQty", Min: &min, Max: &max, Step: 1, Error: "Out of stock"})
					}},
					{tr(c, "Disabled", "禁用态"), func() {
						v := 5.0
						min, max := 0.0, 10.0
						forms.NumberField(c, "nf-m5", &v, forms.NumberFieldProps{Label: "DisabledQty", Min: &min, Max: &max, Step: 1, Disabled: true})
					}},
					{tr(c, "At maximum", "边界禁用"), func() {
						v := 10.0
						min, max := 0.0, 10.0
						forms.NumberField(c, "nf-m6", &v, forms.NumberFieldProps{Label: "MaxQty", Min: &min, Max: &max, Step: 1})
					}},
				})

				host.exampleCard(c, t, "number-field-unit", tr(c, "NUMBERFIELD · Quantity & unit", "NUMBERFIELD · 数量与单位"), `min, max := 0.0, 100.0
forms.NumberField(c, "qty", &value, forms.NumberFieldProps{
	Label:       "Quantity",
	Suffix:      "kg",
	Min:         &min,
	Max:         &max,
	Step:        1,
	Description: "Use Up/Down arrow keys to step",
})`, func() {
					v := 42.0
					min, max := 0.0, 100.0
					forms.NumberField(c, "nf-ex-unit", &v, forms.NumberFieldProps{
						Label:       "Quantity",
						Suffix:      "kg",
						Min:         &min,
						Max:         &max,
						Step:        1,
						Description: "Use Up/Down arrow keys to step",
					})
				})

				host.exampleCard(c, t, "number-field-error", tr(c, "NUMBERFIELD · Precision & error", "NUMBERFIELD · 小数精度与错误态"), `min, max := 0.0, 10.0
precision := 2
forms.NumberField(c, "weight", &value, forms.NumberFieldProps{
	Label:       "Weight",
	Suffix:      "kg",
	Min:         &min,
	Max:         &max,
	Step:        0.25,
	Precision:   &precision,
	Error:       "Weight must be between 0 and 10 kg",
})`, func() {
					v := 1.5
					min, max := 0.0, 10.0
					p := 2
					forms.NumberField(c, "nf-ex-error", &v, forms.NumberFieldProps{
						Label:     "Weight",
						Suffix:    "kg",
						Min:       &min,
						Max:       &max,
						Step:      0.25,
						Precision: &p,
						Error:     "Weight must be between 0 and 10 kg",
					})
				})
			},
		},
	}
}
