package main

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func emptyStateStories() []storyModule {
	esTitle := "No documents"
	esDesc := "Create your first document or import an existing folder."
	esAction := "New document"
	esIcon := true
	esCompact := false
	esClicks := 0

	code := func() string {
		fields := []string{}
		if esIcon {
			fields = append(fields, "Icon: lucide.Inbox()")
		}
		if esTitle != "" {
			fields = append(fields, snippetField("Title", snippetQuote(esTitle)))
		}
		if esDesc != "" {
			fields = append(fields, snippetField("Description", snippetQuote(esDesc)))
		}
		if esAction != "" {
			fields = append(fields, snippetField("ActionLabel", snippetQuote(esAction)))
			fields = append(fields, "OnAction: func() { clicks++ }")
		}
		if esCompact {
			fields = append(fields, "Compact: true")
		}
		return snippetCall("data.EmptyState(c", "data.EmptyStateProps", fields...)
	}

	return []storyModule{
		{
			ID:       "emptystate",
			Category: "DATA",
			Name:     "EmptyState",
			Pkg:      "ink/data",
			Summary:   "Centered empty-state block with optional icon, title, description, and action button reusing ink/actions, plus a compact overlay variant.",
			SummaryZH: "居中空状态板块，可选图标、标题、说明与复用 ink/actions 的操作按钮，支持浮层/下拉内的紧凑形态。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "emptystate-usage", code, func() {
					esTitle = "No documents"
					esDesc = "Create your first document or import an existing folder."
					esAction = "New document"
					esIcon = true
					esCompact = false
					esClicks = 0
				}, func() {
					controlRow(c, t, "Title", func() {
						forms.Input(c, &esTitle, forms.InputProps{Placeholder: "No documents"})
					})
					controlRow(c, t, "Description", func() {
						forms.Input(c, &esDesc, forms.InputProps{Placeholder: "Description"})
					})
					controlRow(c, t, "ActionLabel", func() {
						forms.Input(c, &esAction, forms.InputProps{Placeholder: "Empty hides action"})
					})
					controlSwitch(c, t, "Icon", "es-ico", &esIcon)
					controlSwitch(c, t, "Compact", "es-cmp", &esCompact)
				}, func() {
					props := data.EmptyStateProps{
						Title:       esTitle,
						Description: esDesc,
						ActionLabel: esAction,
						Compact:     esCompact,
					}
					if esIcon {
						props.Icon = lucide.Inbox()
					}
					if esAction != "" {
						props.OnAction = func() { esClicks++ }
					}
					if esClicks > 0 {
						props.Description = fmt.Sprintf(tr(c, "%s · triggered %d times", "%s · 已触发 %d 次"), esDesc, esClicks)
					}
					data.EmptyState(c, props).Width(420)
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "emptystate-matrix", `data.EmptyState(c, data.EmptyStateProps{
	Icon:        lucide.Inbox(),
	Title:       "No documents",
	Description: "Create your first document.",
	ActionLabel: "New document",
	OnAction:    func() { clicks++ },
})
data.EmptyState(c, data.EmptyStateProps{
	Title:       "No results",
	Description: "Try another search term.",
	ActionLabel: "Clear",
	Compact:     true,
	OnAction:    func() { clear() },
})`, 2, []matrixCell{
					{tr(c, "Regular · Icon + action", "常规 · 图标 + 操作"), func() {
						data.EmptyState(c, data.EmptyStateProps{
							Icon:        lucide.Inbox(),
							Title:       "No documents",
							Description: "Create your first document to get started.",
							ActionLabel: "New document",
							OnAction:    func() {},
						}).FillWidth()
					}},
					{tr(c, "Compact · Overlay / dropdown", "紧凑 · 浮层 / 下拉"), func() {
						data.EmptyState(c, data.EmptyStateProps{
							Icon:        lucide.Search(),
							Title:       "No results",
							Description: "Try another search term.",
							ActionLabel: "Clear",
							Compact:     true,
							OnAction:    func() {},
						}).FillWidth()
					}},
					{tr(c, "No action · Description only", "无操作 · 仅说明"), func() {
						data.EmptyState(c, data.EmptyStateProps{
							Icon:        lucide.Inbox(),
							Title:       "Nothing synced",
							Description: "Rows will appear once your device connects.",
						}).FillWidth()
					}},
					{tr(c, "Minimal · Title only", "极简 · 仅标题"), func() {
						data.EmptyState(c, data.EmptyStateProps{Title: "Empty"}).FillWidth()
					}},
				})

				host.exampleCard(c, t, "emptystate-overlay", tr(c, "EMPTYSTATE · Compact overlay", "EMPTYSTATE · 浮层内紧凑空态"), `data.EmptyState(c, data.EmptyStateProps{
	Icon:        lucide.Search(),
	Title:       "No matches",
	Description: "Try a different keyword.",
	ActionLabel: "Clear filter",
	Compact:     true,
	OnAction:    func() { clear() },
})`, func() {
					data.EmptyState(c, data.EmptyStateProps{
						Icon:        lucide.Search(),
						Title:       "No matches",
						Description: "Try a different keyword.",
						ActionLabel: "Clear filter",
						Compact:     true,
						OnAction:    func() {},
					}).Width(320)
				})
			},
		},
	}
}
