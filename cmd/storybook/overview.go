package main

import (
	"fmt"
	"sort"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/feedback"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/navigation"
	"github.com/iamyoki/mygo-ink-ui/ink/overlay"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"

	"github.com/egoist/mygo/ui"
)

const overviewInstallCmd = "go get github.com/iamyoki/mygo-ink-ui"

type pkgSummary struct {
	Category string
	Pkg      string
	Count    int
	FirstIdx int
	Samples  []string
}

func packageSummaries(stories []storyModule) []pkgSummary {
	var out []pkgSummary
	index := map[string]int{}
	for i, st := range stories {
		pos, ok := index[st.Pkg]
		if !ok {
			pos = len(out)
			index[st.Pkg] = pos
			out = append(out, pkgSummary{
				Category: st.Category,
				Pkg:      st.Pkg,
				FirstIdx: i,
			})
		}
		out[pos].Count++
		if len(out[pos].Samples) < 4 {
			out[pos].Samples = append(out[pos].Samples, st.Name)
		}
	}
	return out
}

func (a *storybookApp) overviewView(c *ui.Context, t theme.Tokens) {
	ui.Column(c).FillWidth().Gap(t.Space(7)).Children(func() {
		a.overviewHero(c, t)

		data.Divider(c, data.DividerProps{
			Style:  data.DividerDashed,
			Label:  tr(c, "LIVE SHOWCASE", "交互预览"),
			Tokens: &t,
		})

		a.overviewBento(c, t)

		a.overviewPackageIndex(c, t)

		data.Divider(c, data.DividerProps{
			Label:  fmt.Sprintf("MYGO-INK %s · GITHUB.COM/IAMYOKI/MYGO-INK-UI", storybookVersion()),
			Tokens: &t,
		})
	})
}

func (a *storybookApp) overviewHero(c *ui.Context, t theme.Tokens) {
	pal := t.Palette

	ui.Column(c).FillWidth().Gap(t.Space(4)).Children(func() {
		ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center).Wrap().Children(func() {
			data.Badge(c, storybookVersion(), data.BadgeProps{Variant: data.BadgeInverse, Tokens: &t})
			data.Badge(c, "PURE GO", data.BadgeProps{Tokens: &t})
			data.Badge(c, "0px DIE-CUT", data.BadgeProps{Tokens: &t})
			data.Badge(c, tr(c, "LIGHT & DARK", "亮暗双模式"), data.BadgeProps{Tokens: &t})
			data.Badge(c, tr(c, "PROOFED", "校样"), data.BadgeProps{Variant: data.BadgeStamp, Tokens: &t})
		})

		ui.Column(c).FillWidth().Gap(t.Space(2.5)).Selectable().Children(func() {
			ui.Text(c, tr(c,
				"Sharp Print Brutalism × Restrained E-Ink for Go.",
				"面向 Go 原生桌面的锐利印刷粗野主义 × 克制墨水屏组件库。",
			)).
				Font(t.Typography.Serif).
				FontSize(t.Typography.DisplaySize).
				Bold().
				LineHeight(1.25).
				LetterSpacing(-0.3).
				TextColor(pal.Text)

			ui.Text(c, fmt.Sprintf(tr(c,
				"%d documented UI modules built directly on MyGo Native UI — strictly 0px corners, dual-polarity paper tokens, 1.5px halftone VFX shaders, and zero embedded i18n lock-in.",
				"基于 MyGo Native UI 构建的 %d 个组件模块——严格 0px 直角裁切、双极性纸张 Token、1.5px 半色调着色器原语，零内置多语言耦合。",
			), len(a.stories))).
				Font(t.Typography.Sans).
				FontSize(t.Typography.BodySize).
				LineHeight(1.6).
				TextColor(pal.TextMuted)
		})

		// Copyable go get install bar composed from CardSunken.
		bar := data.Card(c.Key("ov-install-bar"), func() {
			row := ui.Row(c).
				FillWidth().
				Padding(t.Space(2), t.Space(2.5), t.Space(2), t.Space(3.5)).
				Gap(t.Space(3)).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween)

			cf := ui.Local(row, "copy-feedback", func() copyFeedback { return copyFeedback{} })
			copied := cf.active(c, overviewInstallCmd)

			row.Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).Gap(t.Space(2)).AlignItems(ui.Center).Selectable().Children(func() {
					ui.Text(c, "$").
						Font(t.Typography.Mono).
						FontSize(t.Typography.BodySize).
						FontWeight(600).
						TextColor(pal.Accent)
					ui.Text(c, overviewInstallCmd).
						Font(t.Typography.Mono).
						FontSize(t.Typography.BodySize).
						TextColor(pal.Text).
						SingleLine()
				})

				lbl := tr(c, "Copy", "复制")
				ic := lucide.Copy()
				if copied {
					lbl = tr(c, "Copied", "已复制")
					ic = lucide.Check()
				}
				if actions.Button(c.Key("ov-install-copy"), lbl, actions.ButtonProps{
					Variant: actions.Ghost,
					Compact: true,
					Active:  copied,
					Icon:    ic,
					Label:   tr(c, "Copy install command", "复制安装命令"),
					Tokens:  &t,
				}).Clicked() {
					cf.write(c, overviewInstallCmd, overviewInstallCmd)
				}
			})
		}, data.CardProps{
			Variant: data.CardSunken,
			Padding: data.Float(0),
			Gap:     data.Float(0),
			Tokens:  &t,
		})
		bar.MaxWidth(620)

		// Quick navigation CTAs.
		ui.Row(c).FillWidth().Gap(t.Space(3)).AlignItems(ui.Center).Wrap().Children(func() {
			if actions.Button(c.Key("ov-cta-components"), tr(c, "Browse components", "浏览组件"), actions.ButtonProps{
				Variant: actions.Primary,
				Icon:    lucide.ArrowRight(),
				Tokens:  &t,
			}).Clicked() {
				a.openStoryByIndex(0)
			}
			if actions.Button(c.Key("ov-cta-ds"), tr(c, "View Design System", "查看设计系统"), actions.ButtonProps{
				Variant: actions.Secondary,
				Tokens:  &t,
			}).Clicked() {
				a.openDesignSystem()
			}
		})
	})
}

