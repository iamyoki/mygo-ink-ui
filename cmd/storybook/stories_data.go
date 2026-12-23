package main

import (
	"fmt"
	"strings"

	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func badgeVariantName(v data.BadgeVariant) string {
	switch v {
	case data.BadgeInverse:
		return "data.BadgeInverse"
	case data.BadgeStamp:
		return "data.BadgeStamp"
	case data.BadgeSuccess:
		return "data.BadgeSuccess"
	case data.BadgeWarning:
		return "data.BadgeWarning"
	case data.BadgeDanger:
		return "data.BadgeDanger"
	default:
		return "data.BadgeTag"
	}
}

func badgeVariantLabel(v data.BadgeVariant) string {
	switch v {
	case data.BadgeInverse:
		return "Inverse"
	case data.BadgeStamp:
		return "Stamp"
	case data.BadgeSuccess:
		return "Success"
	case data.BadgeWarning:
		return "Warning"
	case data.BadgeDanger:
		return "Danger"
	default:
		return "Tag"
	}
}

func progressToneName(tone data.ProgressTone) string {
	switch tone {
	case data.ProgressInk:
		return "data.ProgressInk"
	case data.ProgressSuccess:
		return "data.ProgressSuccess"
	case data.ProgressWarning:
		return "data.ProgressWarning"
	case data.ProgressDanger:
		return "data.ProgressDanger"
	default:
		return "data.ProgressAccent"
	}
}

func progressToneLabel(tone data.ProgressTone) string {
	switch tone {
	case data.ProgressInk:
		return "Ink"
	case data.ProgressSuccess:
		return "Success"
	case data.ProgressWarning:
		return "Warning"
	case data.ProgressDanger:
		return "Danger"
	default:
		return "Accent"
	}
}

func dividerStyleName(s data.DividerStyle) string {
	switch s {
	case data.DividerDashed:
		return "data.DividerDashed"
	case data.DividerPerforated:
		return "data.DividerPerforated"
	default:
		return "data.DividerSolid"
	}
}

func dataStories() []storyModule {
	cardVariant := data.CardFlat
	cardIndex := "DOC-01"
	cardNote := "v2.0"
	cardHeaderRight := false
	cardPad := float32(16)
	cardGap := float32(10)
	cardSelected := false

	badgeLabel := "TAG"
	badgeVariant := data.BadgeTag

	progVal := float32(0.66)
	progLabel := "Indexing"
	progTone := data.ProgressAccent
	progHeight := float32(14)
	progTicks := true
	progPct := true
	progScan := true
	progManual := false
	progPhase := float32(0.35)

	bannerTitle := "MYGO-INK"
	bannerSubtitle := "DECORATIVE PRINT PLATE · CLICK RIGHT ACTION"
	bannerAction := "ENTER →"
	bannerHeight := float32(84)
	bannerAngle := float32(10)
	bannerClicks := 0

	divStyle := data.DividerSolid
	divLabel := ""

	accOpenA := true
	accOpenB := false
	accBorderless := false

	avatarName := "Ada Lovelace"
	avatarSeed := "ada"
	avatarVariant := data.AvatarDiceBear
	avatarUseImage := false
	avatarDisabled := false
	avatarStyle := data.DefaultDiceBearStyle
	avatarShape := data.AvatarSquare
	avatarSize := float32(40)

	cardCode := func() string {
		fields := []string{}
		if cardVariant != data.CardFlat {
			switch cardVariant {
			case data.CardSunken:
				fields = append(fields, "Variant: data.CardSunken")
			case data.CardAccent:
				fields = append(fields, "Variant: data.CardAccent")
			}
		}
		if cardIndex != "" {
			fields = append(fields, snippetField("IndexLabel", snippetQuote(cardIndex)))
		}
		if cardNote != "" {
			fields = append(fields, snippetField("HeaderNote", snippetQuote(cardNote)))
		}
		if cardHeaderRight {
			fields = append(fields, "HeaderRight: func() { data.Badge(c, \"LIVE\", data.BadgeProps{Variant: data.BadgeSuccess}) }")
		}
		if cardPad != 16 {
			fields = append(fields, snippetField("Padding", "data.Float("+snippetFloat(cardPad)+")"))
		}
		if cardGap != 10 {
			fields = append(fields, snippetField("Gap", "data.Float("+snippetFloat(cardGap)+")"))
		}
		if cardSelected {
			fields = append(fields, "Selected: true")
		}
		return snippetCall("data.Card(c, body", "data.CardProps", fields...)
	}

	progressCode := func() string {
		fields := []string{}
		if progLabel != "" {
			fields = append(fields, snippetField("Label", snippetQuote(progLabel)))
		}
		if progPct {
			fields = append(fields, "ShowPercent: true")
		}
		if progTicks {
			fields = append(fields, "ShowTicks: true")
		}
		if progHeight != 12 {
			fields = append(fields, snippetField("Height", snippetFloat(progHeight)))
		}
		if progTone != data.ProgressAccent {
			fields = append(fields, snippetField("Tone", progressToneName(progTone)))
		}
		if progScan && !progManual {
			fields = append(fields, "Scan: true")
		}
		if progManual {
			fields = append(fields, "ScanPhase: &phase")
		}
		call := fmt.Sprintf("data.Progress(c, %s", snippetFloat(progVal))
		return snippetCall(call, "data.ProgressProps", fields...)
	}

	bannerCode := func() string {
		fields := []string{
			snippetField("Subtitle", snippetQuote(bannerSubtitle)),
			snippetField("Action", snippetQuote(bannerAction)),
		}
		if bannerHeight != 84 {
			fields = append(fields, snippetField("Height", snippetFloat(bannerHeight)))
		}
		if bannerAngle != 10 {
			fields = append(fields, snippetField("AngleDeg", snippetFloat(bannerAngle)))
		}
		fields = append(fields, "OnAction: func() { clicks++ }")
		return snippetCall("data.DisplayBanner(c, \""+bannerTitle+"\"", "data.DisplayBannerProps", fields...)
	}

	avatarCode := func() string {
		fields := []string{}
		if avatarUseImage {
			fields = append(fields, "Image: localBitmap")
		} else {
			switch avatarVariant {
			case data.AvatarInitials:
				fields = append(fields, "Variant: data.AvatarInitials")
			case data.AvatarDiceBear:
				fields = append(fields, "Variant: data.AvatarDiceBear")
			}
		}
		if !avatarUseImage && avatarVariant != data.AvatarInitials && avatarSeed != "" {
			fields = append(fields, snippetField("Seed", snippetQuote(avatarSeed)))
		}
		if !avatarUseImage && avatarVariant != data.AvatarInitials && avatarStyle != data.DefaultDiceBearStyle {
			fields = append(fields, snippetField("DiceBearStyle", snippetQuote(avatarStyle)))
		}
		if avatarShape == data.AvatarCircle {
			fields = append(fields, "Shape: data.AvatarCircle")
		}
		if avatarDisabled {
			fields = append(fields, "Disabled: true")
		}
		if int(avatarSize+0.5) != data.DefaultAvatarSize {
			fields = append(fields, snippetField("Size", fmt.Sprintf("%d", int(avatarSize+0.5))))
		}
		return snippetCall("data.Avatar(c, "+snippetQuote(avatarName), "data.AvatarProps", fields...)
	}

	return append([]storyModule{
		{
			ID:       "card",
			Category: "DATA",
			Name:     "Card",
			Pkg:      "ink/data",
			Summary:   "Flat paper-stack container (Flat / Sunken / Accent) with a fixed 38px halftone header band and native Border().",
			SummaryZH: "扁平纸张堆叠容器（Flat / Sunken / Accent），固定 38px 页眉半调带与原生 Border()。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "card-usage", cardCode, func() {
					cardVariant = data.CardFlat
					cardIndex = "DOC-01"
					cardNote = "v2.0"
					cardHeaderRight = false
					cardPad = 16
					cardGap = 10
					cardSelected = false
				}, func() {
					controlRow(c, t, "Variant", func() {
						choiceButtons(c, "card-var", []choiceItem{
							{"Flat", cardVariant == data.CardFlat, func() { cardVariant = data.CardFlat }},
							{"Sunken", cardVariant == data.CardSunken, func() { cardVariant = data.CardSunken }},
							{"Accent", cardVariant == data.CardAccent, func() { cardVariant = data.CardAccent }},
						})
					})
					controlRow(c, t, "IndexLabel", func() {
						forms.Input(c, &cardIndex, forms.InputProps{Placeholder: "DOC-01"})
					})
					controlRow(c, t, "HeaderNote", func() {
						forms.Input(c, &cardNote, forms.InputProps{Placeholder: "v2.0"})
					})
					controlSwitch(c, t, "HeaderRight", "cd-hr", &cardHeaderRight)
					controlRow(c, t, "Padding", func() {
						forms.Slider(c, "cd-pad", &cardPad, forms.SliderProps{Min: 0, Max: 28, ValueText: snippetFloat(cardPad) + "px"})
					})
					controlRow(c, t, "Gap", func() {
						forms.Slider(c, "cd-gap", &cardGap, forms.SliderProps{Min: 0, Max: 20, ValueText: snippetFloat(cardGap) + "px"})
					})
					controlSwitch(c, t, "Selected", "cd-sel", &cardSelected)
				}, func() {
					pad, gap := cardPad, cardGap
					props := data.CardProps{
						Variant:    cardVariant,
						IndexLabel: cardIndex,
						HeaderNote: cardNote,
						Padding:    &pad,
						Gap:        &gap,
						Selected:   cardSelected,
					}
					if cardHeaderRight {
						props.HeaderRight = func() {
							data.Badge(c, "LIVE", data.BadgeProps{Variant: data.BadgeSuccess})
						}
					}
					data.Card(c, func() {
						ui.Text(c, "Flat paper-stack container content.").Font(t.Typography.Sans).FontSize(t.Typography.BodySize).TextColor(textColorForCard(cardVariant, pal))
						ui.Text(c, "Fixed 38px halftone header band · native Border()").Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).TextColor(mutedForCard(cardVariant, pal))
					}, props).Width(420)
				})

				sectionTitle(c, t, "Examples")
				matrixCard := func(label string, props data.CardProps, body string) matrixCell {
					return matrixCell{
						Label: label,
						Preview: func() {
							data.Card(c, func() {
								ui.Text(c, body).Font(t.Typography.Sans).FontSize(t.Typography.BodySize).TextColor(textColorForCard(props.Variant, pal))
							}, props).FillWidth()
						},
					}
				}
				host.matrixCard(c, t, "card-matrix", `data.Card(c, body, data.CardProps{IndexLabel: "FLAT"})
data.Card(c, body, data.CardProps{Variant: data.CardSunken, IndexLabel: "SUNKEN"})
data.Card(c, body, data.CardProps{Variant: data.CardAccent, IndexLabel: "ACCENT"})
data.Card(c, body, data.CardProps{IndexLabel: "SELECTED", Selected: true})`, 2, []matrixCell{
					matrixCard("Flat", data.CardProps{IndexLabel: "FLAT"}, tr(c, "Flat primary card (v2.0 zero shadow)", "扁平主卡（v2.0 零投影）")),
					matrixCard("Sunken", data.CardProps{Variant: data.CardSunken, IndexLabel: "SUNKEN"}, tr(c, "Sunken tray container", "凹槽背景容器")),
					matrixCard("Accent", data.CardProps{Variant: data.CardAccent, IndexLabel: "ACCENT"}, tr(c, "Cobalt accent card", "钴蓝强调卡")),
					matrixCard("Selected", data.CardProps{IndexLabel: "SELECTED", Selected: true}, tr(c, "Selected 2px cobalt outline", "选中态 2px 钴蓝描边")),
				})

				host.exampleCard(c, t, "card-header", tr(c, "CARD · Header label & action", "CARD · 带页眉标签与动作"), `data.Card(c, body, data.CardProps{
	IndexLabel: "DOC-01",
	HeaderNote: "v2.0",
	HeaderRight: func() {
		data.Badge(c, "LIVE", data.BadgeProps{Variant: data.BadgeSuccess})
	},
})`, func() {
					data.Card(c, func() {
						ui.Text(c, tr(c, "Selected cards use a solid 2px cobalt outline.", "选中态使用 2px 钴蓝实线描边。")).Font(t.Typography.Sans).FontSize(t.Typography.BodySize).TextColor(pal.Text)
					}, data.CardProps{
						IndexLabel: "DOC-01",
						HeaderNote: "v2.0",
						HeaderRight: func() {
							data.Badge(c, "LIVE", data.BadgeProps{Variant: data.BadgeSuccess})
						},
					}).Width(420)
				})

				host.exampleCard(c, t, "card-sunken", tr(c, "CARD · Sunken group", "CARD · 凹槽分组"), `data.Card(c, body, data.CardProps{
	Variant:    data.CardSunken,
	IndexLabel: "GROUP",
	Padding:    data.Float(12),
	Gap:        data.Float(8),
})`, func() {
					pad, gap := float32(12), float32(8)
					data.Card(c, func() {
						ui.Text(c, tr(c, "Sunken container for secondary grouped content.", "用于分组次级内容的凹槽容器。")).Font(t.Typography.Sans).FontSize(t.Typography.BodySize).TextColor(pal.Text)
						ui.Text(c, "BorderThin · SurfaceSunken").Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
					}, data.CardProps{Variant: data.CardSunken, IndexLabel: "GROUP", Padding: &pad, Gap: &gap}).Width(420)
				})
			},
		},
		{
			ID:       "badge",
			Category: "DATA",
			Name:     "Badge & Stamp",
			Pkg:      "ink/data",
			Summary:   "Monospace label chips, inverse pills, double-bordered proof stamps, and semantic status badges.",
			SummaryZH: "等宽标签、反相芯片、双线校样印章与语义状态签。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "badge-usage", func() string {
					fields := []string{}
					if badgeVariant != data.BadgeTag {
						fields = append(fields, snippetField("Variant", badgeVariantName(badgeVariant)))
					}
					return snippetCall("data.Badge(c, \""+badgeLabel+"\"", "data.BadgeProps", fields...)
				}, func() {
					badgeLabel = "TAG"
					badgeVariant = data.BadgeTag
				}, func() {
					controlRow(c, t, "Text", func() {
						forms.Input(c, &badgeLabel, forms.InputProps{Placeholder: "TAG"})
					})
					controlRow(c, t, "Variant", func() {
						items := []choiceItem{}
						for _, v := range []data.BadgeVariant{data.BadgeTag, data.BadgeInverse, data.BadgeStamp, data.BadgeSuccess, data.BadgeWarning, data.BadgeDanger} {
							vv := v
							items = append(items, choiceItem{badgeVariantLabel(vv), badgeVariant == vv, func() { badgeVariant = vv }})
						}
						choiceButtons(c, "badge-var", items)
					})
				}, func() {
					data.Badge(c, badgeLabel, data.BadgeProps{Variant: badgeVariant})
				})

				sectionTitle(c, t, "Examples")
				mat := []matrixCell{}
				for _, v := range []data.BadgeVariant{data.BadgeTag, data.BadgeInverse, data.BadgeStamp, data.BadgeSuccess, data.BadgeWarning, data.BadgeDanger} {
					vv := v
					label := badgeVariantLabel(vv)
					text := label
					if vv == data.BadgeStamp {
						text = "PROOFED"
					}
					mat = append(mat, matrixCell{
						Label: label,
						Preview: func() {
							data.Badge(c, text, data.BadgeProps{Variant: vv})
						},
					})
				}
				host.matrixCard(c, t, "badge-matrix", `data.Badge(c, "TAG")
data.Badge(c, "INVERSE", data.BadgeProps{Variant: data.BadgeInverse})
data.Badge(c, "PROOFED", data.BadgeProps{Variant: data.BadgeStamp})
data.Badge(c, "OK", data.BadgeProps{Variant: data.BadgeSuccess})
data.Badge(c, "WARN", data.BadgeProps{Variant: data.BadgeWarning})
data.Badge(c, "ERR", data.BadgeProps{Variant: data.BadgeDanger})`, 3, mat)

				host.exampleCard(c, t, "badge-semantic", tr(c, "BADGE · Semantic status group", "BADGE · 语义状态签组"), `data.Badge(c, "OK", data.BadgeProps{Variant: data.BadgeSuccess})
data.Badge(c, "WARN", data.BadgeProps{Variant: data.BadgeWarning})
data.Badge(c, "ERR", data.BadgeProps{Variant: data.BadgeDanger})`, func() {
					ui.Row(c).Gap(t.Space(2)).Wrap().Children(func() {
						data.Badge(c, "OK", data.BadgeProps{Variant: data.BadgeSuccess})
						data.Badge(c, "WARN", data.BadgeProps{Variant: data.BadgeWarning})
						data.Badge(c, "ERR", data.BadgeProps{Variant: data.BadgeDanger})
					})
				})
			},
		},
		{
			ID:       "progress",
			Category: "DATA",
			Name:     "Progress & Scan",
			Pkg:      "ink/data",
			Summary:   "Solid theme-colored progress fill with a strictly vertical 1.5px Bayer 4×4 dithered scanning beam and optional precision ticks.",
			SummaryZH: "主题色实填 + 纯垂直 1.5px Bayer 4×4 有序抖动扫描光条，支持可选精密刻度尺。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "progress-usage", progressCode, func() {
					progVal = 0.66
					progLabel = "Indexing"
					progTone = data.ProgressAccent
					progHeight = 14
					progTicks = true
					progPct = true
					progScan = true
					progManual = false
					progPhase = 0.35
				}, func() {
					controlRow(c, t, "Label", func() {
						forms.Input(c, &progLabel, forms.InputProps{Placeholder: "Indexing"})
					})
					controlRow(c, t, "Value", func() {
						forms.Slider(c, "pr-val", &progVal, forms.SliderProps{Min: 0, Max: 1, ValueText: fmt.Sprintf("%.0f%%", progVal*100)})
					})
					controlRow(c, t, "Tone", func() {
						items := []choiceItem{}
						for _, tone := range []data.ProgressTone{data.ProgressAccent, data.ProgressInk, data.ProgressSuccess, data.ProgressWarning, data.ProgressDanger} {
							tt := tone
							items = append(items, choiceItem{progressToneLabel(tt), progTone == tt, func() { progTone = tt }})
						}
						choiceButtons(c, "pr-tone", items)
					})
					controlRow(c, t, "Height", func() {
						forms.Slider(c, "pr-h", &progHeight, forms.SliderProps{Min: 6, Max: 26, ValueText: snippetFloat(progHeight) + "px"})
					})
					controlSwitch(c, t, "ShowPercent", "pr-pct", &progPct)
					controlSwitch(c, t, "ShowTicks", "pr-tck", &progTicks)
					controlSwitch(c, t, "Scan", "pr-scn", &progScan)
					controlSwitch(c, t, "Manual ScanPhase", "pr-man", &progManual)
					if progManual {
						controlRow(c, t, "ScanPhase", func() {
							forms.Slider(c, "pr-ph", &progPhase, forms.SliderProps{Min: 0, Max: 1, ValueText: snippetFloat(progPhase)})
						})
					}
				}, func() {
					props := data.ProgressProps{
						Label:       progLabel,
						Height:      progHeight,
						Tone:        progTone,
						ShowPercent: progPct,
						ShowTicks:   progTicks,
						Scan:        progScan && !progManual,
					}
					if progManual {
						phase := progPhase
						props.ScanPhase = &phase
					}
					data.Progress(c, progVal, props).Width(420)
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "progress-matrix", `data.Progress(c, 0.35, data.ProgressProps{Label: "Accent", ShowPercent: true})
data.Progress(c, 0.68, data.ProgressProps{Label: "Scan", ShowPercent: true, Scan: true})
data.Progress(c, 0.85, data.ProgressProps{Label: "Success", Tone: data.ProgressSuccess, ShowPercent: true})
data.Progress(c, 0.55, data.ProgressProps{Label: "Danger", Tone: data.ProgressDanger, ShowPercent: true})`, 2, []matrixCell{
					{"Accent", func() {
						data.Progress(c, 0.35, data.ProgressProps{Label: "Accent", ShowPercent: true})
					}},
					{"Scan", func() {
						data.Progress(c, 0.68, data.ProgressProps{Label: "Scan", ShowPercent: true, Scan: true})
					}},
					{"Success", func() {
						data.Progress(c, 0.85, data.ProgressProps{Label: "Success", Tone: data.ProgressSuccess, ShowPercent: true})
					}},
					{"Danger", func() {
						data.Progress(c, 0.55, data.ProgressProps{Label: "Danger", Tone: data.ProgressDanger, ShowPercent: true})
					}},
				})

				host.exampleCard(c, t, "progress-ticks", tr(c, "PROGRESS · Halftone scan + ticks", "PROGRESS · 半调扫描 + 刻度"), `data.Progress(c, 0.68, data.ProgressProps{
	Label:       "Indexing",
	ShowPercent: true,
	ShowTicks:   true,
	Scan:        true,
})`, func() {
					data.Progress(c, 0.68, data.ProgressProps{Label: "Indexing", ShowPercent: true, ShowTicks: true, Scan: true}).Width(420)
				})
			},
		},
		{
			ID:       "banner",
			Category: "DATA",
			Name:     "DisplayBanner",
			Pkg:      "ink/data",
			Summary:   "Borderless, shadowless fused halftone print plate with optical rim text; only the trailing action chip is interactive.",
			SummaryZH: "无边框无投影的融合网点装饰板，带光学轮廓文字防淹没；仅右侧操作芯片可交互。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "banner-usage", bannerCode, func() {
					bannerTitle = "MYGO-INK"
					bannerSubtitle = "DECORATIVE PRINT PLATE · CLICK RIGHT ACTION"
					bannerAction = "ENTER →"
					bannerHeight = 84
					bannerAngle = 10
					bannerClicks = 0
				}, func() {
					controlRow(c, t, "Title", func() {
						forms.Input(c, &bannerTitle, forms.InputProps{Placeholder: "MYGO-INK"})
					})
					controlRow(c, t, "Subtitle", func() {
						forms.Input(c, &bannerSubtitle, forms.InputProps{Placeholder: "Subtitle"})
					})
					controlRow(c, t, "Action", func() {
						forms.Input(c, &bannerAction, forms.InputProps{Placeholder: "ENTER →"})
					})
					controlRow(c, t, "Height", func() {
						forms.Slider(c, "bn-h", &bannerHeight, forms.SliderProps{Min: 56, Max: 140, ValueText: snippetFloat(bannerHeight) + "px"})
					})
					controlRow(c, t, "AngleDeg", func() {
						forms.Slider(c, "bn-ang", &bannerAngle, forms.SliderProps{Min: 1, Max: 45, ValueText: snippetFloat(bannerAngle) + "°"})
					})
				}, func() {
					data.DisplayBanner(c, bannerTitle, data.DisplayBannerProps{
						Subtitle: fmt.Sprintf("%s · CLICKED %d", bannerSubtitle, bannerClicks),
						Action:   bannerAction,
						OnAction: func() { bannerClicks++ },
						Height:   bannerHeight,
						AngleDeg: bannerAngle,
					})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "banner-matrix", `data.DisplayBanner(c, "MYGO-INK", data.DisplayBannerProps{
	Subtitle: "DECORATIVE PRINT PLATE",
	Action:   "ENTER →",
	OnAction: func() { clicks++ },
})`, 2, []matrixCell{
					{"Default · 84px / 10°", func() {
						data.DisplayBanner(c, "MYGO-INK", data.DisplayBannerProps{Subtitle: "DECORATIVE PRINT PLATE", Action: "ENTER →", OnAction: func() {}})
					}},
					{"Compact · 64px / 20°", func() {
						data.DisplayBanner(c, "SPECIMEN", data.DisplayBannerProps{Subtitle: "FUSED INNER EDGE", Action: "OPEN →", OnAction: func() {}, Height: 64, AngleDeg: 20})
					}},
				})

				host.exampleCard(c, t, "banner-plate", tr(c, "DISPLAYBANNER · Print plate preset", "DISPLAYBANNER · 宣传板预设"), `data.DisplayBanner(c, "MYGO-INK", data.DisplayBannerProps{
	Subtitle: "DECORATIVE PRINT PLATE",
	Action:   "ENTER →",
	OnAction: func() { clicks++ },
})`, func() {
					data.DisplayBanner(c, "MYGO-INK", data.DisplayBannerProps{Subtitle: "DECORATIVE PRINT PLATE", Action: "ENTER →", OnAction: func() {}})
				})
			},
		},
		{
			ID:       "divider",
			Category: "DATA",
			Name:     "Divider",
			Pkg:      "ink/data",
			Summary:   "Editorial solid, dashed, and perforated ticket dividers with optional centered index text.",
			SummaryZH: "页内文档类实线、虚线与纸票打孔分割线，支持居中索引文字。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "divider-usage", func() string {
					fields := []string{}
					if divStyle != data.DividerSolid {
						fields = append(fields, snippetField("Style", dividerStyleName(divStyle)))
					}
					if divLabel != "" {
						fields = append(fields, snippetField("Label", snippetQuote(divLabel)))
					}
					return snippetCall("data.Divider(c", "data.DividerProps", fields...)
				}, func() {
					divStyle = data.DividerSolid
					divLabel = ""
				}, func() {
					controlRow(c, t, "Style", func() {
						choiceButtons(c, "div-style", []choiceItem{
							{"Solid", divStyle == data.DividerSolid, func() { divStyle = data.DividerSolid }},
							{"Dashed", divStyle == data.DividerDashed, func() { divStyle = data.DividerDashed }},
							{"Perforated", divStyle == data.DividerPerforated, func() { divStyle = data.DividerPerforated }},
						})
					})
					controlRow(c, t, "Label", func() {
						forms.Input(c, &divLabel, forms.InputProps{Placeholder: "SECTION 01"})
					})
				}, func() {
					data.Divider(c, data.DividerProps{Style: divStyle, Label: divLabel})
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "divider-matrix", `data.Divider(c)
data.Divider(c, data.DividerProps{Style: data.DividerDashed})
data.Divider(c, data.DividerProps{Style: data.DividerPerforated})
data.Divider(c, data.DividerProps{Label: "SECTION 01"})`, 1, []matrixCell{
					{"Solid", func() { data.Divider(c) }},
					{"Dashed", func() { data.Divider(c, data.DividerProps{Style: data.DividerDashed}) }},
					{"Perforated", func() { data.Divider(c, data.DividerProps{Style: data.DividerPerforated}) }},
					{"Labeled", func() { data.Divider(c, data.DividerProps{Label: "SECTION 01"}) }},
				})

				host.exampleCard(c, t, "divider-labeled", tr(c, "DIVIDER · Centered index", "DIVIDER · 居中索引"), `data.Divider(c, data.DividerProps{
	Style: data.DividerPerforated,
	Label: "SECTION 01",
})`, func() {
					data.Divider(c, data.DividerProps{Style: data.DividerPerforated, Label: "SECTION 01"})
				})
			},
		},
		{
			ID:       "accordion",
			Category: "DATA",
			Name:     "Accordion",
			Pkg:      "ink/data",
			Summary:   "Collapsible panel group built on ui.AccordionBase with 1.5px dividers and Lucide chevrons.",
			SummaryZH: "折叠面板组（基于原生 ui.AccordionBase），1.5px 边框分割与 Lucide 箭头切换。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				pal := t.Palette
				accItems := func(openA, openB *bool) []data.AccordionItem {
					return []data.AccordionItem{
						{Title: "Visual Principles · Flat Paper Stack", Open: openA, Body: func() {
							ui.Text(c, "Standard cards, buttons, and inputs carry zero shadow; only overlays cast downward IGN bloom shadows.").Font(t.Typography.Sans).FontSize(t.Typography.BodySize).TextColor(pal.TextMuted)
						}},
						{Title: "Component API · Props Struct", Open: openB, Body: func() {
							ui.Text(c, "Every component accepts optional trailing props ...XxxProps and returns native ui.Element.").Font(t.Typography.Sans).FontSize(t.Typography.BodySize).TextColor(pal.TextMuted)
						}},
					}
				}
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "accordion-usage", func() string {
					fields := []string{}
					if accBorderless {
						fields = append(fields, "Borderless: true")
					}
					line := "openA, openB := true, false\nitems := []data.AccordionItem{\n\t{Title: \"Visual Principles\", Open: &openA, Body: bodyA},\n\t{Title: \"Component API\", Open: &openB, Body: bodyB},\n}\n"
					return line + snippetCall("data.Accordion(c, items", "data.AccordionProps", fields...)
				}, func() {
					accOpenA = true
					accOpenB = false
					accBorderless = false
				}, func() {
					controlSwitch(c, t, "Borderless", "acc-nb", &accBorderless)
					controlSwitch(c, t, "Item 1 Open", "acc-a", &accOpenA)
					controlSwitch(c, t, "Item 2 Open", "acc-b", &accOpenB)
				}, func() {
					data.Accordion(c, accItems(&accOpenA, &accOpenB), data.AccordionProps{Borderless: accBorderless}).Width(520)
				})

				sectionTitle(c, t, "Examples")
				host.matrixCard(c, t, "accordion-matrix", `data.Accordion(c, items)
data.Accordion(c, items, data.AccordionProps{Borderless: true})`, 2, []matrixCell{
					{"Bordered", func() {
						a, b := true, false
						data.Accordion(c, accItems(&a, &b)).FillWidth()
					}},
					{"Borderless", func() {
						a, b := true, false
						data.Accordion(c, accItems(&a, &b), data.AccordionProps{Borderless: true}).FillWidth()
					}},
				})

				host.exampleCard(c, t, "accordion-borderless", tr(c, "ACCORDION · Borderless in card", "ACCORDION · 卡片内无边框"), `data.Accordion(c, items, data.AccordionProps{
	Borderless: true,
})`, func() {
					a, b := false, true
					data.Accordion(c, accItems(&a, &b), data.AccordionProps{Borderless: true}).Width(520)
				})
			},
		},
		{
			ID:       "avatar",
			Category: "DATA",
			Name:     "Avatar",
			Pkg:      "ink/data",
			Summary:   "Identity mark supporting Initials and DiceBear styles, square or circle shape, URL-cached async loading, and initials fallback.",
			SummaryZH: "身份头像：支持字母 Initials 与 DiceBear 多风格变体，矩形 / 圆形形状，本地示例预载与实时请求 DiceBear API 异步加载并按 URL 缓存，失败回退首字母。",
			Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
				sectionTitle(c, t, "Usage")
				host.usageCard(c, t, "avatar-usage", avatarCode, func() {
					avatarName = "Ada Lovelace"
					avatarSeed = "ada"
					avatarVariant = data.AvatarDiceBear
					avatarUseImage = false
					avatarDisabled = false
					avatarStyle = data.DefaultDiceBearStyle
					avatarShape = data.AvatarSquare
					avatarSize = 40
				}, func() {
					controlRow(c, t, "Name", func() {
						forms.Input(c, &avatarName, forms.InputProps{Placeholder: "Ada Lovelace"})
					})
					controlRow(c, t, "Seed", func() {
						forms.Input(c, &avatarSeed, forms.InputProps{Placeholder: "Defaults to Name"})
					})
					controlRow(c, t, "Variant", func() {
						choiceButtons(c, "av-variant", []choiceItem{
							{"Auto", avatarVariant == data.AvatarAuto && !avatarUseImage, func() { avatarUseImage = false; avatarVariant = data.AvatarAuto }},
							{"Initials", avatarVariant == data.AvatarInitials, func() { avatarUseImage = false; avatarVariant = data.AvatarInitials }},
							{"DiceBear", avatarVariant == data.AvatarDiceBear, func() { avatarUseImage = false; avatarVariant = data.AvatarDiceBear }},
							{"Image", avatarUseImage, func() { avatarUseImage = true; avatarVariant = data.AvatarAuto }},
						})
					})
					if avatarVariant != data.AvatarInitials && !avatarUseImage {
						controlRow(c, t, "DiceBearStyle", func() {
							items := []choiceItem{}
							for _, style := range data.DiceBearStyles() {
								st := style
								label := strings.ToUpper(st[:1]) + st[1:]
								items = append(items, choiceItem{
									Label:   label,
									Active:  avatarStyle == st,
									OnClick: func() { avatarStyle = st },
								})
							}
							choiceButtons(c, "av-style", items)
						})
					}
					controlRow(c, t, "Shape", func() {
						choiceButtons(c, "av-shape", []choiceItem{
							{"Square", avatarShape == data.AvatarSquare, func() { avatarShape = data.AvatarSquare }},
							{"Circle", avatarShape == data.AvatarCircle, func() { avatarShape = data.AvatarCircle }},
						})
					})
					controlRow(c, t, "Size", func() {
						forms.Slider(c, "av-size", &avatarSize, forms.SliderProps{Min: 24, Max: 72, ValueText: fmt.Sprintf("%dpx", int(avatarSize+0.5))})
					})
					controlSwitch(c, t, "Disabled", "av-dis", &avatarDisabled)
				}, func() {
					props := data.AvatarProps{
						Variant:       avatarVariant,
						Shape:         avatarShape,
						Seed:          avatarSeed,
						DiceBearStyle: avatarStyle,
						Disabled:      avatarDisabled,
						Size:          int(avatarSize + 0.5),
					}
					if avatarUseImage {
						props.Image = getSamplePortraitBitmap()
					}
					data.Avatar(c, avatarName, props)
				})

				sectionTitle(c, t, "Examples")
				seedAvatar := func(name, style, seed string, shape data.AvatarShape, size int) {
					data.Avatar(c, name, data.AvatarProps{
						Variant:       data.AvatarDiceBear,
						Shape:         shape,
						Seed:          seed,
						DiceBearStyle: style,
						Size:          size,
					})
				}
				host.matrixCard(c, t, "avatar-matrix", `data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarInitials, Size: 40})
data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarInitials, Shape: data.AvatarCircle, Size: 40})
data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarDiceBear, DiceBearStyle: "lorelei", Seed: "ada", Size: 40})
data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarDiceBear, DiceBearStyle: "bottts", Seed: "ada", Shape: data.AvatarCircle, Size: 40})
data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarInitials, Disabled: true, Size: 40})
data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarAuto, Image: portrait, Size: 40})
data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarAuto, Image: portrait, Shape: data.AvatarCircle, Size: 40})
// Falls back to initials on first frame or load failure
data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarDiceBear, Seed: "unavailable", Size: 40})`, 4, []matrixCell{
					{tr(c, "Initials · Square", "Initials · 字母"), func() {
						data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarInitials, Size: 40})
					}},
					{tr(c, "Initials · Circle", "Initials · 圆形"), func() {
						data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarInitials, Shape: data.AvatarCircle, Size: 40})
					}},
					{tr(c, "Lorelei · Square", "Lorelei · 矩形"), func() { seedAvatar("Ada Lovelace", "lorelei", "ada", data.AvatarSquare, 40) }},
					{tr(c, "Bottts · Circle", "Bottts · 圆形"), func() { seedAvatar("Ada Lovelace", "bottts", "ada", data.AvatarCircle, 40) }},
					{tr(c, "Disabled", "禁用"), func() {
						data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarInitials, Disabled: true, Size: 40})
					}},
					{tr(c, "Image · Square", "Image · 矩形"), func() {
						data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarAuto, Image: getSamplePortraitBitmap(), Size: 40})
					}},
					{tr(c, "Image · Circle", "Image · 圆形"), func() {
						data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarAuto, Image: getSamplePortraitBitmap(), Shape: data.AvatarCircle, Size: 40})
					}},
					{tr(c, "Fallback · First frame / error", "Fallback · 首帧 / 失败"), func() {
						data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarDiceBear, Seed: "unavailable", DiceBearBaseURL: "http://127.0.0.1:1", Size: 40})
					}},
				})

				host.exampleCard(c, t, "avatar-styles", tr(c, "AVATAR · Styles & shapes", "AVATAR · 多风格与形状"), `for i, style := range data.DiceBearStyles() {
	shape := data.AvatarSquare
	if i%2 == 1 {
		shape = data.AvatarCircle
	}
	data.Avatar(c, "Ada Lovelace", data.AvatarProps{
		Variant:       data.AvatarDiceBear,
		DiceBearStyle: style,
		Seed:          "ada",
		Shape:         shape,
		Size:          48,
	})
}`, func() {
					ui.Row(c).Gap(t.Space(3)).Wrap().AlignItems(ui.Center).Children(func() {
						for i, style := range data.DiceBearStyles() {
							shape := data.AvatarSquare
							if i%2 == 1 {
								shape = data.AvatarCircle
							}
							seedAvatar("Ada Lovelace", style, "ada", shape, 48)
						}
					})
				})

				host.exampleCard(c, t, "avatar-sizes", tr(c, "AVATAR · Sizes", "AVATAR · 多尺寸"), `data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarDiceBear, Seed: "ada", Size: 24})
data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarDiceBear, Seed: "ada", Size: 32})
data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarDiceBear, Seed: "ada", Size: 40})
data.Avatar(c, "Ada Lovelace", data.AvatarProps{Variant: data.AvatarDiceBear, Seed: "ada", Size: 56})`, func() {
					ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
						for _, size := range []int{24, 32, 40, 56} {
							seedAvatar("Ada Lovelace", data.DefaultDiceBearStyle, "ada", data.AvatarSquare, size)
						}
					})
				})
			},
		},
		tagGroupStory(),
		listboxStory(),
	}, append(emptyStateStories(), tableStory())...)
}

func textColorForCard(v data.CardVariant, pal theme.Palette) ui.Color {
	if v == data.CardAccent {
		return pal.AccentText
	}
	return pal.Text
}

func mutedForCard(v data.CardVariant, pal theme.Palette) ui.Color {
	if v == data.CardAccent {
		return pal.AccentText.Mix(pal.Accent, 0.25)
	}
	return pal.TextMuted
}
