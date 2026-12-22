// Command storybook launches the interactive mygo-ink v2.0 Component Storybook.
// Uses a thin host shell and isolated per-category Story Modules.
//
//	go run ./cmd/storybook
package main

import (
	"log"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// storyModule is a self-contained catalog entry owning its metadata, isolated state,
// preview, controls, snippet, and optional overlay layer.
type storyModule struct {
	ID            string
	Category      string
	Name          string
	Pkg           string
	Summary       string
	Render        func(c *ui.Context, host *storybookApp, t theme.Tokens)
	RenderOverlay func(c *ui.Context, host *storybookApp, t theme.Tokens)
}

type storybookApp struct {
	active       int
	dark         bool
	grainOn      bool
	openControls map[string]bool
	openCode     map[string]bool
	code         codeBlockCache
	stories      []storyModule
}

func newStorybookApp() *storybookApp {
	app := &storybookApp{
		grainOn:      true,
		openControls: map[string]bool{},
		openCode:     map[string]bool{},
	}
	app.stories = append(app.stories, actionsStories()...)
	app.stories = append(app.stories, formsStories()...)
	app.stories = append(app.stories, dataStories()...)
	app.stories = append(app.stories, navigationStories()...)
	app.stories = append(app.stories, overlayStories()...)
	app.stories = append(app.stories, feedbackStories()...)
	app.stories = append(app.stories, vfxStories()...)
	return app
}

func (a *storybookApp) tokens() theme.Tokens {
	t := theme.LightPaper()
	if a.dark {
		t = theme.DarkCarbon()
	}
	if !a.grainOn {
		t = t.WithGrainOpacity(0)
	}
	return t
}

func (a *storybookApp) view(c *ui.Context) {
	t := a.tokens()
	theme.Apply(c, t)

	root := data.Surface(c, func() {
		a.topBar(c, t)

		ui.Row(c).Grow(1).FillWidth().Children(func() {
			a.sidebar(c, t)

			ui.Scroll(c).Grow(1).FillHeight().Children(func() {
				ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
					ui.Column(c).
						Grow(1).
						MaxWidth(980).
						Padding(t.Space(6), t.Space(7), t.Space(10), t.Space(7)).
						Gap(t.Space(5)).
						Children(func() {
							st := a.stories[a.active]
							a.storyHeader(c, t, st)
							st.Render(c, a, t)
						})
				})
			})
		})

		for _, st := range a.stories {
			if st.RenderOverlay != nil {
				st.RenderOverlay(c, a, t)
			}
		}
	}, data.SurfaceProps{Tokens: &t})
	root.Fill()
}

func (a *storybookApp) topBar(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	ui.Row(c).
		FillWidth().
		Padding(t.Space(2.5), t.Space(5)).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Background(pal.Surface).
		BorderWidth(0, 0, t.Metrics.BorderDefault, 0).
		BorderColor(pal.Border).
		Children(func() {
			ui.Row(c).Gap(t.Space(2.5)).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "mygo-ink").Font(t.Typography.Serif).FontSize(18).Bold().LetterSpacing(-0.2).TextColor(pal.Text)
				data.Badge(c, "v2.0")
			})

			themeIcon := lucide.Moon()
			themeLabel := "切换暗色主题"
			if a.dark {
				themeIcon = lucide.Sun()
				themeLabel = "切换亮色主题"
			}
			if actions.IconButton(c.Key("sb-theme"), themeIcon, themeLabel, actions.ButtonProps{Variant: actions.Ghost}).Clicked() {
				a.dark = !a.dark
			}
		})
}

func (a *storybookApp) sidebar(c *ui.Context, t theme.Tokens) {
	pal := t.Palette

	ui.Scroll(c).Width(232).FillHeight().Background(pal.Surface).
		BorderWidth(0, t.Metrics.BorderDefault, 0, 0).
		BorderColor(pal.Border).
		Children(func() {
			ui.Column(c).FillWidth().Padding(t.Space(3)).Gap(t.Space(0.5)).Children(func() {
				lastCat := ""
				for i, st := range a.stories {
					if st.Category != lastCat {
						if lastCat != "" {
							ui.Box(c).Height(t.Space(2.5))
						}
						ui.Text(c, st.Category).
							Font(t.Typography.Mono).
							FontSize(10).
							FontWeight(600).
							LetterSpacing(0.9).
							Padding(4, 10).
							TextColor(pal.TextMuted)
						lastCat = st.Category
					}
					selected := i == a.active
					row := ui.ButtonBase(c.Key("story-"+st.ID)).
						Role(ui.RoleButton).
						Label(st.Name).
						FillWidth().
						Justify(ui.Start).
						AlignItems(ui.Center).
						Padding(7, 10).
						Cursor(ui.CursorPointer)
					hovered := row.Hovered() && !selected
					if row.Clicked() {
						a.active = i
					}
					row.Draw(func(p *ui.Painter, r ui.Rect) {
						if hovered {
							p.Fill(r, pal.SurfaceHover, 0)
						}
					})
					row.Children(func() {
						fg := pal.Text
						fw := 500
						if selected {
							fg = pal.Accent
							fw = 600
						}
						ui.Text(c, st.Name).
							Font(t.Typography.Sans).
							FontSize(t.Typography.ControlSize).
							FontWeight(fw).
							SingleLine().
							TextColor(fg)
					})
				}
			})
		})
}