func (a *storybookApp) bentoJump(c *ui.Context, t theme.Tokens, key, shortLabel, a11yLabel, storyID string) {
	if actions.Button(c.Key("ov-jump-"+key), shortLabel, actions.ButtonProps{
		Variant: actions.Link,
		Compact: true,
		Icon:    lucide.ArrowRight(),
		Label:   a11yLabel,
		Tokens:  &t,
	}).Clicked() {
		a.openStoryByID(storyID)
	}
}

func (a *storybookApp) overviewBento(c *ui.Context, t theme.Tokens) {
	ui.Grid(c).
		FillWidth().
		Columns(2).
		Gap(t.Space(5)).
		Children(func() {
			a.bentoActionsCard(c, t)
			a.bentoFormsCard(c, t)
			a.bentoDataCard(c, t)
			a.bentoProgressCard(c, t)
			a.bentoOverlayCard(c, t)
			a.bentoVFXCard(c, t)
		})
}

func (a *storybookApp) bentoActionsCard(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	card := ui.Column(c.Key("ov-bento-actions")).FillWidth().FillHeight()
	mode := ui.Local(card, "mode", func() string { return "proof" })
	clicks := ui.Local(card, "clicks", func() int { return 0 })
	lastKey := ui.Local(card, "last", func() string { return "ready" })

	lastLabel := map[string]string{
		"ready":   tr(c, "Ready", "就绪"),
		"publish": tr(c, "Publish", "发布"),
		"save":    tr(c, "Save draft", "存草稿"),
		"discard": tr(c, "Discard", "丢弃"),
	}[*lastKey]

	card.Children(func() {
		data.Card(c, func() {
			ui.Text(c, tr(c,
				"Flat 0px print buttons, shared-outline ButtonGroup, and instant tactile press sink.",
				"扁平 0px 印刷按钮、共用外框 ButtonGroup 与零闪烁垂直按压。",
			)).
				Font(t.Typography.Sans).
				FontSize(t.Typography.CaptionSize).
				LineHeight(1.45).
				TextColor(pal.TextMuted)

			ui.Row(c).FillWidth().Gap(t.Space(2)).Wrap().AlignItems(ui.Center).Children(func() {
				if actions.Button(c.Key("ov-act-pri"), tr(c, "Publish", "发布"), actions.ButtonProps{
					Variant: actions.Primary,
					Compact: true,
					Tokens:  &t,
				}).Clicked() {
					*clicks++
					*lastKey = "publish"
				}
				if actions.Button(c.Key("ov-act-sec"), tr(c, "Save draft", "存草稿"), actions.ButtonProps{
					Variant: actions.Secondary,
					Compact: true,
					Tokens:  &t,
				}).Clicked() {
					*clicks++
					*lastKey = "save"
				}
				if actions.Button(c.Key("ov-act-dng"), tr(c, "Discard", "丢弃"), actions.ButtonProps{
					Variant: actions.Danger,
					Compact: true,
					Tokens:  &t,
				}).Clicked() {
					*clicks++
					*lastKey = "discard"
				}
			})

			ui.Row(c).FillWidth().Gap(t.Space(3)).AlignItems(ui.Center).Justify(ui.SpaceBetween).Wrap().Children(func() {
				actions.ButtonGroup(c.Key("ov-act-grp"), []actions.ButtonGroupItem{
					{ID: "draft", Label: tr(c, "Draft", "草稿"), Active: *mode == "draft", OnClick: func() { *mode = "draft" }},
					{ID: "proof", Label: tr(c, "Proof", "校样"), Active: *mode == "proof", OnClick: func() { *mode = "proof" }},
					{ID: "print", Label: tr(c, "Print", "印刷"), Active: *mode == "print", OnClick: func() { *mode = "print" }},
				}, actions.ButtonGroupProps{Compact: true, Tokens: &t})

				data.Badge(c, fmt.Sprintf("%s · %d", lastLabel, *clicks), data.BadgeProps{Tokens: &t})
			})
		}, data.CardProps{
			Variant:    data.CardFlat,
			IndexLabel: "01 · ACTIONS",
			HeaderRight: func() {
				a.bentoJump(c, t, "button", "Button", "Open Button", "button")
			},
			Gap:    data.Float(t.Space(3.5)),
			Tokens: &t,
		}).FillHeight()
	})
}

