package main

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/navigation"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func navigationStories() []storyModule {
	tabIdx := 0
	segIdx := 1

	return []storyModule{
		{
			ID:       "tabs",
			Category: "NAVIGATION",
			Name:     "Tabs",
			Pkg:      "ink/navigation",
			Summary:  "索引卡页签组，原生 BorderWidth 对齐连续基线，选中态无多余外阴影。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				items := []navigation.TabItem{
					{Label: "Overview", Code: "01"},
					{Label: "Tokens", Code: "02"},
					{Label: "Motion", Code: "03"},
				}
				host.variantBlock(c, t, "tabs-main", "TABS · 索引页签", "navigation.Tabs(c, items, &selected)", func() {
					navigation.Tabs(c, items, &tabIdx)
					ui.Text(c, fmt.Sprintf("Active tab: %s", items[tabIdx].Label)).Font(t.Typography.Mono).FontSize(11).TextColor(pal.TextMuted)
				}, nil)
			},
		},
		{
			ID:       "segmented",
			Category: "NAVIGATION",
			Name:     "Segmented",
			Pkg:      "ink/navigation",
			Summary:  "分段切换控件（基于原生 ui.SegmentedBase），反色选中态与锐利 0px 轮廓。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				host.variantBlock(c, t, "seg-main", "SEGMENTED · 分段切换", `navigation.Segmented(c, &idx, []string{"Day", "Week", "Month", "Year"})`, func() {
					navigation.Segmented(c, &segIdx, []string{"Day", "Week", "Month", "Year"})
				}, nil)
			},
		},
	}
}
