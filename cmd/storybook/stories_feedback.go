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
	spinnerPhase := float32(0.375)
	spinnerAnimate := false

	skWidth := float32(260)
	skHeight := float32(14)
	skLines := float32(3)
	skLabel := "内容加载中"
	skLinesCount := func() int {
		n := int(skLines + 0.5)
		if n < 1 {
			return 1
		}
		return n
	}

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
		if spinnerAnimate {
			fields = append(fields, "Tokens: &tok")
			return "tok := theme.LightPaper().WithInstantMotion(false)\n" +
				snippetCall("feedback.Spinner(c", "feedback.SpinnerProps", fields...)
		}
		fields = append(fields, "Phase: &phase")
		return "phase := float32(" + snippetFloat(spinnerPhase) + ")\n" +
			snippetCall("feedback.Spinner(c", "feedback.SpinnerProps", fields...)
	}

	skeletonSnippet := func() string {
		fields := []string{
			snippetField("Width", snippetFloat(skWidth)),
			snippetField("Height", snippetFloat(skHeight)),
			snippetField("Label", snippetQuote(skLabel)),
		}
		if lines := skLinesCount(); lines > 1 {
			fields = append(fields, snippetField("Lines", snippetFloat(float32(lines))))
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
			Summary:  "锐利扁平加载指示器，支持常规/紧凑尺寸与可选标签，并在零动效模式下保持静止。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "spinner-usage", spinnerSnippet, func() {
					spinnerLabel = "加载中"
					spinnerSize = feedback.SpinnerRegular
					spinnerPhase = 0.375
					spinnerAnimate = false
				}, func() {
					controlRow(c, t, "标签 Label", func() {
						forms.Input(c, &spinnerLabel, forms.InputProps{Placeholder: "加载中"})
					})
					controlRow(c, t, "尺寸 Size", func() {
						items := []choiceItem{
							{"常规 Regular", spinnerSize == feedback.SpinnerRegular, func() { spinnerSize = feedback.SpinnerRegular }},
							{"紧凑 Compact", spinnerSize == feedback.SpinnerCompact, func() { spinnerSize = feedback.SpinnerCompact }},
						}
						choiceButtons(c, "spn-size", items)
					})
					controlRow(c, t, "旋转 Animate", func() { forms.Switch(c.Key("spn-anim"), "", &spinnerAnimate) })
					if !spinnerAnimate {
						controlRow(c, t, "手动相位 Phase", func() {
							forms.Slider(c, "spn-phase", &spinnerPhase, forms.SliderProps{Min: 0, Max: 1, ValueText: snippetFloat(spinnerPhase)})
						})
					}
				}, func() {
					tok := t
					if spinnerAnimate {
						tok = t.WithInstantMotion(false)
					}
					props := feedback.SpinnerProps{Label: spinnerLabel, Size: spinnerSize, Tokens: &tok}
					if !spinnerAnimate {
						phase := spinnerPhase
						props.Phase = &phase
					}
					feedback.Spinner(c, props)
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "spinner-matrix", `feedback.Spinner(c, feedback.SpinnerProps{Label: "索引中"})
feedback.Spinner(c, feedback.SpinnerProps{Label: "同步中", Size: feedback.SpinnerCompact})
phase := float32(0.625)
feedback.Spinner(c, feedback.SpinnerProps{Label: "轮转", Phase: &phase})
feedback.Spinner(c)`, 2, []matrixCell{
					{"Regular", func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "索引中"})
					}},
					{"Compact", func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "同步中", Size: feedback.SpinnerCompact})
					}},
					{"Manual Phase", func() {
						phase := float32(0.625)
						feedback.Spinner(c, feedback.SpinnerProps{Label: "轮转", Phase: &phase})
					}},
					{"No Label", func() {
						feedback.Spinner(c)
					}},
				})

				host.exampleCard(c, t, "spinner-sizes", "SPINNER · 常规与紧凑", `feedback.Spinner(c, feedback.SpinnerProps{Label: "正在建立索引"})
feedback.Spinner(c, feedback.SpinnerProps{Label: "同步中", Size: feedback.SpinnerCompact})`, func() {
					ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "正在建立索引"})
						feedback.Spinner(c, feedback.SpinnerProps{Label: "同步中", Size: feedback.SpinnerCompact})
					})
				})

				host.exampleCard(c, t, "spinner-reduced", "SPINNER · 零动效静态帧", `feedback.Spinner(c, feedback.SpinnerProps{
	Label:  "加载中",
	Tokens: &instantTokens, // theme.LightPaper() 默认 Motion.Instant = true
})`, func() {
					feedback.Spinner(c, feedback.SpinnerProps{Label: "加载中", Tokens: &t})
				})
			},
		},
		{
			ID:       "skeleton",
			Category: "FEEDBACK",
			Name:     "Skeleton",
			Pkg:      "ink/feedback",
			Summary:  "纸面加载占位块，支持单块与多行文本占位，静态无闪烁，符合 e-ink 即时切换原则。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "skeleton-usage", skeletonSnippet, func() {
					skWidth = 260
					skHeight = 14
					skLines = 3
					skLabel = "内容加载中"
				}, func() {
					controlRow(c, t, "宽度 Width", func() {
						forms.Slider(c, "sk-w", &skWidth, forms.SliderProps{Min: 120, Max: 420, ValueText: snippetFloat(skWidth) + "px"})
					})
					controlRow(c, t, "高度 Height", func() {
						forms.Slider(c, "sk-h", &skHeight, forms.SliderProps{Min: 8, Max: 48, ValueText: snippetFloat(skHeight) + "px"})
					})
					controlRow(c, t, "行数 Lines", func() {
						forms.Slider(c, "sk-lines", &skLines, forms.SliderProps{Min: 1, Max: 6, ValueText: snippetFloat(float32(skLinesCount()))})
					})
				}, func() {
					feedback.Skeleton(c, feedback.SkeletonProps{
						Width:  skWidth,
						Height: skHeight,
						Lines:  skLinesCount(),
						Label:  skLabel,
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "skeleton-matrix", `feedback.Skeleton(c, feedback.SkeletonProps{Width: 140, Height: 72})
feedback.Skeleton(c, feedback.SkeletonProps{Width: 160, Height: 10, Lines: 3, Label: "Loading text"})
feedback.Skeleton(c, feedback.SkeletonProps{Width: 120, Height: 18})
feedback.Skeleton(c, feedback.SkeletonProps{Width: 140, Height: 40})`, 2, []matrixCell{
					{"媒体占位", func() {
						feedback.Skeleton(c, feedback.SkeletonProps{Width: 140, Height: 72})
					}},
					{"多行文本", func() {
						feedback.Skeleton(c, feedback.SkeletonProps{Width: 160, Height: 10, Lines: 3, Label: "Loading text"})
					}},
					{"标题占位", func() {
						feedback.Skeleton(c, feedback.SkeletonProps{Width: 120, Height: 18})
					}},
					{"卡片占位", func() {
						feedback.Skeleton(c, feedback.SkeletonProps{Width: 140, Height: 40})
					}},
				})

				host.exampleCard(c, t, "skeleton-text", "SKELETON · 多行文本占位", `feedback.Skeleton(c, feedback.SkeletonProps{
	Width:  320,
	Height: 12,
	Lines:  4,
	Label:  "正文加载中",
})`, func() {
					feedback.Skeleton(c, feedback.SkeletonProps{
						Width:  320,
						Height: 12,
						Lines:  4,
						Label:  "正文加载中",
					})
				})

				host.exampleCard(c, t, "skeleton-media", "SKELETON · 媒体占位块", `feedback.Skeleton(c, feedback.SkeletonProps{
	Width:  360,
	Height: 120,
	Label:  "图片加载中",
})`, func() {
					feedback.Skeleton(c, feedback.SkeletonProps{
						Width:  360,
						Height: 120,
						Label:  "图片加载中",
					})
				})
			},
		},
	}
}