func (a *storybookApp) bentoFormsCard(c *ui.Context, t theme.Tokens) {
	card := ui.Column(c.Key("ov-bento-forms")).FillWidth().FillHeight()
	accent := ui.Local(card, "accent", func() string { return "cobalt" })
	tnum := ui.Local(card, "tnum", func() bool { return true })
	opacity := ui.Local(card, "opacity", func() float32 { return 0.72 })

	opts := []forms.SelectOption{
		{Value: "cobalt", Label: "Cobalt Blue"},
		{Value: "coral", Label: "Coral Stamp"},
		{Value: "pine", Label: "Pine Green"},
		{Value: "ochre", Label: "Ochre Ink"},
		{Value: "crimson", Label: "Crimson Red"},
	}

	card.Children(func() {
		data.Card(c, func() {
			forms.Combobox(c.Key("ov-form-cb"), "ov-ink", accent, opts, forms.ComboboxProps{
				Label:       tr(c, "Spot ink", "专色油墨"),
				Placeholder: tr(c, "Filter ink...", "搜索油墨..."),
				Tokens:      &t,
			})

			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				forms.Switch(c.Key("ov-form-tnum"), tr(c, "Tabular numerals", "等宽数字"), tnum, forms.CheckProps{Tokens: &t})
				data.Badge(c, *accent, data.BadgeProps{Variant: data.BadgeInverse, Tokens: &t})
			})

			forms.Slider(c.Key("ov-form-slider"), "ov-ink-density", opacity, forms.SliderProps{
				Label:     tr(c, "INK", "墨量"),
				Min:       0.1,
				Max:       1.0,
				ValueText: fmt.Sprintf("%d%%", int(*opacity*100)),
				Tokens:    &t,
			})
		}, data.CardProps{
			Variant:    data.CardFlat,
			IndexLabel: "02 · FORMS",
			HeaderRight: func() {
				a.bentoJump(c, t, "combobox", "Combobox", "Open Combobox", "combobox")
			},
			Gap:    data.Float(t.Space(3)),
			Tokens: &t,
		}).FillHeight()
	})
}

