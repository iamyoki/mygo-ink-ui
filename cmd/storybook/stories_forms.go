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

func formsStories() []storyModule {
	inpText := "亮色 × 钴蓝"
	inpPrefix := "KEY"
	inpSearch := true
	inpClearable := true
	inpDisabled := false
	inpState := forms.StateDefault

	chkVal := true
	swVal := true
	ctrlDis := false

	sliderVal := float32(0.62)
	sliderDis := false

	selectVal := "cobalt"
	selectDis := false
	selectState := forms.StateDefault

	radioVal := "light"
	textareaVal := "Sharp Print Brutalism × Restrained E-Ink.\n基于 MyGo 原生组件封装，键盘导航与无障碍开箱即用。"

	return []storyModule{
		{
			ID:       "input",
			Category: "FORMS",
			Name:     "Input",
			Pkg:      "ink/forms",
			Summary:  "白底 0px 输入框，支持搜索图标、前缀、清空、聚焦全选及 Default / Warning / Error / Disabled 状态。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				data.Card(c, func() {
					sPlain, sPre, sSrc, sClr, sWrn, sErr, sDis := "默认无前缀", "带前缀示例", "带搜索图标", "带清空按钮", "警告状态", "错误状态", "已禁用"
					ui.Column(c).FillWidth().Gap(t.Space(2.5)).Children(func() {
						forms.Input(c.Key("mx-ip"), &sPlain, forms.InputProps{Placeholder: "请输入内容..."})
						forms.Input(c.Key("mx-ipr"), &sPre, forms.InputProps{Prefix: "KEY"})
						forms.Input(c.Key("mx-is"), &sSrc, forms.InputProps{ShowSearch: true, Clearable: true})
						forms.Input(c.Key("mx-ic"), &sClr, forms.InputProps{Prefix: "TAG", ShowSearch: true, Clearable: true})
						forms.Input(c.Key("mx-iw"), &sWrn, forms.InputProps{Prefix: "WRN", State: forms.StateWarning})
						forms.Input(c.Key("mx-ie"), &sErr, forms.InputProps{Prefix: "ERR", State: forms.StateError})
						forms.Input(c.Key("mx-ix"), &sDis, forms.InputProps{Prefix: "DIS", Disabled: true})
					})
				}, data.CardProps{Variant: data.CardFlat, IndexLabel: "COMMON COMBINATIONS", HeaderNote: "7 CASES"})
				code := fmt.Sprintf("forms.Input(c, &val, forms.InputProps{\n\tPlaceholder: \"搜索组件...\",\n\tPrefix:      %q,\n\tShowSearch:  %v,\n\tClearable:   %v,\n\tDisabled:    %v,\n\tState:       %s,\n})", inpPrefix, inpSearch, inpClearable, inpDisabled, validationStateName(inpState))
				host.variantBlock(c, t, "inp-main", "INPUT · 白底输入框", code, func() {
					forms.Input(c, &inpText, forms.InputProps{
						Placeholder: "搜索组件...",
						Prefix:      inpPrefix,
						ShowSearch:  inpSearch,
						Clearable:   inpClearable,
						Disabled:    inpDisabled,
						State:       inpState,
					})
				}, func() {
					controlRow(c, t, "搜索图标", func() { forms.Switch(c.Key("in-src"), "", &inpSearch) })
					controlRow(c, t, "可清空", func() { forms.Switch(c.Key("in-clr"), "", &inpClearable) })
					controlRow(c, t, "禁用状态", func() { forms.Switch(c.Key("in-dis"), "", &inpDisabled) })
					ui.Row(c).FillWidth().Gap(4).Children(func() {
						if actions.Button(c.Key("is-d"), "默认", actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: inpState == forms.StateDefault}).Clicked() {
							inpState = forms.StateDefault
						}
						if actions.Button(c.Key("is-w"), "警告", actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: inpState == forms.StateWarning}).Clicked() {
							inpState = forms.StateWarning
						}
						if actions.Button(c.Key("is-e"), "错误", actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: inpState == forms.StateError}).Clicked() {
							inpState = forms.StateError
						}
					})
				})
			},
		},
		{
			ID:       "controls",
			Category: "FORMS",
			Name:     "Checkbox & Switch",
			Pkg:      "ink/forms",
			Summary:  "扁平方形复选框与 30×16 紧凑开关，禁用态统一安静灰化（无斜纹）。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				code := fmt.Sprintf("forms.Checkbox(c, \"启用纸纹\", &chk, forms.CheckProps{Disabled: %v})\nforms.Switch(c, \"暗色模式\", &sw, forms.CheckProps{Disabled: %v})", ctrlDis, ctrlDis)
				host.variantBlock(c, t, "ctrl-main", "CHECKBOX & SWITCH", code, func() {
					forms.Checkbox(c.Key("st-chk"), "启用 1.5px 有序抖动底纹", &chkVal, forms.CheckProps{Disabled: ctrlDis})
					forms.Switch(c.Key("st-tog"), "启用全局纸纹叠加", &swVal, forms.CheckProps{Disabled: ctrlDis})
				}, func() {
					controlRow(c, t, "禁用状态", func() { forms.Switch(c.Key("ct-dis"), "", &ctrlDis) })
				})
			},
		},
		{
			ID:       "slider",
			Category: "FORMS",
			Name:     "Slider",
			Pkg:      "ink/forms",
			Summary:  "克制的 4px 纯实色滑块与 0px 方块滑柄，跨帧持久追踪真实轨道宽度。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				data.Card(c, func() {
					v1, v2 := float32(0.35), float32(0.75)
					forms.Slider(c, "mx-s1", &v1, forms.SliderProps{Label: "NORMAL"})
					forms.Slider(c, "mx-s2", &v2, forms.SliderProps{Label: "LOCKED", Disabled: true})
				}, data.CardProps{Variant: data.CardFlat, IndexLabel: "ALL VARIANTS MATRIX"})
				code := fmt.Sprintf("forms.Slider(c, \"gain\", &val, forms.SliderProps{Label: \"GAIN\", Disabled: %v})", sliderDis)
				host.variantBlock(c, t, "slider-play", "SLIDER · 实色克制滑块", code, func() {
					forms.Slider(c, "pv-sl", &sliderVal, forms.SliderProps{Label: "GAIN", Disabled: sliderDis})
				}, func() {
					controlRow(c, t, "禁用状态", func() { forms.Switch(c.Key("sl-dis"), "", &sliderDis) })
				})
			},
		},
		{
			ID:       "select",
			Category: "FORMS",
			Name:     "Select",
			Pkg:      "ink/forms",
			Summary:  "0px 白底单框下拉选择器（基于原生 ui.SelectBase），展开悬浮菜单使用 ElevationSM 浮层投影。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				opts := []forms.SelectOption{
					{Value: "cobalt", Label: "Cobalt Blue · 钴蓝"},
					{Value: "pine", Label: "Pine Green · 松绿"},
					{Value: "ochre", Label: "Ochre · 赭黄"},
					{Value: "disabled", Label: "Archived · 已归档", Disabled: true},
				}
				data.Card(c, func() {
					v1, v2, v3, v4 := "cobalt", "pine", "ochre", "cobalt"
					ui.Column(c).FillWidth().Gap(t.Space(2.5)).Children(func() {
						forms.Select(c, "mx-sel-d", &v1, opts)
						forms.Select(c, "mx-sel-w", &v2, opts, forms.SelectProps{State: forms.StateWarning})
						forms.Select(c, "mx-sel-e", &v3, opts, forms.SelectProps{State: forms.StateError})
						forms.Select(c, "mx-sel-x", &v4, opts, forms.SelectProps{Disabled: true})
					})
				}, data.CardProps{Variant: data.CardFlat, IndexLabel: "ALL STATES MATRIX", HeaderNote: "4 STATES"})
				code := fmt.Sprintf("forms.Select(c, \"accent\", &val, options, forms.SelectProps{\n\tPlaceholder: \"选择主题色\",\n\tDisabled:    %v,\n\tState:       %s,\n})", selectDis, validationStateName(selectState))
				host.variantBlock(c, t, "select-play", "SELECT · 下拉选择器", code, func() {
					forms.Select(c, "pv-sel", &selectVal, opts, forms.SelectProps{
						Placeholder: "选择主题色",
						Disabled:    selectDis,
						State:       selectState,
					})
				}, func() {
					controlRow(c, t, "禁用状态", func() { forms.Switch(c.Key("sel-dis"), "", &selectDis) })
					ui.Row(c).FillWidth().Gap(4).Children(func() {
						if actions.Button(c.Key("ss-d"), "默认", actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: selectState == forms.StateDefault}).Clicked() {
							selectState = forms.StateDefault
						}
						if actions.Button(c.Key("ss-w"), "警告", actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: selectState == forms.StateWarning}).Clicked() {
							selectState = forms.StateWarning
						}
						if actions.Button(c.Key("ss-e"), "错误", actions.ButtonProps{Variant: actions.Ghost, Compact: true, Active: selectState == forms.StateError}).Clicked() {
							selectState = forms.StateError
						}
					})
				})
			},
		},
		{
			ID:       "radio",
			Category: "FORMS",
			Name:     "RadioGroup",
			Pkg:      "ink/forms",
			Summary:  "锐利 0px 单选框组（基于原生 ui.RadioBase），支持方向键导航、横向/纵向排布与禁用态。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				opts := []forms.RadioOption{
					{Value: "light", Label: "亮色 · Neutral Paper"},
					{Value: "dark", Label: "暗色 · Carbon Charcoal"},
					{Value: "auto", Label: "跟随系统（禁用示例）", Disabled: true},
				}
				host.variantBlock(c, t, "radio-main", "RADIOGROUP · 单选框组", "forms.RadioGroup(c, &val, options)", func() {
					forms.RadioGroup(c, &radioVal, opts)
				}, nil)
				host.variantBlock(c, t, "radio-h", "RADIOGROUP · 横向排布", "forms.RadioGroup(c, &val, options, forms.RadioGroupProps{Horizontal: true})", func() {
					forms.RadioGroup(c, &radioVal, opts, forms.RadioGroupProps{Horizontal: true})
				}, nil)
			},
		},
		{
			ID:       "textarea",
			Category: "FORMS",
			Name:     "Textarea",
			Pkg:      "ink/forms",
			Summary:  "多行白底文本域（基于原生 ui.TextAreaBase），支持 Warning / Error / Disabled 与单框聚焦。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				data.Card(c, func() {
					tDef, tWrn, tErr, tDis := "正常多行内容", "警告提示内容", "校验失败内容", "已禁用多行输入"
					ui.Column(c).FillWidth().Gap(t.Space(2.5)).Children(func() {
						forms.Textarea(c.Key("ta-d"), &tDef, forms.TextareaProps{MinHeight: 68})
						forms.Textarea(c.Key("ta-w"), &tWrn, forms.TextareaProps{MinHeight: 68, State: forms.StateWarning})
						forms.Textarea(c.Key("ta-e"), &tErr, forms.TextareaProps{MinHeight: 68, State: forms.StateError})
						forms.Textarea(c.Key("ta-x"), &tDis, forms.TextareaProps{MinHeight: 68, Disabled: true})
					})
				}, data.CardProps{Variant: data.CardFlat, IndexLabel: "ALL STATES MATRIX", HeaderNote: "4 STATES"})
				host.variantBlock(c, t, "ta-main", "TEXTAREA · 多行输入", `forms.Textarea(c, &note, forms.TextareaProps{Placeholder: "输入说明..."})`, func() {
					forms.Textarea(c, &textareaVal, forms.TextareaProps{Placeholder: "输入说明..."})
				}, nil)
			},
		},
	}
}
