package main

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/feedback"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func feedbackStories() []storyModule {
	alertVisible := true
	toastVisible := true

	return []storyModule{
		{
			ID:       "alert",
			Category: "FEEDBACK",
			Name:     "Alert",
			Pkg:      "ink/feedback",
			Summary:  "全包围语义提醒条，支持 Info / Success / Warning / Danger 与关闭。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				host.variantBlock(c, t, "alt-main", "ALERT · 全包围语义提醒", `feedback.Alert(c, "设计规范已更新", feedback.AlertProps{Title: "Notice", Tone: feedback.ToneSuccess, Dismissible: true})`, func() {
					if alertVisible {
						feedback.Alert(c.Key("a-s"), "设计规范已同步至 v2.0", feedback.AlertProps{
							Title:       "已更新",
							Tone:        feedback.ToneSuccess,
							Dismissible: true,
							OnDismiss:   func() { alertVisible = false },
						})
					} else if actions.Button(c.Key("a-re"), "恢复 Alert").Clicked() {
						alertVisible = true
					}
					feedback.Alert(c.Key("a-w"), "请勿在暗色模式下使用纯白外边框", feedback.AlertProps{Tone: feedback.ToneWarning})
					feedback.Alert(c.Key("a-d"), "连接远程索引服务失败", feedback.AlertProps{Tone: feedback.ToneDanger})
				}, nil)
			},
		},
		{
			ID:       "toast",
			Category: "FEEDBACK",
			Name:     "Toast",
			Pkg:      "ink/feedback",
			Summary:  "浮动通知卡片，使用 ElevationMD（y+6, spr 14 垂直 IGN 渐隐阴影）。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				host.variantBlock(c, t, "tst-main", "TOAST · ElevationMD 浮层通知", `feedback.Toast(c, "已写入工作区", feedback.ToastProps{Code: "SAVED", Tone: feedback.ToneSuccess, Closable: true})`, func() {
					if toastVisible {
						feedback.Toast(c.Key("t-ok"), "设计规范变更已写入本地工作区", feedback.ToastProps{
							Code:     "SAVED",
							Tone:     feedback.ToneSuccess,
							Closable: true,
							OnClose:  func() { toastVisible = false },
						})
					} else if actions.Button(c.Key("t-re"), "显示 Toast", actions.ButtonProps{Variant: actions.Primary}).Clicked() {
						toastVisible = true
					}
					feedback.Toast(c.Key("t-er"), "无法连接远程索引服务", feedback.ToastProps{Code: "ERROR", Tone: feedback.ToneDanger})
				}, nil)
			},
		},
	}
}
