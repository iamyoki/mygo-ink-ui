package main

import (
	"fmt"
	"strings"

	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

type listboxDemoOption struct {
	value, label, desc, icon string
	disabled                 bool
}

func listboxDemoSpecs() []listboxDemoOption {
	return []listboxDemoOption{
		{"inbox", "收件箱 Inbox", "最近接收的文稿", "Inbox", false},
		{"drafts", "草稿箱 Drafts", "尚未发布的草稿", "FileText", false},
		{"archive", "归档 Archive", "已归档文稿（只读）", "Folder", true},
		{"starred", "星标 Starred", "重点标记的条目", "Star", false},
		{"trash", "回收站 Trash", "30 天后自动清除", "Trash2", false},
		{"shared", "共享 Shared", "团队共享空间", "Users", false},
		{"tags", "标签 Tags", "按标签浏览", "Tags", false},
		{"locked", "加密 Locked", "需要密钥解锁", "Lock", false},
	}
}

func listboxDemoIcon(name string) *ui.SVG {
	switch name {
	case "Inbox":
		return lucide.Inbox()
	case "FileText":
		return lucide.FileText()
	case "Folder":
		return lucide.Folder()
	case "Star":
		return lucide.Star()
	case "Trash2":
		return lucide.Trash2()
	case "Users":
		return lucide.Users()
	case "Tags":
		return lucide.Tags()
	case "Lock":
		return lucide.Lock()
	default:
		return nil
	}
}

func listboxDemoOptions(desc bool, limit int) []data.ListBoxOption {
	specs := listboxDemoSpecs()
	if limit > 0 && limit < len(specs) {
		specs = specs[:limit]
	}
	out := make([]data.ListBoxOption, 0, len(specs))
	for _, sp := range specs {
		o := data.ListBoxOption{
			Value:    sp.value,
			Label:    sp.label,
			Icon:     listboxDemoIcon(sp.icon),
			Disabled: sp.disabled,
		}
		if desc {
			o.Description = sp.desc
		}
		out = append(out, o)
	}
	return out
}

func listboxStory() storyModule {
	lbMultiple := false
	lbValue := "inbox"
	lbValues := []string{"inbox", "starred"}
	lbHeight := float32(220)
	lbDesc := true

	lbSingleSel := "drafts"
	lbMultiSel := []string{"inbox", "starred"}
	lbDisabledSel := "inbox"
	lbExSel := "starred"
	lbExScrollSel := "tags"

	return storyModule{
		ID:       "listbox",
		Category: "DATA",
		Name:     "ListBox",
		Pkg:      "ink/data",
		Summary:  "可选择列表：单选/多选、方向键与 Home/End/Enter/Space 导航、图标描述与禁用项、超出高度滚动；选中行抬升 Surface 纸面并配 5px 钴蓝方点。",
		Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
			pal := t.Palette

			lbCode := func() string {
				var b strings.Builder
				b.WriteString("options := []data.ListBoxOption{\n")
				for _, sp := range listboxDemoSpecs() {
					fields := []string{
						fmt.Sprintf("Value: %q", sp.value),
						fmt.Sprintf("Label: %q", sp.label),
					}
					if lbDesc && sp.desc != "" {
						fields = append(fields, fmt.Sprintf("Description: %q", sp.desc))
					}
					if sp.icon != "" {
						fields = append(fields, fmt.Sprintf("Icon: lucide.%s()", sp.icon))
					}
					if sp.disabled {
						fields = append(fields, "Disabled: true")
					}
					fmt.Fprintf(&b, "\t{%s},\n", strings.Join(fields, ", "))
				}
				b.WriteString("}\n")
				if lbMultiple {
					b.WriteString("values := []string{\"inbox\", \"starred\"}\n")
					fields := []string{
						snippetField("Label", snippetQuote("Views")),
						"Multiple: true",
						snippetField("Height", snippetFloat(lbHeight)),
						"Values: &values",
					}
					b.WriteString(snippetCall("data.ListBox(c, \"views\", options", "data.ListBoxProps", fields...))
				} else {
					b.WriteString(fmt.Sprintf("value := %q\n", lbValue))
					fields := []string{
						snippetField("Label", snippetQuote("Views")),
						snippetField("Height", snippetFloat(lbHeight)),
						"Value: &value",
					}
					b.WriteString(snippetCall("data.ListBox(c, \"views\", options", "data.ListBoxProps", fields...))
				}
				return b.String()
			}

			sectionTitle(c, t, "Usage")
			host.usageCard(c, t, "listbox-usage", lbCode, func() {
				lbMultiple = false
				lbValue = "inbox"
				lbValues = []string{"inbox", "starred"}
				lbHeight = 220
				lbDesc = true
			}, func() {
				controlRow(c, t, "多选 Multiple", func() {
					forms.Switch(c.Key("lb-multi"), "", &lbMultiple)
				})
				controlRow(c, t, "显示描述 Description", func() {
					forms.Switch(c.Key("lb-desc"), "", &lbDesc)
				})
				controlRow(c, t, "最大高度 Height", func() {
					forms.Slider(c, "lb-height", &lbHeight, forms.SliderProps{
						Min:       120,
						Max:       360,
						ValueText: snippetFloat(lbHeight) + "px",
					})
				})
			}, func() {
				props := data.ListBoxProps{Label: "Views", Height: lbHeight}
				if lbMultiple {
					props.Values = &lbValues
				} else {
					props.Value = &lbValue
				}
				ui.Column(c).AlignItems(ui.Start).Gap(t.Space(2)).Children(func() {
					data.ListBox(c, "views", listboxDemoOptions(lbDesc, 0), props).Width(420)
					summary := lbValue
					if lbMultiple {
						summary = strings.Join(lbValues, ", ")
					}
					if summary == "" {
						summary = "—"
					}
					ui.Text(c, "SELECTED · "+summary).
						Font(t.Typography.Mono).
						FontSize(t.Typography.CaptionSize).
						FontFeatures("tnum").
						TextColor(pal.TextMuted)
				})
			})

			sectionTitle(c, t, "Examples")
			host.matrixCard(c, t, "listbox-matrix", `data.ListBox(c, "views", options, data.ListBoxProps{Label: "Views", Value: &value})
data.ListBox(c, "views", options, data.ListBoxProps{Label: "Views", Multiple: true, Values: &values})
data.ListBox(c, "views", options, data.ListBoxProps{Label: "Views", Height: 172, Value: &value})
data.ListBox(c, "views", nil, data.ListBoxProps{Label: "Views", EmptyText: "暂无条目"})`, 2, []matrixCell{
				{"Single · 单选", func() {
					data.ListBox(c, "lb-m-single", listboxDemoOptions(true, 4), data.ListBoxProps{
						Label:  "Single demo",
						Value:  &lbSingleSel,
						Height: 172,
					}).FillWidth()
				}},
				{"Multiple · 多选", func() {
					data.ListBox(c, "lb-m-multi", listboxDemoOptions(true, 4), data.ListBoxProps{
						Label:    "Multi demo",
						Multiple: true,
						Values:   &lbMultiSel,
						Height:   172,
					}).FillWidth()
				}},
				{"Disabled · 禁用项", func() {
					data.ListBox(c, "lb-m-disabled", listboxDemoOptions(true, 4), data.ListBoxProps{
						Label:  "Disabled demo",
						Value:  &lbDisabledSel,
						Height: 172,
					}).FillWidth()
				}},
				{"Empty · 空态", func() {
					data.ListBox(c, "lb-m-empty", nil, data.ListBoxProps{
						Label:     "Empty demo",
						EmptyText: "暂无条目",
					}).FillWidth()
				}},
			})

			host.exampleCard(c, t, "listbox-desc", "LISTBOX · 图标与描述", `options := []data.ListBoxOption{
	{Value: "inbox", Label: "收件箱 Inbox", Description: "最近接收的文稿", Icon: lucide.Inbox()},
	{Value: "drafts", Label: "草稿箱 Drafts", Description: "尚未发布的草稿", Icon: lucide.FileText()},
	{Value: "archive", Label: "归档 Archive", Description: "已归档文稿（只读）", Icon: lucide.Folder(), Disabled: true},
	{Value: "starred", Label: "星标 Starred", Description: "重点标记的条目", Icon: lucide.Star()},
}
value := "starred"
data.ListBox(c, "views", options, data.ListBoxProps{
	Label:  "Views",
	Height: 220,
	Value:  &value,
})`, func() {
				data.ListBox(c, "lb-ex-desc", listboxDemoOptions(true, 4), data.ListBoxProps{
					Label:  "Views",
					Value:  &lbExSel,
					Height: 220,
				}).Width(420)
			})

			host.exampleCard(c, t, "listbox-scroll", "LISTBOX · 超出高度滚动", `data.ListBox(c, "views", options, data.ListBoxProps{
	Label:  "Views",
	Height: 160,
	Value:  &value,
})`, func() {
				data.ListBox(c, "lb-ex-scroll", listboxDemoOptions(true, 0), data.ListBoxProps{
					Label:  "Scrollable views",
					Value:  &lbExScrollSel,
					Height: 160,
				}).Width(420)
			})

			host.exampleCard(c, t, "listbox-empty", "LISTBOX · 空态组合", `data.ListBox(c, "views", nil, data.ListBoxProps{
	Label: "Views",
	Empty: func() {
		ui.Column(c).FillWidth().Padding(16).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Icon(c, lucide.Inbox()).Size(20, 20).TextColor(pal.TextMuted)
			ui.Text(c, "暂无条目").Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
		})
	},
})`, func() {
				data.ListBox(c, "lb-ex-empty", nil, data.ListBoxProps{
					Label: "Empty views",
					Empty: func() {
						ui.Column(c).
							FillWidth().
							Padding(t.Space(4)).
							AlignItems(ui.Center).
							Justify(ui.Center).
							Gap(t.Space(1.5)).
							Children(func() {
								ui.Icon(c, lucide.Inbox()).Size(20, 20).TextColor(pal.TextMuted)
								ui.Text(c, "暂无条目").
									Font(t.Typography.Sans).
									FontSize(t.Typography.CaptionSize).
									FontWeight(600).
									TextColor(pal.Text)
								ui.Text(c, "调整筛选条件后重试，或组合 EmptyState 组件。").
									Font(t.Typography.Sans).
									FontSize(t.Typography.CaptionSize).
									TextColor(pal.TextMuted)
							})
					},
				}).Width(420)
			})
		},
	}
}
