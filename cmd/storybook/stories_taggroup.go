package main

import (
	"strconv"
	"strings"

	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func tagListLiteral(items []string) string {
	quoted := make([]string, len(items))
	for i, item := range items {
		quoted[i] = strconv.Quote(item)
	}
	return "tags := []string{" + strings.Join(quoted, ", ") + "}"
}

func tagGroupStory() storyModule {
	tagItems := []string{"Design", "Print", "Ink"}
	tagLabel := "Document tags"
	tagReadOnly := false
	tagDisabled := false

	matDefault := []string{"Design", "Print", "Ink"}
	matReadOnly := []string{"Design", "Print"}
	matDisabled := []string{"Design", "Print"}
	matEmpty := []string{}
	exampleTags := []string{"Editorial", "Specimen"}

	tagCode := func() string {
		fields := []string{}
		if tagLabel != "Document tags" {
			fields = append(fields, snippetField("Label", snippetQuote(tagLabel)))
		}
		if tagReadOnly {
			fields = append(fields, "ReadOnly: true")
		}
		if tagDisabled {
			fields = append(fields, "Disabled: true")
		}
		return tagListLiteral(tagItems) + "\n" + snippetCall(`data.TagGroup(c, "tags", &tags`, "data.TagGroupProps", fields...)
	}

	return storyModule{
		ID:       "tag-group",
		Category: "DATA",
		Name:     "TagGroup",
		Pkg:      "ink/data",
		Summary:   "Focusable removable tag collection reusing BadgeTag chrome with read-only, disabled, click removal, and arrow-key navigation.",
		SummaryZH: "可交互可移除的标签集合，标签视觉复用 Badge 的 Tag 形态；支持只读、禁用、点击移除与方向键导航。",
		Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
			sectionTitle(c, t, "Usage")
			host.usageCard(c, t, "tag-group-usage", tagCode, func() {
				tagItems = []string{"Design", "Print", "Ink"}
				tagLabel = "Document tags"
				tagReadOnly = false
				tagDisabled = false
			}, func() {
				controlRow(c, t, "Label", func() {
					forms.Input(c, &tagLabel, forms.InputProps{Placeholder: "Document tags"})
				})
				controlSwitch(c, t, "ReadOnly", "tg-ro", &tagReadOnly)
				controlSwitch(c, t, "Disabled", "tg-dis", &tagDisabled)
			}, func() {
				data.TagGroup(c, "tags", &tagItems, data.TagGroupProps{
					Label:    tagLabel,
					ReadOnly: tagReadOnly,
					Disabled: tagDisabled,
				}).Width(420)
			})

			sectionTitle(c, t, "Examples")
			host.matrixCard(c, t, "tag-group-matrix", `data.TagGroup(c, "tags", &tags)
data.TagGroup(c, "ro", &tags, data.TagGroupProps{ReadOnly: true})
data.TagGroup(c, "dis", &tags, data.TagGroupProps{Disabled: true})
empty := []string{}
data.TagGroup(c, "empty", &empty)`, 2, []matrixCell{
				{"Default", func() {
					data.TagGroup(c, "mx-default", &matDefault).FillWidth()
				}},
				{"ReadOnly", func() {
					data.TagGroup(c, "mx-readonly", &matReadOnly, data.TagGroupProps{ReadOnly: true}).FillWidth()
				}},
				{"Disabled", func() {
					data.TagGroup(c, "mx-disabled", &matDisabled, data.TagGroupProps{Disabled: true}).FillWidth()
				}},
				{"Empty", func() {
					ui.Column(c).FillWidth().AlignItems(ui.Start).Gap(t.Space(1.5)).Children(func() {
						data.TagGroup(c, "mx-empty", &matEmpty).FillWidth()
						ui.Text(c, tr(c, "Empty collection renders safely", "空集合安全渲染")).
							Font(t.Typography.Sans).
							FontSize(t.Typography.CaptionSize).
							TextColor(t.Palette.TextMuted)
					})
				}},
			})

			host.exampleCard(c, t, "tag-group-removable", tr(c, "TAGGROUP · Removable tags", "TAGGROUP · 可移除标签集合"), `tags := []string{"Editorial", "Specimen"}
data.TagGroup(c, "example", &tags, data.TagGroupProps{Label: "Document tags"})`, func() {
				data.TagGroup(c, "example", &exampleTags, data.TagGroupProps{Label: "Document tags"}).Width(420)
			})
		},
	}
}