type ovTableRow struct {
	Key    string
	Pkg    string
	Status string
	Count  int
}

func (a *storybookApp) bentoDataCard(c *ui.Context, t theme.Tokens) {
	card := ui.Column(c.Key("ov-bento-data")).FillWidth().FillHeight()
	selectedKey := ui.Local(card, "selected-key", func() string { return "vfx" })
	sortState := ui.Local(card, "sort", func() data.TableSort { return data.TableSort{} })
	tags := ui.Local(card, "tags", func() []string { return []string{"0px", "e-ink", "pure-go"} })

	counts := map[string]int{}
	for _, s := range packageSummaries(a.stories) {
		counts[s.Pkg] = s.Count
	}
	rows := []ovTableRow{
		{Key: "actions", Pkg: "ink/actions", Status: "Stable", Count: counts["ink/actions"]},
		{Key: "forms", Pkg: "ink/forms", Status: "Stable", Count: counts["ink/forms"]},
		{Key: "vfx", Pkg: "ink/vfx", Status: "Shader", Count: counts["ink/vfx"]},
	}
	if sortState.Column == "Pkg" {
		sort.SliceStable(rows, func(i, j int) bool {
			if sortState.Descending {
				return rows[i].Pkg > rows[j].Pkg
			}
			return rows[i].Pkg < rows[j].Pkg
		})
	} else if sortState.Column == "Items" {
		sort.SliceStable(rows, func(i, j int) bool {
			if sortState.Descending {
				return rows[i].Count > rows[j].Count
			}
			return rows[i].Count < rows[j].Count
		})
	}

	cols := []data.TableColumn{
		{Title: "Pkg", Width: 120, Sortable: true},
		{Title: "Status", Width: 82},
		{Title: "Items", Width: 64, Sortable: true, Numeric: true, Align: ui.End},
	}

	card.Children(func() {
		data.Card(c, func() {
			ui.Row(c).FillWidth().Gap(t.Space(2.5)).AlignItems(ui.Center).Wrap().Children(func() {
				data.Avatar(c, "Ink UI", data.AvatarProps{Size: 32, Tokens: &t})
				data.Badge(c, "READY", data.BadgeProps{Variant: data.BadgeSuccess, Tokens: &t})
				if len(*tags) > 0 {
					ui.Box(c).Grow(1).MinWidth(0).Children(func() {
						data.TagGroup(c, "ov-tags", tags, data.TagGroupProps{
							Label:  "Overview tags",
							Tokens: &t,
						})
					})
				} else if actions.Button(c.Key("ov-tags-reset"), tr(c, "Restore tags", "恢复标签"), actions.ButtonProps{
					Variant: actions.Link,
					Compact: true,
					Tokens:  &t,
				}).Clicked() {
					*tags = []string{"0px", "e-ink", "pure-go"}
				}
			})

			data.Table(c, "ov-table", cols, len(rows), func(row, col int) {
				r := rows[row]
				switch col {
				case 0:
					ui.Text(c, r.Pkg).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).TextColor(t.Palette.Text)
				case 1:
					ui.Text(c, r.Status).Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).TextColor(t.Palette.TextMuted)
				case 2:
					ui.Text(c, fmt.Sprintf("%d", r.Count)).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).FontFeatures("tnum").TextColor(t.Palette.Text)
				}
			}, data.TableProps{
				Label:       "Package preview",
				Sort:        sortState,
				SelectedKey: selectedKey,
				RowKey:      func(i int) string { return rows[i].Key },
				RowHeight:   28,
				Height:      116,
				Tokens:      &t,
			})
		}, data.CardProps{
			Variant:    data.CardFlat,
			IndexLabel: "03 · DATA",
			HeaderRight: func() {
				a.bentoJump(c, t, "table", "Table", "Open Table", "table")
			},
			Gap:    data.Float(t.Space(3)),
			Tokens: &t,
		}).FillHeight()
	})
}

