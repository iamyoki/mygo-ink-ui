package main

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func dataStories() []storyModule {
	cardSelected := false

	progVal := float32(0.66)
	progTicks := true
	progPct := true
	progScan := true

	bannerClicks := 0

	accOpenA := true
	accOpenB := false
	accNoBorder := false

	return []storyModule{
		{
			ID:       "card",
			Category: "DATA",
			Name:     "Card",
			Pkg:      "ink/data",
			Summary:  "扁平纸张堆叠容器（Flat / Sunken / Accent），固定 38px 页眉半调带与原生 Border()。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				data.Card(c, func() {
					ui.Row(c).FillWidth().Gap(t.Space(3)).Children(func() {
						data.Card(c, func() {
							ui.Text(c, "扁平主卡（v2.0 零投影）。").FontSize(12).TextColor(pal.TextMuted)
						}, data.CardProps{IndexLabel: "FLAT", Selected: cardSelected}).Grow(1)
						data.Card(c, func() {
							ui.Text(c, "凹槽背景容器。").FontSize(12).TextColor(pal.TextMuted)
						}, data.CardProps{Variant: data.CardSunken, IndexLabel: "SUNKEN"}).Grow(1)
						data.Card(c, func() {
							ui.Text(c, "钴蓝强调卡。").FontSize(12).TextColor(pal.AccentText)
						}, data.CardProps{Variant: data.CardAccent, IndexLabel: "ACCENT"}).Grow(1)
					})
				}, data.CardProps{Variant: data.CardFlat, IndexLabel: "ALL VARIANTS MATRIX"})
				code := fmt.Sprintf("data.Card(c, body, data.CardProps{IndexLabel: \"DOC-01\", Selected: %v})", cardSelected)
				host.variantBlock(c, t, "card-sel", "CARD · 选中态", code, func() {
					data.Card(c, func() {
						ui.Text(c, "选中态使用 2px 钴蓝实线描边。").FontSize(13).TextColor(pal.TextMuted)
					}, data.CardProps{IndexLabel: "DOC-01", Selected: cardSelected})
				}, func() {
					controlRow(c, t, "选中态", func() { forms.Switch(c.Key("cd-sel"), "", &cardSelected) })
				})
			},
		},
		{
			ID:       "badge",
			Category: "DATA",
			Name:     "Badge & Stamp",
			Pkg:      "ink/data",
			Summary:  "等宽标签、反相芯片、双线校样印章与语义状态签。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				host.variantBlock(c, t, "badge-all", "BADGE & STAMP · 全部变体", "data.Badge(c, \"TAG\")\ndata.Badge(c, \"PROOFED\", data.BadgeProps{Variant: data.BadgeStamp})", func() {
					ui.Row(c).Gap(t.Space(2.5)).Wrap().AlignItems(ui.Center).Children(func() {
						data.Badge(c, "TAG")
						data.Badge(c, "INVERSE", data.BadgeProps{Variant: data.BadgeInverse})
						data.Badge(c, "PROOFED", data.BadgeProps{Variant: data.BadgeStamp})
						data.Badge(c, "OK", data.BadgeProps{Variant: data.BadgeSuccess})
						data.Badge(c, "WARN", data.BadgeProps{Variant: data.BadgeWarning})
						data.Badge(c, "ERR", data.BadgeProps{Variant: data.BadgeDanger})
					})
				}, nil)
			},
		},
		{
			ID:       "progress",
			Category: "DATA",
			Name:     "Progress & Scan",
			Pkg:      "ink/data",
			Summary:  "主题色实填 + 纯垂直 1.5px Bayer 4×4 有序抖动扫描光条，支持可选精密刻度尺。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				data.Card(c, func() {
					data.Progress(c, 0.35, data.ProgressProps{Label: "Accent", ShowPercent: true})
					data.Progress(c, 0.68, data.ProgressProps{Label: "Scanning Dither Beam", ShowPercent: true, Scan: true})
					data.Progress(c, 0.85, data.ProgressProps{Label: "Success", Tone: data.ProgressSuccess, ShowPercent: true})
					data.Progress(c, 0.55, data.ProgressProps{Label: "Danger", Tone: data.ProgressDanger, ShowPercent: true})
				}, data.CardProps{Variant: data.CardFlat, IndexLabel: "ALL VARIANTS MATRIX"})
				code := fmt.Sprintf("data.Progress(c, %.2f, data.ProgressProps{Label: \"Indexing\", ShowPercent: %v, ShowTicks: %v, Scan: %v})", progVal, progPct, progTicks, progScan)
				host.variantBlock(c, t, "prog-play", "PROGRESS · 垂直半调扫描光条", code, func() {
					data.Progress(c, progVal, data.ProgressProps{
						Label:       "Indexing",
						Height:      14,
						ShowPercent: progPct,
						ShowTicks:   progTicks,
						Scan:        progScan,
					})
				}, func() {
					forms.Slider(c, "pr-val", &progVal, forms.SliderProps{Label: "VAL"})
					controlRow(c, t, "显示百分比", func() { forms.Switch(c.Key("pr-pct"), "", &progPct) })
					controlRow(c, t, "显示刻度", func() { forms.Switch(c.Key("pr-tck"), "", &progTicks) })
					controlRow(c, t, "半调扫描光条", func() { forms.Switch(c.Key("pr-scn"), "", &progScan) })
				})
			},
		},
		{
			ID:       "banner",
			Category: "DATA",
			Name:     "DisplayBanner",
			Pkg:      "ink/data",
			Summary:  "无边框无投影的融合网点装饰板，带光学轮廓文字防淹没；仅右侧操作芯片可交互。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				code := fmt.Sprintf("data.DisplayBanner(c, \"MYGO-INK\", data.DisplayBannerProps{\n\tSubtitle: \"DECORATIVE PRINT PLATE · CLICKED %d\",\n\tAction:   \"ENTER →\",\n\tOnAction: func() { clicks++ },\n})", bannerClicks)
				host.variantBlock(c, t, "banner-main", "DISPLAY BANNER · 无边框装饰横幅", code, func() {
					data.DisplayBanner(c, "MYGO-INK", data.DisplayBannerProps{
						Subtitle: fmt.Sprintf("DECORATIVE PRINT PLATE · CLICKED %d", bannerClicks),
						Action:   "ENTER →",
						OnAction: func() { bannerClicks++ },
					})
				}, nil)
			},
		},
		{
			ID:       "divider",
			Category: "DATA",
			Name:     "Divider",
			Pkg:      "ink/data",
			Summary:  "页内文档类实线、虚线与纸票打孔分割线，支持居中索引文字。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				host.variantBlock(c, t, "div-all", "DIVIDER · 全部样式", `data.Divider(c, data.DividerProps{Style: data.DividerPerforated, Label: "SECTION"})`, func() {
					data.Divider(c)
					data.Divider(c, data.DividerProps{Style: data.DividerDashed})
					data.Divider(c, data.DividerProps{Style: data.DividerPerforated})
					data.Divider(c, data.DividerProps{Label: "SECTION 01"})
				}, nil)
			},
		},
		{
			ID:       "accordion",
			Category: "DATA",
			Name:     "Accordion",
			Pkg:      "ink/data",
			Summary:  "折叠面板组（基于原生 ui.AccordionBase），1.5px 边框分割与 Lucide 箭头切换。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				code := fmt.Sprintf("data.Accordion(c, items, data.AccordionProps{Borderless: %v})", accNoBorder)
				host.variantBlock(c, t, "acc-main", "ACCORDION · 折叠面板", code, func() {
					data.Accordion(c, []data.AccordionItem{
						{Title: "视觉原则 · Flat Paper Stack", Open: &accOpenA, Body: func() {
							ui.Text(c, "普通卡片/按钮/输入框零投影；仅浮层使用垂直向下 IGN 渐隐阴影。").FontSize(13).TextColor(pal.TextMuted)
						}},
						{Title: "组件 API · Props 结构体", Open: &accOpenB, Body: func() {
							ui.Text(c, "全库统一可选尾参 props ...XxxProps，直接返回原生 ui.Element。").FontSize(13).TextColor(pal.TextMuted)
						}},
					}, data.AccordionProps{Borderless: accNoBorder})
				}, func() {
					controlRow(c, t, "隐藏外边框", func() { forms.Switch(c.Key("acc-nb"), "", &accNoBorder) })
				})
			},
		},
	}
}
