package main

import (
	"fmt"
	"strings"

	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/navigation"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func navigationStories() []storyModule {
	tabIdx := 0
	tabLabels := []string{"Overview", "Tokens", "Motion"}
	tabCodes := []string{"01", "02", "03"}

	segIdx := 1
	segLabels := []string{"Day", "Week", "Month", "Year"}

	tabsCode := func() string {
		var b strings.Builder
		fmt.Fprintf(&b, "tabs := []navigation.TabItem{\n")
		for i := range tabLabels {
			fmt.Fprintf(&b, "\t{Label: %q, Code: %q},\n", tabLabels[i], tabCodes[i])
		}
		fmt.Fprintf(&b, "}\nselected := %d\nnavigation.Tabs(c, tabs, &selected)", tabIdx)
		return b.String()
	}

	segCode := func() string {
		quoted := make([]string, len(segLabels))
		for i, l := range segLabels {
			quoted[i] = fmt.Sprintf("%q", l)
		}
		return fmt.Sprintf("selected := %d\nnavigation.Segmented(c, &selected, []string{%s})", segIdx, strings.Join(quoted, ", "))
	}

	return []storyModule{
		{
			ID:       "tabs",
			Category: "NAVIGATION",
			Name:     "Tabs",
			Pkg:      "ink/navigation",
			Summary:   "Index-card tabs with BorderWidth-aligned continuous baseline and flat active selection.",
			SummaryZH: "索引卡页签组，原生 BorderWidth 对齐连续基线，选中态无多余外阴影。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				items := func(idx int) []navigation.TabItem {
					out := make([]navigation.TabItem, len(tabLabels))
					for i := range tabLabels {
						out[i] = navigation.TabItem{Label: tabLabels[i], Code: tabCodes[i]}
					}
					return out
				}
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "tabs-usage", tabsCode, func() {
					tabIdx = 0
					tabLabels = []string{"Overview", "Tokens", "Motion"}
				}, func() {
					for i := range tabLabels {
						i := i
						controlRow(c, t, fmt.Sprintf("Tab %d", i+1), func() {
							forms.Input(c, &tabLabels[i], forms.InputProps{Placeholder: tabCodes[i]})
						})
					}
					controlRow(c, t, "Selected", func() {
						items := []choiceItem{}
						for i := range tabLabels {
							idx := i
							items = append(items, choiceItem{tabLabels[i], tabIdx == idx, func() { tabIdx = idx }})
						}
						choiceButtons(c, "tabs-sel", items)
					})
				}, func() {
					navigation.Tabs(c, items(tabIdx), &tabIdx)
					label := "—"
					if tabIdx >= 0 && tabIdx < len(tabLabels) {
						label = tabLabels[tabIdx]
					}
					ui.Text(c, fmt.Sprintf("Active tab: %s", label)).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
				})

				sectionTitle(c, t, "Examples")
				mat := []matrixCell{}
				for i := range tabLabels {
					idx := i
					mat = append(mat, matrixCell{
						Label: fmt.Sprintf("selected = %d", idx),
						Preview: func() {
							sel := idx
							navigation.Tabs(c, []navigation.TabItem{
								{Label: "Overview", Code: "01"},
								{Label: "Tokens", Code: "02"},
								{Label: "Motion", Code: "03"},
							}, &sel)
						},
					})
				}
				host.matrixCard(c, t, "tabs-matrix", `tabs := []navigation.TabItem{
	{Label: "Overview", Code: "01"},
	{Label: "Tokens", Code: "02"},
	{Label: "Motion", Code: "03"},
}
navigation.Tabs(c, tabs, &selected)`, 3, mat)

				host.exampleCard(c, t, "tabs-index", tr(c, "TABS · Index card tabs", "TABS · 索引卡页签"), `navigation.Tabs(c, []navigation.TabItem{
	{Label: "Overview", Code: "01"},
	{Label: "Tokens", Code: "02"},
	{Label: "Motion", Code: "03"},
}, &selected)`, func() {
					sel := 1
					navigation.Tabs(c, []navigation.TabItem{
						{Label: "Overview", Code: "01"},
						{Label: "Tokens", Code: "02"},
						{Label: "Motion", Code: "03"},
					}, &sel)
				})
			},
		},
		{
			ID:       "segmented",
			Category: "NAVIGATION",
			Name:     "Segmented",
			Pkg:      "ink/navigation",
			Summary:   "Segmented toggle control built on ui.SegmentedBase with inverted selection and crisp 0px outline.",
			SummaryZH: "分段切换控件（基于原生 ui.SegmentedBase），反色选中态与锐利 0px 轮廓。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "seg-usage", segCode, func() {
					segIdx = 1
					segLabels = []string{"Day", "Week", "Month", "Year"}
				}, func() {
					for i := range segLabels {
						i := i
						controlRow(c, t, fmt.Sprintf("Segment %d", i+1), func() {
							forms.Input(c, &segLabels[i], forms.InputProps{Placeholder: "Label"})
						})
					}
					controlRow(c, t, "Selected", func() {
						items := []choiceItem{}
						for i := range segLabels {
							idx := i
							items = append(items, choiceItem{segLabels[i], segIdx == idx, func() { segIdx = idx }})
						}
						choiceButtons(c, "seg-sel", items)
					})
				}, func() {
					navigation.Segmented(c, &segIdx, segLabels)
				})

				sectionTitle(c, t, "Examples")
				mat := []matrixCell{}
				for i, label := range []string{"Day", "Week", "Month", "Year"} {
					idx := i
					lb := label
					mat = append(mat, matrixCell{
						Label: "selected · " + lb,
						Preview: func() {
							sel := idx
							navigation.Segmented(c, &sel, []string{"Day", "Week", "Month", "Year"})
						},
					})
				}
				host.matrixCard(c, t, "seg-matrix", `selected := 1
navigation.Segmented(c, &selected, []string{"Day", "Week", "Month", "Year"})`, 2, mat)

				host.exampleCard(c, t, "seg-month", tr(c, "SEGMENTED · Time range toggle", "SEGMENTED · 时间范围切换"), `selected := 2
navigation.Segmented(c, &selected, []string{"Day", "Week", "Month", "Year"})`, func() {
					sel := 2
					navigation.Segmented(c, &sel, []string{"Day", "Week", "Month", "Year"})
				})
			},
		},
	}
}