func (a *storybookApp) bentoProgressCard(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	card := ui.Column(c.Key("ov-bento-progress")).FillWidth().FillHeight()
	stage := ui.Local(card, "stage", func() int { return 1 })

	stages := []struct {
		Label string
		Value float32
		Tone  data.ProgressTone
		Note  string
		Scan  bool
	}{
		{Label: tr(c, "Queued", "排队"), Value: 0.24, Tone: data.ProgressInk, Note: tr(c, "Waiting for print plate", "等待印版就绪"), Scan: false},
		{Label: tr(c, "Printing", "印刷中"), Value: 0.68, Tone: data.ProgressAccent, Note: tr(c, "Vertical Bayer scan beam active", "垂直 Bayer 扫描光束运行中"), Scan: true},
		{Label: tr(c, "Proofed", "已校样"), Value: 1.0, Tone: data.ProgressSuccess, Note: tr(c, "Plate passed contrast check", "已完成对比度校样"), Scan: false},
	}
	cur := stages[*stage]

	card.Children(func() {
		data.Card(c, func() {
			ui.Text(c, tr(c,
				"Segmented tabs drive a solid-color bar with a purely vertical 1.5px Bayer dithered scan beam.",
				"Segmented 分段切换驱动纯色进度条与 1.5px 垂直 Bayer 抖动扫描光束。",
			)).
				Font(t.Typography.Sans).
				FontSize(t.Typography.CaptionSize).
				LineHeight(1.45).
				TextColor(pal.TextMuted)

			navigation.Segmented(c.Key("ov-prog-seg"), stage, []string{
				stages[0].Label,
				stages[1].Label,
				stages[2].Label,
			}, navigation.SegmentedProps{Tokens: &t})

			data.Progress(c, cur.Value, data.ProgressProps{
				Label:       tr(c, "Print pass", "印刷进度"),
				ShowPercent: true,
				ShowTicks:   true,
				Height:      14,
				Tone:        cur.Tone,
				Scan:        cur.Scan,
				Tokens:      &t,
			})

			ui.Row(c).FillWidth().Gap(t.Space(2.5)).AlignItems(ui.Center).Children(func() {
				motion := feedback.SpinnerStatic
				if cur.Scan {
					motion = feedback.SpinnerAnimate
				}
				feedback.Spinner(c, feedback.SpinnerProps{
					Size:   feedback.SpinnerCompact,
					Style:  feedback.SpinnerTicks,
					Motion: motion,
					Label:  cur.Note,
					Tokens: &t,
				})
			})
		}, data.CardProps{
			Variant:    data.CardFlat,
			IndexLabel: "04 · NAVIGATION & PROGRESS",
			HeaderRight: func() {
				a.bentoJump(c, t, "progress", "Progress", "Open Progress", "progress")
			},
			Gap:    data.Float(t.Space(3.5)),
			Tokens: &t,
		}).FillHeight()
	})
}

