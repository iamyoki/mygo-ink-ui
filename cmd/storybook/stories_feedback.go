package main

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/feedback"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func feedbackToneName(t feedback.Tone) string {
	switch t {
	case feedback.ToneSuccess:
		return "feedback.ToneSuccess"
	case feedback.ToneWarning:
		return "feedback.ToneWarning"
	case feedback.ToneDanger:
		return "feedback.ToneDanger"
	default:
		return "feedback.ToneInfo"
	}
}

func feedbackToneLabel(t feedback.Tone) string {
	switch t {
	case feedback.ToneSuccess:
		return "Success"
	case feedback.ToneWarning:
		return "Warning"
	case feedback.ToneDanger:
		return "Danger"
	default:
		return "Info"
	}
}

func feedbackStories() []storyModule {
	alertVisible := true
	alertMessage := "设计规范已同步至 v2.0"
	alertTitle := "已更新"
	alertTone := feedback.ToneSuccess
	alertDismissible := true

	toastVisible := true
	toastMessage := "设计规范变更已写入本地工作区"
	toastCode := "SAVED"
	toastTone := feedback.ToneSuccess
	toastClosable := true

	spinnerLabel := "加载中"
	spinnerSize := feedback.SpinnerRegular
	spinnerStyle := feedback.SpinnerRing
	spinnerAnimate := true

	skWidth := float32(16)
	skHeight := float32(12)
	skPattern := "o -------\n--------\n--------\n----"
	skAnimation := feedback.SkeletonShimmer
	skLabel := "内容加载中"

	alertSnippet := func() string {
		fields := []string{}
		if alertTitle != "" {
			fields = append(fields, snippetField("Title", snippetQuote(alertTitle)))
		}
		if alertTone != feedback.ToneInfo {
			fields = append(fields, snippetField("Tone", feedbackToneName(alertTone)))
		}
		if alertDismissible {
			fields = append(fields, "Dismissible: true")
		}
		return snippetCall("feedback.Alert(c, \""+alertMessage+"\"", "feedback.AlertProps", fields...)
	}

	toastSnippet := func() string {
		fields := []string{}
		if toastCode != "" {
			fields = append(fields, snippetField("Code", snippetQuote(toastCode)))
		}
		if toastTone != feedback.ToneInfo {
			fields = append(fields, snippetField("Tone", feedbackToneName(toastTone)))
		}
		if toastClosable {
			fields = append(fields, "Closable: true")
		}
		return snippetCall("feedback.Toast(c, \""+toastMessage+"\"", "feedback.ToastProps", fields...)
	}

	spinnerSnippet := func() string {
		fields := []string{}
		if spinnerLabel != "" {
			fields = append(fields, snippetField("Label", snippetQuote(spinnerLabel)))
		}
		if spinnerSize == feedback.SpinnerCompact {
			fields = append(fields, "Size: feedback.SpinnerCompact")
		}
		switch spinnerStyle {
		case feedback.SpinnerDots:
			fields = append(fields, "Style: feedback.SpinnerDots")
		case feedback.SpinnerTicks:
			fields = append(fields, "Style: feedback.SpinnerTicks")
		}
		if !spinnerAnimate {
			fields = append(fields, "Motion: feedback.SpinnerStatic")
		}
		return snippetCall("feedback.Spinner(c", "feedback.SpinnerProps", fields...)
	}

	skeletonSnippet := func() string {
		fields := []string{
			snippetField("Pattern", snippetQuote(skPattern)),
			snippetField("Width", snippetFloat(skWidth)),
			snippetField("Height", snippetFloat(skHeight)),
		}
		switch skAnimation {
		case feedback.SkeletonFade:
			fields = append(fields, "Animation: feedback.SkeletonFade")
		case feedback.SkeletonNone:
			fields = append(fields, "Animation: feedback.SkeletonNone")
		}
		if skLabel != "" && skLabel != "Loading" {
			fields = append(fields, snippetField("Label", snippetQuote(skLabel)))
		}
		return snippetCall("feedback.Skeleton(c", "feedback.SkeletonProps", fields...)
	}

	return []storyModule{
		{
			ID:       "alert",
			Category: "FEEDBACK",
			Name:     "Alert",
			Pkg:      "ink/feedback",
			Summary:  "全包围语义提醒条，支持 Info / Success / Warning / Danger 与关闭。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "alert-usage", alertSnippet, func() {
					alertVisible = true
					alertMessage = "设计规范已同步至 v2.0"
					alertTitle = "已更新"
					alertTone = feedback.ToneSuccess
					alertDismissible = true
				}, func() {
					controlRow(c, t, "提示内容", func() {
						forms.Input(c, &alertMessage, forms.InputProps{Placeholder: "提示内容"})
					})
					controlRow(c, t, "标题 Title", func() {
						forms.Input(c, &alertTitle, forms.InputProps{Placeholder: "可选标题"})
					})
					controlRow(c, t, "语义 Tone", func() {
						items := []choiceItem{}
						for _, tone := range []feedback.Tone{feedback.ToneInfo, feedback.ToneSuccess, feedback.ToneWarning, feedback.ToneDanger} {
							tt := tone
							items = append(items, choiceItem{feedbackToneLabel(tt), alertTone == tt, func() { alertTone = tt }})
						}
						choiceButtons(c, "alt-tone", items)
					})
					controlRow(c, t, "可关闭 Dismissible", func() { forms.Switch(c.Key("alt-dismiss"), "", &alertDismissible) })
				}, func() {
					if alertVisible {
						feedback.Alert(c, alertMessage, feedback.AlertProps{
							Title:       alertTitle,
							Tone:        alertTone,
							Dismissible: alertDismissible,
							OnDismiss:   func() { alertVisible = false },
						})
					} else if actions.Button(c.Key("alt-restore"), "恢复 Alert", actions.ButtonProps{Variant: actions.Primary, Icon: lucide.RefreshCcw()}).Clicked() {
						alertVisible = true
					}
				})

				sectionTitle(c, t, "Examples")
				mat := []matrixCell{}
				for _, tone := range []feedback.Tone{feedback.ToneInfo, feedback.ToneSuccess, feedback.ToneWarning, feedback.ToneDanger} {
					tt := tone
					label := feedbackToneLabel(tt)
					mat = append(mat, matrixCell{
						Label: label,
						Preview: func() {
							feedback.Alert(c, label+" 语义提醒条", feedback.AlertProps{Title: label, Tone: tt, Dismissible: true})
						},
					})
				}
				host.matrixCard(c, t, "alert-matrix", `for _, tone := range []feedback.Tone{feedback.ToneInfo, feedback.ToneSuccess, feedback.ToneWarning, feedback.ToneDanger} {
	feedback.Alert(c, "语义提醒条", feedback.AlertProps{Title: "Notice", Tone: tone, Dismissible: true})
}`, 2, mat)

				host.exampleCard(c, t, "alert-success", "ALERT · Success 可关闭提醒", `feedback.Alert(c, "设计规范已同步至 v2.0", feedback.AlertProps{
	Title:       "已更新",
	Tone:        feedback.ToneSuccess,
	Dismissible: true,
	OnDismiss:   func() { visible = false },
})`, func() {
					feedback.Alert(c, "设计规范已同步至 v2.0", feedback.AlertProps{
						Title:       "已更新",
						Tone:        feedback.ToneSuccess,
						Dismissible: true,
						OnDismiss:   func() {},
					}).Width(460)
				})

				host.exampleCard(c, t, "alert-danger", "ALERT · Danger 错误提醒", `feedback.Alert(c, "连接远程索引服务失败", feedback.AlertProps{
	Tone: feedback.ToneDanger,
})`, func() {
					feedback.Alert(c, "连接远程索引服务失败", feedback.AlertProps{Tone: feedback.ToneDanger}).Width(460)
				})
				_ = data.CardFlat
			},
		},
		{
			ID:       "toast",
			Category: "FEEDBACK",
			Name:     "Toast",
			Pkg:      "ink/feedback",
			Summary:  "浮动通知卡片，使用 ElevationMD（y+6, spr 14 垂直 IGN 渐隐阴影）。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "toast-usage", toastSnippet, func() {
					toastVisible = true
					toastMessage = "设计规范变更已写入本地工作区"
					toastCode = "SAVED"
					toastTone = feedback.ToneSuccess
					toastClosable = true
				}, func() {
					controlRow(c, t, "通知内容", func() {
						forms.Input(c, &toastMessage, forms.InputProps{Placeholder: "通知内容"})
					})
					controlRow(c, t, "编号 Code", func() {
						forms.Input(c, &toastCode, forms.InputProps{Placeholder: "SAVED"})
					})
					controlRow(c, t, "语义 Tone", func() {
						items := []choiceItem{}
						for _, tone := range []feedback.Tone{feedback.ToneInfo, feedback.ToneSuccess, feedback.ToneWarning, feedback.ToneDanger} {
							tt := tone
							items = append(items, choiceItem{feedbackToneLabel(tt), toastTone == tt, func() { toastTone = tt }})
						}
						choiceButtons(c, "tst-tone", items)
					})
					controlRow(c, t, "可关闭 Closable", func() { forms.Switch(c.Key("tst-close"), "", &toastClosable) })
				}, func() {
					if toastVisible {
						feedback.Toast(c, toastMessage, feedback.ToastProps{
							Code:     toastCode,
							Tone:     toastTone,
							Closable: toastClosable,
							OnClose:  func() { toastVisible = false },
						})
					} else if actions.Button(c.Key("tst-restore"), "显示 Toast", actions.ButtonProps{Variant: actions.Primary}).Clicked() {
						toastVisible = true
					}
				})

				sectionTitle(c, t, "Examples")
				mat := []matrixCell{}
				for _, tone := range []feedback.Tone{feedback.ToneInfo, feedback.ToneSuccess, feedback.ToneWarning, feedback.ToneDanger} {
					tt := tone
					label := feedbackToneLabel(tt)
					mat = append(mat, matrixCell{
						Label: label,
						Preview: func() {
							feedback.Toast(c, label+" 浮动通知", feedback.ToastProps{Code: label, Tone: tt, Closable: true})
						},
					})
				}
				host.matrixCard(c, t, "toast-matrix", `for _, tone := range []feedback.Tone{feedback.ToneInfo, feedback.ToneSuccess, feedback.ToneWarning, feedback.ToneDanger} {
	feedback.Toast(c, "浮动通知", feedback.ToastProps{Code: "NOTICE", Tone: tone, Closable: true})
}`, 2, mat)

				host.exampleCard(c, t, "toast-saved", "TOAST · 保存成功通知", `feedback.Toast(c, "设计规范变更已写入本地工作区", feedback.ToastProps{
	Code:     "SAVED",
	Tone:     feedback.ToneSuccess,
	Closable: true,
	OnClose:  func() { visible = false },
})`, func() {
					feedback.Toast(c, "设计规范变更已写入本地工作区", feedback.ToastProps{
						Code:     "SAVED",
						Tone:     feedback.ToneSuccess,
						Closable: true,
						OnClose:  func() {},
					})
				})

				host.exampleCard(c, t, "toast-error", "TOAST · 错误通知", `feedback.Toast(c, "无法连接远程索引服务", feedback.ToastProps{
	Code: "ERROR",
	Tone: feedback.ToneDanger,
})`, func() {
					feedback.Toast(c, "无法连接远程索引服务", feedback.ToastProps{Code: "ERROR", Tone: feedback.ToneDanger})
				})
			},
		},
		{
			ID:       "spinner",
			Category: "FEEDBACK",
			Name:     "Spinner",
			Pkg:      "ink/feedback",
			Summary:  "锐利扁平加载指示器，支持环 / 点 / 刻度三种样式、常规 / 紧凑尺寸与可选标签，默认开启动画并遵守减弱动效设置。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "spinner-usage", spinnerSnippet, func() {
					spinnerLabel = "加载中"
					spinnerSize = feedback.SpinnerRegular
					spinnerStyle = feedback.SpinnerRing
					spinnerAnimate = true
				}, func() {
					controlRow(c, t, "标签 Label", func() {
						forms.Input(c, &spinnerLabel, forms.InputProps{Placeholder: "加载中"})
					})
					controlRow(c, t, "样式 Style", func() {
						items := []choiceItem{
							{"环 Ring", spinnerStyle == feedback.SpinnerRing, func() { spinnerStyle = feedback.SpinnerRing }},
							{"点 Dots", spinnerStyle == feedback.SpinnerDots, func() { spinnerStyle = feedback.SpinnerDots }},
							{"刻度 Ticks", spinnerStyle == feedback.SpinnerTicks, func() { spinnerStyle = feedback.SpinnerTicks }},
						}
						choiceButtons(c, "spn-style", items)
					})
					controlRow(c, t, "尺寸 Size", func() {
						items := []choiceItem{
							{"常规 Regular", spinnerSize == feedback.SpinnerRegular, func() { spinnerSize = feedback.SpinnerRegular }},
							{"紧凑 Compact", spinnerSize == feedback.SpinnerCompact, func() { spinnerSize = feedback.SpinnerCompact }},
						}
						choiceButtons(c, "spn-size", items)
					})
					controlRow(c, t, "动画 Animate", func() { forms.Switch(c.Key("spn-anim"), "", &spinnerAnimate) })
				}, func() {
					motion := feedback.SpinnerAnimate
					if !spinnerAnimate {
						motion = feedback.SpinnerStatic
					}
					feedback.Spinner(c, feedback.SpinnerProps{
						Label:  spinnerLabel,
						Size:   spinnerSize,
						Style:  spinnerStyle,
						Motion: motion,
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "spinner-matrix", `feedback.Spinner(c, feedback.SpinnerProps{Label: "索引中"})
feedback.Spinner(c, feedback.SpinnerProps{Label: "同步中", Style: feedback.SpinnerDots})
feedback.Spinner(c, feedback.SpinnerProps{Label: "归档中", Style: feedback.SpinnerTicks, Size: feedback.SpinnerCompact})
feedback.Spinner(c, feedback.SpinnerProps{Label: "加载中", Motion: feedback.SpinnerStatic})`, 2, []matrixCell{
					{"环 Ring", func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "索引中", Style: feedback.SpinnerRing})
					}},
					{"点 Dots", func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "同步中", Style: feedback.SpinnerDots})
					}},
					{"刻度 Ticks", func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "归档中", Style: feedback.SpinnerTicks})
					}},
					{"紧凑 Compact", func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "同步中", Size: feedback.SpinnerCompact})
					}},
					{"静态 Static", func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "加载中", Motion: feedback.SpinnerStatic})
					}},
					{"No Label", func() {
						feedback.Spinner(c, feedback.SpinnerProps{Style: feedback.SpinnerDots})
					}},
				})

				host.exampleCard(c, t, "spinner-styles", "SPINNER · 三种样式", `feedback.Spinner(c, feedback.SpinnerProps{Label: "正在建立索引", Style: feedback.SpinnerRing})
feedback.Spinner(c, feedback.SpinnerProps{Label: "同步中", Style: feedback.SpinnerDots})
feedback.Spinner(c, feedback.SpinnerProps{Label: "归档中", Style: feedback.SpinnerTicks})`, func() {
					ui.Row(c).Gap(t.Space(4)).AlignItems(ui.Center).Children(func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "正在建立索引", Style: feedback.SpinnerRing})
						feedback.Spinner(c, feedback.SpinnerProps{Label: "同步中", Style: feedback.SpinnerDots})
						feedback.Spinner(c, feedback.SpinnerProps{Label: "归档中", Style: feedback.SpinnerTicks})
					})
				})

				host.exampleCard(c, t, "spinner-sizes", "SPINNER · 常规与紧凑", `feedback.Spinner(c, feedback.SpinnerProps{Label: "正在建立索引"})
feedback.Spinner(c, feedback.SpinnerProps{Label: "同步中", Size: feedback.SpinnerCompact})`, func() {
					ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "正在建立索引"})
						feedback.Spinner(c, feedback.SpinnerProps{Label: "同步中", Size: feedback.SpinnerCompact})
					})
				})

				host.exampleCard(c, t, "spinner-static", "SPINNER · 静态帧", `feedback.Spinner(c, feedback.SpinnerProps{
	Label:  "加载中",
	Motion: feedback.SpinnerStatic,
})`, func() {
					feedback.Spinner(c, feedback.SpinnerProps{Label: "加载中", Motion: feedback.SpinnerStatic})
				})
			},
		},
		{
			ID:       "skeleton",
			Category: "FEEDBACK",
			Name:     "Skeleton",
			Pkg:      "ink/feedback",
			Summary:  "半调加载占位构图：用文字图案描述 - 矩形 / o 圆形 / 空格留白，Width 与 Height 为单元尺寸，支持渐变与渐隐动画。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "skeleton-usage", skeletonSnippet, func() {
					skWidth = 16
					skHeight = 12
					skPattern = "o -------\n--------\n--------\n----"
					skAnimation = feedback.SkeletonShimmer
					skLabel = "内容加载中"
				}, func() {
					controlRow(c, t, "构图 Pattern", func() {
						forms.Textarea(c, &skPattern, forms.TextareaProps{
							Placeholder: "o ----\n------\n------\n---",
							MinHeight:   88,
						})
					})
					controlRow(c, t, "单元宽 Width", func() {
						forms.Slider(c, "sk-w", &skWidth, forms.SliderProps{Min: 8, Max: 24, ValueText: snippetFloat(skWidth) + "px"})
					})
					controlRow(c, t, "单元高 Height", func() {
						forms.Slider(c, "sk-h", &skHeight, forms.SliderProps{Min: 8, Max: 32, ValueText: snippetFloat(skHeight) + "px"})
					})
					controlRow(c, t, "动画 Animation", func() {
						items := []choiceItem{
							{"渐变 Shimmer", skAnimation == feedback.SkeletonShimmer, func() { skAnimation = feedback.SkeletonShimmer }},
							{"渐隐 Fade", skAnimation == feedback.SkeletonFade, func() { skAnimation = feedback.SkeletonFade }},
							{"静态 None", skAnimation == feedback.SkeletonNone, func() { skAnimation = feedback.SkeletonNone }},
						}
						choiceButtons(c, "sk-anim", items)
					})
					controlRow(c, t, "无障碍标签 Label", func() {
						forms.Input(c, &skLabel, forms.InputProps{Placeholder: "Loading"})
					})
				}, func() {
					feedback.Skeleton(c, feedback.SkeletonProps{
						Pattern:   skPattern,
						Width:     skWidth,
						Height:    skHeight,
						Animation: skAnimation,
						Label:     skLabel,
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "skeleton-matrix", `feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "--------\n------\n----", Width: 12, Height: 10})
feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "o ----\n------\n------\n---", Width: 12, Height: 12, Animation: feedback.SkeletonFade})
feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "----\n------\n--", Width: 14, Height: 14, Animation: feedback.SkeletonNone})
feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "oooo\n----", Width: 14, Height: 14})`, 2, []matrixCell{
					{"文本行", func() {
						feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "--------\n------\n----", Width: 12, Height: 10, Label: "文本加载中"})
					}},
					{"头像与文本", func() {
						feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "o ----\n------\n------\n---", Width: 12, Height: 12, Animation: feedback.SkeletonFade, Label: "条目加载中"})
					}},
					{"静态卡片", func() {
						feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "----\n------\n--", Width: 14, Height: 14, Animation: feedback.SkeletonNone, Label: "卡片加载中"})
					}},
					{"圆形阵列", func() {
						feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "oooo\n----", Width: 14, Height: 14, Label: "头像组加载中"})
					}},
				})

				host.exampleCard(c, t, "skeleton-text", "SKELETON · 文字构图", `feedback.Skeleton(c, feedback.SkeletonProps{
	Pattern: "o --------\n----------\n----------\n----",
	Width:   12,
	Height:  12,
	Label:   "正文加载中",
})`, func() {
					feedback.Skeleton(c, feedback.SkeletonProps{
						Pattern: "o --------\n----------\n----------\n----",
						Width:   12,
						Height:  12,
						Label:   "正文加载中",
					})
				})

				host.exampleCard(c, t, "skeleton-animation", "SKELETON · 渐隐与静态", `feedback.Skeleton(c, feedback.SkeletonProps{
	Pattern:   "------\n--------\n----",
	Width:     12,
	Height:    12,
	Animation: feedback.SkeletonFade,
	Label:     "同步中",
})
feedback.Skeleton(c, feedback.SkeletonProps{
	Pattern:   "------\n--------\n----",
	Width:     12,
	Height:    12,
	Animation: feedback.SkeletonNone,
	Label:     "静态占位",
})`, func() {
					ui.Column(c).Gap(t.Space(3)).AlignItems(ui.Start).Children(func() {
						feedback.Skeleton(c, feedback.SkeletonProps{
							Pattern:   "------\n--------\n----",
							Width:     12,
							Height:    12,
							Animation: feedback.SkeletonFade,
							Label:     "同步中",
						})
						feedback.Skeleton(c, feedback.SkeletonProps{
							Pattern:   "------\n--------\n----",
							Width:     12,
							Height:    12,
							Animation: feedback.SkeletonNone,
							Label:     "静态占位",
						})
					})
				})
			},
		},
	}
}
