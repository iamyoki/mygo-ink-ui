package main

import (
	"fmt"
	"strconv"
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
		{"inbox", "Inbox", "Recently received documents", "Inbox", false},
		{"drafts", "Drafts", "Unpublished drafts", "FileText", false},
		{"archive", "Archive", "Archived documents (read-only)", "Folder", true},
		{"starred", "Starred", "Flagged priority items", "Star", false},
		{"trash", "Trash", "Automatically cleared after 30 days", "Trash2", false},
		{"shared", "Shared", "Team shared workspace", "Users", false},
		{"tags", "Tags", "Browse by tag", "Tags", false},
		{"locked", "Locked", "Requires key to unlock", "Lock", false},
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
	lbHeight := float32(232)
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
		Summary:   "Selectable list with single/multi selection, Arrow/Home/End/Enter/Space navigation, icons, descriptions, disabled items, scrolling, and raised selected plate with a 5px cobalt square dot.",
		SummaryZH: "可选择列表：单选/多选、方向键与 Home/End/Enter/Space 导航、图标描述与禁用项、超出高度滚动；选中行抬升 Surface 纸面并配 5px 钴蓝方点。",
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
					quoted := make([]string, len(lbValues))
					for i, v := range lbValues {
						quoted[i] = strconv.Quote(v)
					}
					b.WriteString("values := []string{" + strings.Join(quoted, ", ") + "}\n")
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
				lbHeight = 232
				lbDesc = true
			}, func() {
				controlSwitch(c, t, "Multiple", "lb-multi", &lbMultiple)
				controlSwitch(c, t, "Description", "lb-desc", &lbDesc)
				controlRow(c, t, "Height", func() {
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
data.ListBox(c, "views", nil, data.ListBoxProps{Label: "Views", EmptyText: "No items"})`, 2, []matrixCell{
				{tr(c, "Single", "单选"), func() {
					data.ListBox(c, "lb-m-single", listboxDemoOptions(true, 4), data.ListBoxProps{
						Label:  "Single demo",
						Value:  &lbSingleSel,
						Height: 172,
					}).FillWidth()
				}},
				{tr(c, "Multiple", "多选"), func() {
					data.ListBox(c, "lb-m-multi", listboxDemoOptions(true, 4), data.ListBoxProps{
						Label:    "Multi demo",
						Multiple: true,
						Values:   &lbMultiSel,
						Height:   172,
					}).FillWidth()
				}},
				{tr(c, "Disabled item", "禁用项"), func() {
					data.ListBox(c, "lb-m-disabled", listboxDemoOptions(true, 4), data.ListBoxProps{
						Label:  "Disabled demo",
						Value:  &lbDisabledSel,
						Height: 172,
					}).FillWidth()
				}},
				{tr(c, "Empty", "空态"), func() {
					data.ListBox(c, "lb-m-empty", nil, data.ListBoxProps{
						Label:     "Empty demo",
						EmptyText: "No items",
					}).FillWidth()
				}},
			})

			host.exampleCard(c, t, "listbox-desc", tr(c, "LISTBOX · Icons & descriptions", "LISTBOX · 图标与描述"), `options := []data.ListBoxOption{
	{Value: "inbox", Label: "Inbox", Description: "Recently received documents", Icon: lucide.Inbox()},
	{Value: "drafts", Label: "Drafts", Description: "Unpublished drafts", Icon: lucide.FileText()},
	{Value: "archive", Label: "Archive", Description: "Archived documents (read-only)", Icon: lucide.Folder(), Disabled: true},
	{Value: "starred", Label: "Starred", Description: "Flagged priority items", Icon: lucide.Star()},
}
value := "starred"
data.ListBox(c, "views", options, data.ListBoxProps{
	Label:  "Views",
	Height: 232,
	Value:  &value,
})`, func() {
				data.ListBox(c, "lb-ex-desc", listboxDemoOptions(true, 4), data.ListBoxProps{
					Label:  "Views",
					Value:  &lbExSel,
					Height: 232,
				}).Width(420)
			})

			host.exampleCard(c, t, "listbox-scroll", tr(c, "LISTBOX · Scrollable height", "LISTBOX · 超出高度滚动"), `data.ListBox(c, "views", options, data.ListBoxProps{
	Label:  "Views",
	Height: 172,
	Value:  &value,
})`, func() {
				data.ListBox(c, "lb-ex-scroll", listboxDemoOptions(true, 0), data.ListBoxProps{
					Label:  "Scrollable views",
					Value:  &lbExScrollSel,
					Height: 172,
				}).Width(420)
			})

			host.exampleCard(c, t, "listbox-empty", tr(c, "LISTBOX · EmptyState composition", "LISTBOX · 空态组合"), `data.ListBox(c, "views", nil, data.ListBoxProps{
	Label: "Views",
	Empty: func() {
		data.EmptyState(c, data.EmptyStateProps{
			Icon:        lucide.Inbox(),
			Title:       "No items",
			Description: "Adjust filters and try again.",
			Compact:     true,
		})
	},
})`, func() {
				data.ListBox(c, "lb-ex-empty", nil, data.ListBoxProps{
					Label: "Empty views",
					Empty: func() {
						data.EmptyState(c, data.EmptyStateProps{
							Icon:        lucide.Inbox(),
							Title:       "No items",
							Description: "Adjust filters and try again, or compose EmptyState.",
							Compact:     true,
						})
					},
				}).Width(420)
			})
		},
	}
}