func (a *storybookApp) bentoOverlayCard(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	card := ui.Column(c.Key("ov-bento-overlay")).FillWidth().FillHeight()
	popOpen := ui.Local(card, "pop-open", func() bool { return false })
	alertOpen := ui.Local(card, "alert-open", func() bool { return true })

	card.Children(func() {
		data.Card(c, func() {
			ui.Row(c).FillWidth().Gap(t.Space(3)).AlignItems(ui.Center).Wrap().Children(func() {
				trigger := actions.Button(c.Key("ov-pop-trigger"), tr(c, "Inspect elevation", "预览浮层投影"), actions.ButtonProps{
					Variant: actions.Secondary,
					Compact: true,
					Active:  *popOpen,
					Tokens:  &t,
				}).Margin(0, 0, 8, 0)
				if trigger.Clicked() {
					*popOpen = !*popOpen
				}
				overlay.Popover(c.Key("ov-pop"), trigger, popOpen, func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, "Floating Surface").
							Font(t.Typography.Sans).
							FontSize(t.Typography.BodySize).
							FontWeight(600).
							TextColor(pal.Text)
						data.Badge(c, "SM", data.BadgeProps{Variant: data.BadgeInverse, Tokens: &t})
					})
					ui.Text(c, tr(c,
						"Single-pass downward IGN bloom shadow (dx=0, y+3, spr 7).",
						"单次绘制垂直向下 IGN 渐隐投影（dx=0, y+3, spr 7）。",
					)).
						Font(t.Typography.Sans).
						FontSize(t.Typography.CaptionSize).
						LineHeight(1.45).
						TextColor(pal.TextMuted)
					if actions.Button(c.Key("ov-pop-close"), tr(c, "Close popover", "关闭浮层"), actions.ButtonProps{
						Variant: actions.Ghost,
						Compact: true,
						Tokens:  &t,
					}).Clicked() {
						*popOpen = false
					}
				}, overlay.PopoverProps{Width: 248, Tokens: &t})

				overlay.TooltipCard(c, "ElevationSM · y+3", overlay.TooltipCardProps{Tokens: &t})
			})

			if *alertOpen {
				feedback.Alert(c, tr(c,
					"Standard cards stay strictly flat; only floating overlays cast shadows.",
					"标准卡片保持完全扁平，仅悬浮浮层携带投影。",
				), feedback.AlertProps{
					Title:       tr(c, "Overlay-only elevation", "仅浮层投影原则"),
					Tone:        feedback.ToneInfo,
					Dismissible: true,
					OnDismiss:   func() { *alertOpen = false },
					Tokens:      &t,
				})
			} else {
				if actions.Button(c.Key("ov-alert-restore"), tr(c, "Restore alert", "恢复提示"), actions.ButtonProps{
					Variant: actions.Ghost,
					Compact: true,
					Icon:    lucide.RefreshCcw(),
					Tokens:  &t,
				}).Clicked() {
					*alertOpen = true
				}
			}
		}, data.CardProps{
			Variant:    data.CardFlat,
			IndexLabel: "05 · OVERLAY & FEEDBACK",
			HeaderRight: func() {
				a.bentoJump(c, t, "popover", "Popover", "Open Popover", "popover")
			},
			Gap:    data.Float(t.Space(3.5)),
			Tokens: &t,
		}).FillHeight()
	})
}

func (a *storybookApp) bentoVFXCard(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	card := ui.Column(c.Key("ov-bento-vfx")).FillWidth().FillHeight()
	mode := ui.Local(card, "mode", func() int { return 0 })
	density := ui.Local(card, "density", func() float32 { return 0.42 })

	card.Children(func() {
		data.Card(c, func() {
			navigation.Segmented(c.Key("ov-vfx-seg"), mode, []string{
				"Halftone",
				"Bayer",
				"DotField",
			}, navigation.SegmentedProps{Tokens: &t})

			preview := ui.Box(c.Key("ov-vfx-canvas")).
				FillWidth().
				Height(88).
				Border(t.Metrics.BorderDefault, pal.Border).
				Background(pal.SurfaceSunken)
			chrome.ApplyDarkInnerRim(preview, t, t.Metrics.BorderDefault)

			preview.Children(func() {
				switch *mode {
				case 0:
					vfx.Texture(c, nil, vfx.TextureProps{
						Variant:      vfx.TextureHalftone,
						Color:        pal.Accent,
						Spacing:      3.2,
						Density:      *density,
						HalftoneMode: vfx.HalftoneFadeRight,
						Background:   pal.SurfaceSunken,
					}).Fill()
				case 1:
					vfx.Gradient(c, nil, vfx.GradientProps{
						Mode:     vfx.GradientLinearDiagonal,
						Effect:   vfx.StylizeBayer,
						ColorA:   pal.SurfaceSunken,
						ColorB:   pal.Accent,
						CellSize: vfx.DefaultCellSize,
						Levels:   5,
					}).Fill()
				default:
					vfx.Texture(c, nil, vfx.TextureProps{
						Variant:    vfx.TextureDotField,
						Color:      pal.Text,
						CellSize:   vfx.DefaultCellSize,
						Density:    *density,
						Seed:       19,
						Background: pal.SurfaceSunken,
					}).Fill()
				}
			})

			forms.Slider(c.Key("ov-vfx-density"), "ov-vfx-dens", density, forms.SliderProps{
				Label:     tr(c, "DENSITY", "密度"),
				Min:       0.12,
				Max:       0.88,
				ValueText: fmt.Sprintf("%d%%", int(*density*100)),
				Tokens:    &t,
			})
		}, data.CardProps{
			Variant:    data.CardFlat,
			IndexLabel: "06 · VFX SHADERS",
			HeaderRight: func() {
				a.bentoJump(c, t, "vfx-texture", "Texture", "Open Texture", "vfx-texture")
			},
			Gap:    data.Float(t.Space(3)),
			Tokens: &t,
		}).FillHeight()
	})
}