func (a *storybookApp) storyHeader(c *ui.Context, t theme.Tokens, st storyModule) {
	pal := t.Palette
	ui.Column(c).FillWidth().Gap(t.Space(2)).Selectable().Children(func() {
		ui.Text(c, st.Name).Font(t.Typography.Sans).FontSize(26).FontWeight(700).LetterSpacing(-0.3).TextColor(pal.Text)
		ui.Text(c, st.Summary).Font(t.Typography.Sans).FontSize(14).LineHeight(1.65).TextColor(pal.TextMuted)
	})
}

// controlRow renders a clean, divider-free Inspector row: plain label left, compact control right.
func controlRow(c *ui.Context, t theme.Tokens, label string, ctrl func()) {
	pal := t.Palette
	ui.Row(c).FillWidth().Padding(t.Space(1), 0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Text(c, label).Font(t.Typography.Sans).FontSize(12.5).FontWeight(500).TextColor(pal.Text)
		ctrl()
	})
}

// variantBlock delegates directly to data.Card so header height (38px), halftone band,
// Border(), and dark-mode BorderSubtle rim stay unified with every other card.
func (a *storybookApp) variantBlock(c *ui.Context, t theme.Tokens, key, title, code string, preview func(), controls func()) {
	pal := t.Palette
	bw := t.Metrics.BorderDefault

	if a.openControls == nil {
		a.openControls = map[string]bool{}
	}
	if a.openCode == nil {
		a.openCode = map[string]bool{}
	}
	codeOn := a.openCode[key]
	ctlOn := a.openControls[key]

	data.Card(c.Key("blk-"+key), func() {
		ui.Row(c).FillWidth().AlignItems(ui.Stretch).Children(func() {
			ui.Column(c).Grow(1).Children(func() {
				ui.Column(c).FillWidth().Grow(1).MinHeight(132).Padding(t.Space(4)).AlignItems(ui.Center).Justify(ui.Center).Gap(t.Space(3)).Children(preview)
				if a.openCode[key] {
					a.code.render(c, t, key, code)
				}
			})

			if controls != nil && a.openControls[key] {
				ui.Column(c).
					Width(268).
					Padding(t.Space(4)).
					Gap(t.Space(2.5)).
					Background(pal.Background).
					BorderWidth(0, 0, 0, bw).
					BorderColor(pal.Border).
					Children(func() {
						ui.Text(c, "CONTROLS").Font(t.Typography.Mono).FontSize(10).FontWeight(600).LetterSpacing(0.8).Padding(0, 0, t.Space(1), 0).TextColor(pal.TextMuted)
						controls()
					})
			}
		})
	}, data.CardProps{
		Variant:    data.CardFlat,
		IndexLabel: title,
		Padding:    data.Float(0),
		Gap:        data.Float(0),
		HeaderRight: func() {
			ui.Row(c).Gap(t.Space(1)).AlignItems(ui.Center).Children(func() {
				if actions.ToggleButton(c.Key("tg-code-"+key), lucide.Code(), "Toggle code", &codeOn).Clicked() {
					a.openCode[key] = codeOn
				}
				if controls != nil {
					if actions.ToggleButton(c.Key("tg-ctl-"+key), lucide.SlidersHorizontal(), "Toggle controls", &ctlOn).Clicked() {
						a.openControls[key] = ctlOn
					}
				}
			})
		},
	})
}

func main() {
	app := newStorybookApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "mygo-ink — Component Storybook v2.0",
			Width:     1260,
			Height:    880,
			MinWidth:  940,
			MinHeight: 620,
			Content:   ui.View(app.view),
			Page:      mygo.PageOptions{DevTools: mygo.DevToolsEnabled},
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
