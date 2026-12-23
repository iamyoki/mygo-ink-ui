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
	alertMessage := "Design spec synced to v2.0"
	alertTitle := "Updated"
	alertTone := feedback.ToneSuccess
	alertDismissible := true

	toastVisible := true
	toastMessage := "Design spec changes saved to local workspace"
	toastCode := "SAVED"
	toastTone := feedback.ToneSuccess
	toastClosable := true

	spinnerLabel := "Loading"
	spinnerSize := feedback.SpinnerRegular
	spinnerStyle := feedback.SpinnerRing
	spinnerAnimate := true

	skSize := float32(16)
	skPattern := "o -------\n--------\n--------\n----"
	skAnimation := feedback.SkeletonShimmer
	skLabel := "Loading content"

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
			snippetField("Size", snippetFloat(skSize)),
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
			Summary:   "Full-bordered semantic alert bar supporting Info / Success / Warning / Danger tones and optional dismissal.",
			SummaryZH: "全包围语义提醒条，支持 Info / Success / Warning / Danger 与关闭。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "alert-usage", alertSnippet, func() {
					alertVisible = true
					alertMessage = "Design spec synced to v2.0"
					alertTitle = "Updated"
					alertTone = feedback.ToneSuccess
					alertDismissible = true
				}, func() {
					controlRow(c, t, "Message", func() {
						forms.Input(c, &alertMessage, forms.InputProps{Placeholder: "Message"})
					})
					controlRow(c, t, "Title", func() {
						forms.Input(c, &alertTitle, forms.InputProps{Placeholder: "Optional title"})
					})
					controlRow(c, t, "Tone", func() {
						items := []choiceItem{}
						for _, tone := range []feedback.Tone{feedback.ToneInfo, feedback.ToneSuccess, feedback.ToneWarning, feedback.ToneDanger} {
							tt := tone
							items = append(items, choiceItem{feedbackToneLabel(tt), alertTone == tt, func() { alertTone = tt }})
						}
						choiceButtons(c, "alt-tone", items)
					})
					controlSwitch(c, t, "Dismissible", "alt-dismiss", &alertDismissible)
				}, func() {
					if alertVisible {
						feedback.Alert(c, alertMessage, feedback.AlertProps{
							Title:       alertTitle,
							Tone:        alertTone,
							Dismissible: alertDismissible,
							OnDismiss:   func() { alertVisible = false },
						})
					} else if actions.Button(c.Key("alt-restore"), tr(c, "Restore Alert", "恢复 Alert"), actions.ButtonProps{Variant: actions.Primary, Icon: lucide.RefreshCcw()}).Clicked() {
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
							feedback.Alert(c, label+" alert banner", feedback.AlertProps{Title: label, Tone: tt, Dismissible: true})
						},
					})
				}
				host.matrixCard(c, t, "alert-matrix", `for _, tone := range []feedback.Tone{feedback.ToneInfo, feedback.ToneSuccess, feedback.ToneWarning, feedback.ToneDanger} {
	feedback.Alert(c, "Semantic alert message", feedback.AlertProps{Title: "Notice", Tone: tone, Dismissible: true})
}`, 2, mat)

				host.exampleCard(c, t, "alert-success", tr(c, "ALERT · Dismissible success", "ALERT · Success 可关闭提醒"), `feedback.Alert(c, "Design spec synced to v2.0", feedback.AlertProps{
	Title:       "Updated",
	Tone:        feedback.ToneSuccess,
	Dismissible: true,
	OnDismiss:   func() { visible = false },
})`, func() {
					feedback.Alert(c, "Design spec synced to v2.0", feedback.AlertProps{
						Title:       "Updated",
						Tone:        feedback.ToneSuccess,
						Dismissible: true,
						OnDismiss:   func() {},
					}).Width(460)
				})

				host.exampleCard(c, t, "alert-danger", tr(c, "ALERT · Danger error", "ALERT · Danger 错误提醒"), `feedback.Alert(c, "Failed to connect to remote index service", feedback.AlertProps{
	Tone: feedback.ToneDanger,
})`, func() {
					feedback.Alert(c, "Failed to connect to remote index service", feedback.AlertProps{Tone: feedback.ToneDanger}).Width(460)
				})
				_ = data.CardFlat
			},
		},
		{
			ID:       "toast",
			Category: "FEEDBACK",
			Name:     "Toast",
			Pkg:      "ink/feedback",
			Summary:   "Floating notification card using ElevationMD (y+6, spread 14 vertical IGN fading shadow).",
			SummaryZH: "浮动通知卡片，使用 ElevationMD（y+6, spr 14 垂直 IGN 渐隐阴影）。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "toast-usage", toastSnippet, func() {
					toastVisible = true
					toastMessage = "Design spec changes saved to local workspace"
					toastCode = "SAVED"
					toastTone = feedback.ToneSuccess
					toastClosable = true
				}, func() {
					controlRow(c, t, "Message", func() {
						forms.Input(c, &toastMessage, forms.InputProps{Placeholder: "Message"})
					})
					controlRow(c, t, "Code", func() {
						forms.Input(c, &toastCode, forms.InputProps{Placeholder: "SAVED"})
					})
					controlRow(c, t, "Tone", func() {
						items := []choiceItem{}
						for _, tone := range []feedback.Tone{feedback.ToneInfo, feedback.ToneSuccess, feedback.ToneWarning, feedback.ToneDanger} {
							tt := tone
							items = append(items, choiceItem{feedbackToneLabel(tt), toastTone == tt, func() { toastTone = tt }})
						}
						choiceButtons(c, "tst-tone", items)
					})
					controlSwitch(c, t, "Closable", "tst-close", &toastClosable)
				}, func() {
					if toastVisible {
						feedback.Toast(c, toastMessage, feedback.ToastProps{
							Code:     toastCode,
							Tone:     toastTone,
							Closable: toastClosable,
							OnClose:  func() { toastVisible = false },
						})
					} else if actions.Button(c.Key("tst-restore"), tr(c, "Show Toast", "显示 Toast"), actions.ButtonProps{Variant: actions.Primary}).Clicked() {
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
							feedback.Toast(c, label+" notification", feedback.ToastProps{Code: label, Tone: tt, Closable: true})
						},
					})
				}
				host.matrixCard(c, t, "toast-matrix", `for _, tone := range []feedback.Tone{feedback.ToneInfo, feedback.ToneSuccess, feedback.ToneWarning, feedback.ToneDanger} {
	feedback.Toast(c, "Floating notification", feedback.ToastProps{Code: "NOTICE", Tone: tone, Closable: true})
}`, 2, mat)

				host.exampleCard(c, t, "toast-saved", tr(c, "TOAST · Saved notification", "TOAST · 保存成功通知"), `feedback.Toast(c, "Design spec changes saved to local workspace", feedback.ToastProps{
	Code:     "SAVED",
	Tone:     feedback.ToneSuccess,
	Closable: true,
	OnClose:  func() { visible = false },
})`, func() {
					feedback.Toast(c, "Design spec changes saved to local workspace", feedback.ToastProps{
						Code:     "SAVED",
						Tone:     feedback.ToneSuccess,
						Closable: true,
						OnClose:  func() {},
					})
				})

				host.exampleCard(c, t, "toast-error", tr(c, "TOAST · Error notification", "TOAST · 错误通知"), `feedback.Toast(c, "Unable to reach remote index service", feedback.ToastProps{
	Code: "ERROR",
	Tone: feedback.ToneDanger,
})`, func() {
					feedback.Toast(c, "Unable to reach remote index service", feedback.ToastProps{Code: "ERROR", Tone: feedback.ToneDanger})
				})
			},
		},
		{
			ID:       "spinner",
			Category: "FEEDBACK",
			Name:     "Spinner",
			Pkg:      "ink/feedback",
			Summary:   "Sharp flat loading indicator with Ring, Dots, and Ticks styles, regular/compact sizes, optional label, and reduced-motion support.",
			SummaryZH: "锐利扁平加载指示器，支持环 / 点 / 刻度三种样式、常规 / 紧凑尺寸与可选标签，默认开启动画并遵守减弱动效设置。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "spinner-usage", spinnerSnippet, func() {
					spinnerLabel = "Loading"
					spinnerSize = feedback.SpinnerRegular
					spinnerStyle = feedback.SpinnerRing
					spinnerAnimate = true
				}, func() {
					controlRow(c, t, "Label", func() {
						forms.Input(c, &spinnerLabel, forms.InputProps{Placeholder: "Loading"})
					})
					controlRow(c, t, "Style", func() {
						items := []choiceItem{
							{"Ring", spinnerStyle == feedback.SpinnerRing, func() { spinnerStyle = feedback.SpinnerRing }},
							{"Dots", spinnerStyle == feedback.SpinnerDots, func() { spinnerStyle = feedback.SpinnerDots }},
							{"Ticks", spinnerStyle == feedback.SpinnerTicks, func() { spinnerStyle = feedback.SpinnerTicks }},
						}
						choiceButtons(c, "spn-style", items)
					})
					controlRow(c, t, "Size", func() {
						items := []choiceItem{
							{"Regular", spinnerSize == feedback.SpinnerRegular, func() { spinnerSize = feedback.SpinnerRegular }},
							{"Compact", spinnerSize == feedback.SpinnerCompact, func() { spinnerSize = feedback.SpinnerCompact }},
						}
						choiceButtons(c, "spn-size", items)
					})
					controlSwitch(c, t, "Animate", "spn-anim", &spinnerAnimate)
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
				host.matrixCard(c, t, "spinner-matrix", `feedback.Spinner(c, feedback.SpinnerProps{Label: "Indexing"})
feedback.Spinner(c, feedback.SpinnerProps{Label: "Syncing", Style: feedback.SpinnerDots})
feedback.Spinner(c, feedback.SpinnerProps{Label: "Archiving", Style: feedback.SpinnerTicks, Size: feedback.SpinnerCompact})
feedback.Spinner(c, feedback.SpinnerProps{Label: "Loading", Motion: feedback.SpinnerStatic})`, 2, []matrixCell{
					{tr(c, "Ring", "环 Ring"), func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "Indexing", Style: feedback.SpinnerRing})
					}},
					{tr(c, "Dots", "点 Dots"), func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "Syncing", Style: feedback.SpinnerDots})
					}},
					{tr(c, "Ticks", "刻度 Ticks"), func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "Archiving", Style: feedback.SpinnerTicks})
					}},
					{tr(c, "Compact", "紧凑 Compact"), func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "Syncing", Size: feedback.SpinnerCompact})
					}},
					{tr(c, "Static", "静态 Static"), func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "Loading", Motion: feedback.SpinnerStatic})
					}},
					{tr(c, "No Label", "无标签"), func() {
						feedback.Spinner(c, feedback.SpinnerProps{Style: feedback.SpinnerDots})
					}},
				})

				host.exampleCard(c, t, "spinner-styles", tr(c, "SPINNER · Three styles", "SPINNER · 三种样式"), `feedback.Spinner(c, feedback.SpinnerProps{Label: "Indexing", Style: feedback.SpinnerRing})
feedback.Spinner(c, feedback.SpinnerProps{Label: "Syncing", Style: feedback.SpinnerDots})
feedback.Spinner(c, feedback.SpinnerProps{Label: "Archiving", Style: feedback.SpinnerTicks})`, func() {
					ui.Row(c).Gap(t.Space(4)).AlignItems(ui.Center).Children(func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "Indexing", Style: feedback.SpinnerRing})
						feedback.Spinner(c, feedback.SpinnerProps{Label: "Syncing", Style: feedback.SpinnerDots})
						feedback.Spinner(c, feedback.SpinnerProps{Label: "Archiving", Style: feedback.SpinnerTicks})
					})
				})

				host.exampleCard(c, t, "spinner-sizes", tr(c, "SPINNER · Regular & compact", "SPINNER · 常规与紧凑"), `feedback.Spinner(c, feedback.SpinnerProps{Label: "Indexing"})
feedback.Spinner(c, feedback.SpinnerProps{Label: "Syncing", Size: feedback.SpinnerCompact})`, func() {
					ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
						feedback.Spinner(c, feedback.SpinnerProps{Label: "Indexing"})
						feedback.Spinner(c, feedback.SpinnerProps{Label: "Syncing", Size: feedback.SpinnerCompact})
					})
				})

				host.exampleCard(c, t, "spinner-static", tr(c, "SPINNER · Static frame", "SPINNER · 静态帧"), `feedback.Spinner(c, feedback.SpinnerProps{
	Label:  "Loading",
	Motion: feedback.SpinnerStatic,
})`, func() {
					feedback.Spinner(c, feedback.SpinnerProps{Label: "Loading", Motion: feedback.SpinnerStatic})
				})
			},
		},
		{
			ID:       "skeleton",
			Category: "FEEDBACK",
			Name:     "Skeleton",
			Pkg:      "ink/feedback",
			Summary:   "Halftone loading placeholder built from a text pattern DSL (- rectangle, o circle, space gap) with cell Size and shimmer/fade modes.",
			SummaryZH: "半调加载占位构图：用文字图案描述 - 矩形 / o 圆形 / 空格留白，Size 为单元尺寸，支持渐变与渐隐动画。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "skeleton-usage", skeletonSnippet, func() {
					skSize = 16
					skPattern = "o -------\n--------\n--------\n----"
					skAnimation = feedback.SkeletonShimmer
					skLabel = "Loading content"
				}, func() {
					controlRow(c, t, "Pattern", func() {
						forms.Textarea(c, &skPattern, forms.TextareaProps{
							Placeholder: "o ----\n------\n------\n---",
							MinHeight:   88,
						})
					})
					controlRow(c, t, "Size", func() {
						forms.Slider(c, "sk-size", &skSize, forms.SliderProps{Min: 8, Max: 24, ValueText: snippetFloat(skSize) + "px"})
					})
					controlRow(c, t, "Animation", func() {
						items := []choiceItem{
							{"Shimmer", skAnimation == feedback.SkeletonShimmer, func() { skAnimation = feedback.SkeletonShimmer }},
							{"Fade", skAnimation == feedback.SkeletonFade, func() { skAnimation = feedback.SkeletonFade }},
							{"None", skAnimation == feedback.SkeletonNone, func() { skAnimation = feedback.SkeletonNone }},
						}
						choiceButtons(c, "sk-anim", items)
					})
					controlRow(c, t, "Label", func() {
						forms.Input(c, &skLabel, forms.InputProps{Placeholder: "Loading"})
					})
				}, func() {
					feedback.Skeleton(c, feedback.SkeletonProps{
						Pattern:   skPattern,
						Size:      skSize,
						Animation: skAnimation,
						Label:     skLabel,
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "skeleton-matrix", `feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "--------\n------\n----", Size: 12})
feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "o ----\n------\n------\n---", Size: 12, Animation: feedback.SkeletonFade})
feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "----\n------\n--", Size: 14, Animation: feedback.SkeletonNone})
feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "oooo\n----", Size: 14})`, 2, []matrixCell{
					{tr(c, "Text lines", "文本行"), func() {
						feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "--------\n------\n----", Size: 12, Label: "Loading text"})
					}},
					{tr(c, "Avatar & text", "头像与文本"), func() {
						feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "o ----\n------\n------\n---", Size: 12, Animation: feedback.SkeletonFade, Label: "Loading entry"})
					}},
					{tr(c, "Static card", "静态卡片"), func() {
						feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "----\n------\n--", Size: 14, Animation: feedback.SkeletonNone, Label: "Loading card"})
					}},
					{tr(c, "Circle row", "圆形阵列"), func() {
						feedback.Skeleton(c, feedback.SkeletonProps{Pattern: "oooo\n----", Size: 14, Label: "Loading avatars"})
					}},
				})

				host.exampleCard(c, t, "skeleton-text", tr(c, "SKELETON · Text pattern", "SKELETON · 文字构图"), `feedback.Skeleton(c, feedback.SkeletonProps{
	Pattern: "o --------\n----------\n----------\n----",
	Size:    12,
	Label:   "Loading article",
})`, func() {
					feedback.Skeleton(c, feedback.SkeletonProps{
						Pattern: "o --------\n----------\n----------\n----",
						Size:    12,
						Label:   "Loading article",
					})
				})

				host.exampleCard(c, t, "skeleton-animation", tr(c, "SKELETON · Fade & static", "SKELETON · 渐隐与静态"), `feedback.Skeleton(c, feedback.SkeletonProps{
	Pattern:   "------\n--------\n----",
	Size:      12,
	Animation: feedback.SkeletonFade,
	Label:     "Syncing",
})
feedback.Skeleton(c, feedback.SkeletonProps{
	Pattern:   "------\n--------\n----",
	Size:      12,
	Animation: feedback.SkeletonNone,
	Label:     "Static placeholder",
})`, func() {
					ui.Column(c).Gap(t.Space(3)).AlignItems(ui.Start).Children(func() {
						feedback.Skeleton(c, feedback.SkeletonProps{
							Pattern:   "------\n--------\n----",
							Size:      12,
							Animation: feedback.SkeletonFade,
							Label:     "Syncing",
						})
						feedback.Skeleton(c, feedback.SkeletonProps{
							Pattern:   "------\n--------\n----",
							Size:      12,
							Animation: feedback.SkeletonNone,
							Label:     "Static placeholder",
						})
					})
				})
			},
		},
	}
}