func (a *storybookApp) overviewPackageIndex(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	summaries := packageSummaries(a.stories)

	ui.Column(c).FillWidth().Gap(t.Space(3)).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.End).Justify(ui.SpaceBetween).Wrap().Gap(t.Space(2)).Children(func() {
			ui.Text(c, tr(c, "Package Index", "包索引")).
				Font(t.Typography.Serif).
				FontSize(t.Typography.TitleSize).
				Bold().
				TextColor(pal.Text)
			ui.Text(c, fmt.Sprintf(tr(c,
				"%d packages · %d story modules",
				"%d 个包 · %d 个组件模块",
			), len(summaries), len(a.stories))).
				Font(t.Typography.Mono).
				FontSize(t.Typography.CaptionSize).
				FontFeatures("tnum").
				TextColor(pal.TextMuted)
		})

		data.Card(c, func() {
			for i, s := range summaries {
				idx := i
				sum := s
				bg := pal.Surface
				if idx%2 == 1 {
					bg = pal.Background
				}
				sampleText := ""
				for j, name := range sum.Samples {
					if j > 0 {
						sampleText += ", "
					}
					sampleText += name
				}
				if sum.Count > len(sum.Samples) {
					sampleText += fmt.Sprintf(" +%d", sum.Count-len(sum.Samples))
				}

				row := ui.ButtonBase(c.Key("ov-pkg-"+sum.Pkg)).
					Role(ui.RoleButton).
					Label(tr(c, "Browse "+sum.Pkg, "浏览 "+sum.Pkg)).
					FillWidth().
					Padding(t.Space(3), t.Space(4)).
					Gap(t.Space(3)).
					AlignItems(ui.Center).
					Justify(ui.SpaceBetween).
					Cursor(ui.CursorPointer)
				hovered := row.Hovered()
				if row.Clicked() {
					a.openStoryByIndex(sum.FirstIdx)
				}
				row.Draw(func(p *ui.Painter, r ui.Rect) {
					fill := bg
					if hovered {
						fill = pal.SurfaceHover
					}
					p.Fill(r, fill, 0)
				})
				row.Children(func() {
					ui.Row(c).Width(148).AlignItems(ui.Center).Children(func() {
						ui.Text(c, sum.Pkg).
							Font(t.Typography.Mono).
							FontSize(t.Typography.BodySize).
							FontWeight(600).
							TextColor(pal.Accent).
							SingleLine()
					})

					ui.Row(c).Width(108).AlignItems(ui.Center).Children(func() {
						ui.Text(c, categoryLabel(c, sum.Category)).
							Font(t.Typography.Mono).
							FontSize(t.Typography.CaptionSize).
							LetterSpacing(0.6).
							TextColor(pal.TextMuted).
							SingleLine()
					})

					ui.Text(c, sampleText).
						Grow(1).
						MinWidth(0).
						Font(t.Typography.Sans).
						FontSize(t.Typography.CaptionSize).
						TextColor(pal.TextMuted).
						SingleLine()

					ui.Row(c).Gap(t.Space(2.5)).AlignItems(ui.Center).Children(func() {
						data.Badge(c, fmt.Sprintf("%d", sum.Count), data.BadgeProps{Tokens: &t})
						ui.Icon(c, lucide.ArrowRight()).Size(14, 14).TextColor(pal.TextMuted)
					})
				})
			}
		}, data.CardProps{
			Variant:    data.CardFlat,
			IndexLabel: tr(c, "PACKAGES", "包目录"),
			HeaderNote: fmt.Sprintf("%d TOTAL", len(a.stories)),
			Padding:    data.Float(0),
			Gap:        data.Float(0),
			Tokens:     &t,
		})
	})
}
