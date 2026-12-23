// Command storybook launches the interactive mygo-ink Component Storybook.
// Uses a thin host shell and isolated per-category Story Modules.
//
//	go run ./cmd/storybook
package main

import (
	"fmt"
	"log"
	"runtime/debug"
	"strings"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

// appVersion is injected at build time via MYGO_LDFLAGS="-X main.appVersion=vX.Y.Z".
var appVersion = "dev"

func storybookVersion() string {
	if appVersion != "" && appVersion != "dev" {
		return appVersion
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

// storyModule is a self-contained catalog entry owning its metadata, isolated state,
// preview, controls, snippet, and optional overlay layer.
type storyModule struct {
	ID            string
	Category      string
	Name          string
	Pkg           string
	Summary       string
	SummaryZH     string
	Render        func(c *ui.Context, host *storybookApp, t theme.Tokens)
	RenderOverlay func(c *ui.Context, host *storybookApp, t theme.Tokens)
}

func (s storyModule) summary(c *ui.Context) string {
	if s.SummaryZH == "" {
		return s.Summary
	}
	return tr(c, s.Summary, s.SummaryZH)
}

type viewMode int

const (
	viewOverview viewMode = iota
	viewDesignSystem
	viewStory
)

type storybookApp struct {
	router    *ui.Router
	storyByID map[string]int
	dark      bool
	grainOn   bool
	openCode  map[string]bool
	code      codeBlockCache
	search    sidebarSearch
	stories   []storyModule
	setLocale func(tag string)
}

func (a *storybookApp) storyIndexByID(id string) (int, bool) {
	i, ok := a.storyByID[id]
	return i, ok
}

func (a *storybookApp) routeState() (viewMode, int) {
	if a.router == nil {
		return viewOverview, -1
	}
	p := a.router.Path()
	switch {
	case p == "/":
		return viewOverview, -1
	case p == "/design-system":
		return viewDesignSystem, -1
	}
	if id, ok := strings.CutPrefix(p, "/components/"); ok && !strings.Contains(id, "/") {
		if i, found := a.storyIndexByID(id); found {
			return viewStory, i
		}
	}
	return viewOverview, -1
}

func (a *storybookApp) openOverview() {
	a.router.Push("/")
}

func (a *storybookApp) openDesignSystem() {
	a.router.Push("/design-system")
}

func (a *storybookApp) openStoryByIndex(i int) {
	if i < 0 || i >= len(a.stories) {
		return
	}
	a.router.Push("/components/" + a.stories[i].ID)
}

func (a *storybookApp) openStoryByID(id string) {
	if i, ok := a.storyIndexByID(id); ok {
		a.openStoryByIndex(i)
	}
}

func (a *storybookApp) applyLocale(tag string) {
	if a.setLocale != nil {
		a.setLocale(tag)
		return
	}
	mygo.App.SetLocale(tag)
}

func newStorybookApp() *storybookApp {
	router := ui.NewRouter("/")
	// E-Ink instant page turns avoid blurred slide shadows and keep snapshots deterministic.
	router.Transition = ui.TransitionNone
	app := &storybookApp{
		router:    router,
		storyByID: map[string]int{},
		grainOn:   true,
		openCode:  map[string]bool{},
		search:    newSidebarSearch(),
	}
	app.stories = append(app.stories, actionsStories()...)
	app.stories = append(app.stories, formsStories()...)
	app.stories = append(app.stories, formFrameStories()...)
	app.stories = append(app.stories, checkboxGroupStories()...)
	app.stories = append(app.stories, comboboxStories()...)
	app.stories = append(app.stories, dataStories()...)
	app.stories = append(app.stories, navigationStories()...)
	app.stories = append(app.stories, overlayStories()...)
	app.stories = append(app.stories, feedbackStories()...)
	app.stories = append(app.stories, vfxStories()...)
	for i, st := range app.stories {
		app.storyByID[st.ID] = i
	}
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

func (a *storybookApp) mainPage(c *ui.Context, t theme.Tokens, body func()) {
	ui.Scroll(c).Grow(1).FillWidth().FillHeight().Children(func() {
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			ui.Column(c).
				Grow(1).
				MaxWidth(980).
				Padding(t.Space(8), t.Space(7), t.Space(10), t.Space(7)).
				Gap(t.Space(6)).
				Children(body)
		})
	})
}

func (a *storybookApp) view(c *ui.Context) {
	t := a.tokens()
	theme.Apply(c, t)
	a.search.registerShortcuts(c)

	root := data.Surface(c, func() {
		ui.Row(c).Grow(1).FillWidth().AlignItems(ui.Stretch).Children(func() {
			a.sidebar(c, t)

			a.router.View(c, func(r *ui.Route) {
				switch {
				case r.Match("/"):
					r.Title(tr(c, "Overview", "概览"))
					a.mainPage(c, t, func() {
						a.overviewView(c, t)
					})
				case r.Match("/design-system"):
					r.Title(tr(c, "Design System", "设计系统"))
					a.mainPage(c, t, func() {
						a.designSystemView(c, t)
					})
				case r.Match("/components/{id}"):
					if idx, ok := a.storyIndexByID(r.Param("id")); ok {
						st := a.stories[idx]
						r.Title(st.Name)
						a.mainPage(c, t, func() {
							a.storyHeader(c, t, st)
							ui.Column(c).FillWidth().Gap(t.Space(5)).Children(func() {
								st.Render(c, a, t)
							})
						})
						return
					}
					r.Title(tr(c, "Overview", "概览"))
					a.mainPage(c, t, func() {
						a.overviewView(c, t)
					})
				default:
					r.Title(tr(c, "Overview", "概览"))
					a.mainPage(c, t, func() {
						a.overviewView(c, t)
					})
				}
			})
		})

		a.utilityCluster(c, t)

		if mode, _ := a.routeState(); mode == viewStory {
			for _, st := range a.stories {
				if st.RenderOverlay != nil {
					st.RenderOverlay(c, a, t)
				}
			}
		}
	}, data.SurfaceProps{Tokens: &t})
	root.Fill()
}

// utilityCluster is fixed at the window's top-right corner, above the scroll
// region, holding Back/Forward history controls, the EN / 中 locale toggle,
// and theme toggle without adding a full-width top bar.
func (a *storybookApp) utilityCluster(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	zh := isZH(c)

	themeIcon := lucide.Moon()
	themeLabel := tr(c, "Switch to dark theme", "切换暗色主题")
	if a.dark {
		themeIcon = lucide.Sun()
		themeLabel = tr(c, "Switch to light theme", "切换亮色主题")
	}

	cluster := ui.Row(c.Key("sb-utility")).
		Absolute().
		Top(t.Space(4)).
		Right(t.Space(4)).
		Gap(t.Space(1.5)).
		AlignItems(ui.Center).
		Background(pal.Background)
	cluster.Children(func() {
		ui.Row(c.Key("sb-history")).Gap(t.Space(0.5)).AlignItems(ui.Center).Children(func() {
			if actions.IconButton(c.Key("sb-back"), lucide.ChevronLeft(), tr(c, "Back", "后退"), actions.ButtonProps{
				Variant:  actions.Ghost,
				Compact:  true,
				Disabled: !a.router.CanGoBack(),
				Tokens:   &t,
			}).Clicked() {
				a.router.Back()
			}
			if actions.IconButton(c.Key("sb-forward"), lucide.ChevronRight(), tr(c, "Forward", "前进"), actions.ButtonProps{
				Variant:  actions.Ghost,
				Compact:  true,
				Disabled: !a.router.CanGoForward(),
				Tokens:   &t,
			}).Clicked() {
				a.router.Forward()
			}
		})

		actions.ButtonGroup(c.Key("sb-lang"), []actions.ButtonGroupItem{
			{
				ID:      "en",
				Label:   "EN",
				Active:  !zh,
				OnClick: func() { a.applyLocale("en") },
			},
			{
				ID:      "zh-Hans",
				Label:   "中",
				Active:  zh,
				OnClick: func() { a.applyLocale("zh-Hans") },
			},
		}, actions.ButtonGroupProps{
			Variant: actions.Ghost,
			Compact: true,
			Label:   tr(c, "Language", "语言"),
			Tokens:  &t,
		})

		if actions.IconButton(c.Key("sb-theme"), themeIcon, themeLabel, actions.ButtonProps{
			Variant: actions.Ghost,
			Compact: true,
			Tokens:  &t,
		}).Clicked() {
			a.dark = !a.dark
		}
	})
}

func sidebarNavRow(c *ui.Context, t theme.Tokens, key, label string, active bool, onClick func()) {
	pal := t.Palette
	row := ui.ButtonBase(c.Key(key)).
		Role(ui.RoleButton).
		Label(label).
		FillWidth().
		Justify(ui.Start).
		AlignItems(ui.Center).
		Padding(t.Space(2), t.Space(3)).
		Cursor(ui.CursorPointer)
	hovered := row.Hovered() && !active
	if row.Clicked() && onClick != nil {
		onClick()
	}
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if hovered {
			p.Fill(r, pal.SurfaceHover, 0)
		}
	})
	row.Children(func() {
		fg := pal.Text
		fw := 500
		if active {
			fg = pal.Accent
			fw = 600
		}
		ui.Text(c, label).
			Font(t.Typography.Sans).
			FontSize(t.Typography.BodySize).
			FontWeight(fw).
			SingleLine().
			TextColor(fg)
	})
}

func (a *storybookApp) sidebar(c *ui.Context, t theme.Tokens) {
	pal := t.Palette
	mode, active := a.routeState()

	ui.Column(c).
		Width(232).
		FillHeight().
		Background(pal.Surface).
		BorderWidth(0, t.Metrics.BorderDefault, 0, 0).
		BorderColor(pal.Border).
		Children(func() {
			brand := ui.ButtonBase(c.Key("sb-brand")).
				Role(ui.RoleButton).
				Label(tr(c, "mygo-ink Overview", "mygo-ink 概览")).
				FillWidth().
				Height(56).
				Padding(0, t.Space(4)).
				Gap(t.Space(2.5)).
				Justify(ui.Start).
				AlignItems(ui.Center).
				Cursor(ui.CursorPointer).
				BorderWidth(0, 0, t.Metrics.BorderDefault, 0).
				BorderColor(pal.Border)
			brandHovered := brand.Hovered()
			if brand.Clicked() {
				a.openOverview()
			}
			brand.Draw(func(p *ui.Painter, r ui.Rect) {
				if brandHovered {
					p.Fill(r, pal.SurfaceHover, 0)
				}
			})
			brand.Children(func() {
				ui.Text(c, "mygo-ink").
					Font(t.Typography.Serif).
					FontSize(t.Typography.TitleSize).
					Bold().
					LetterSpacing(-0.2).
					TextColor(pal.Text)
				data.Badge(c, storybookVersion())
			})

			a.search.renderInput(c, t, a.stories, func(i int) {
				a.openStoryByIndex(i)
			})

			ui.Column(c).
				FillWidth().
				Padding(t.Space(2), t.Space(3)).
				Gap(t.Space(0.5)).
				BorderWidth(0, 0, t.Metrics.BorderDefault, 0).
				BorderColor(pal.Border).
				Children(func() {
					sidebarNavRow(c, t, "nav-overview", tr(c, "Overview", "概览"), mode == viewOverview, a.openOverview)
					sidebarNavRow(c, t, "nav-design-system", tr(c, "Design System", "设计系统"), mode == viewDesignSystem, a.openDesignSystem)
				})

			ui.Scroll(c).Grow(1).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Padding(t.Space(3)).Gap(t.Space(0.5)).Children(func() {
					filtered := a.search.filteredStories(a.stories)
					if len(filtered) == 0 {
						a.search.renderEmptyState(c, t)
						return
					}
					lastCat := ""
					for pos, i := range filtered {
						st := a.stories[i]
						if st.Category != lastCat {
							if lastCat != "" {
								ui.Box(c).Height(t.Space(2.5))
							}
							ui.Text(c, categoryLabel(c, st.Category)).
								Font(t.Typography.Mono).
								FontSize(t.Typography.CaptionSize).
								FontWeight(600).
								LetterSpacing(0.9).
								Padding(t.Space(1), t.Space(3)).
								TextColor(pal.TextMuted)
							lastCat = st.Category
						}
						selected := mode == viewStory && i == active
						highlighted := a.search.isHighlighted(c, pos)
						row := ui.ButtonBase(c.Key("story-"+st.ID)).
							Role(ui.RoleButton).
							Label(st.Name).
							FillWidth().
							Justify(ui.Start).
							AlignItems(ui.Center).
							Padding(t.Space(2), t.Space(3)).
							Cursor(ui.CursorPointer)
						hovered := row.Hovered() && !selected
						if row.Clicked() {
							a.openStoryByIndex(i)
							a.search.highlight = pos
						}
						if a.search.consumeScrollPending(pos) {
							row.ScrollIntoView()
						}
						row.Draw(func(p *ui.Painter, r ui.Rect) {
							if highlighted || hovered {
								p.Fill(r, pal.SurfaceHover, 0)
							}
							if highlighted {
								p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 2, H: r.H}, pal.Accent, 0)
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
								FontSize(t.Typography.BodySize).
								FontWeight(fw).
								SingleLine().
								TextColor(fg)
						})
					}
				})
			})
		})
}

func (a *storybookApp) storyHeader(c *ui.Context, t theme.Tokens, st storyModule) {
	pal := t.Palette
	ui.Column(c).FillWidth().Gap(t.Space(2)).Selectable().Children(func() {
		ui.Text(c, st.Name).Font(t.Typography.Sans).FontSize(t.Typography.DisplaySize).FontWeight(700).LetterSpacing(-0.3).TextColor(pal.Text)
		ui.Text(c, st.summary(c)).Font(t.Typography.Sans).FontSize(t.Typography.BodySize).LineHeight(1.65).TextColor(pal.TextMuted)
	})
}

func sectionTitle(c *ui.Context, t theme.Tokens, label string) {
	display := label
	switch label {
	case "Usage":
		display = tr(c, "Usage", "用法")
	case "Examples":
		display = tr(c, "Examples", "示例")
	}
	el := ui.Text(c, display).Font(t.Typography.Sans).FontSize(t.Typography.TitleSize).FontWeight(600).LetterSpacing(-0.1).TextColor(t.Palette.Text)
	if label == "Examples" {
		// Extra breathing room above Examples gives the section a clear paragraph break.
		el.Padding(t.Space(5), 0, 0, 0)
	}
}

type choiceItem struct {
	Label   string
	Active  bool
	OnClick func()
}

// choiceButtons renders a compact single-select button group for enum props.
func choiceButtons(c *ui.Context, keyPrefix string, items []choiceItem) {
	ui.Row(c).FillWidth().Wrap().Gap(4).Children(func() {
		for i, it := range items {
			item := it
			if actions.Button(c.Key(fmt.Sprintf("%s-%d", keyPrefix, i)), item.Label, actions.ButtonProps{
				Variant: actions.Ghost,
				Compact: true,
				Active:  item.Active,
			}).Clicked() && item.OnClick != nil {
				item.OnClick()
			}
		}
	})
}

// controlRow renders a label-above-control inspector row: one control per render-affecting prop.
func controlRow(c *ui.Context, t theme.Tokens, label string, ctrl func()) {
	pal := t.Palette
	ui.Column(c).FillWidth().Gap(t.Space(1)).Children(func() {
		ui.Text(c, label).Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).FontWeight(600).TextColor(pal.TextMuted)
		ctrl()
	})
}

// controlSwitch renders a boolean inspector row whose label is part of the
// Switch's accessible name and click target, instead of a tiny unlabeled track.
func controlSwitch(c *ui.Context, t theme.Tokens, label, key string, on *bool) {
	forms.Switch(c.Key(key), label, on).Padding(t.Space(1), 0)
}

// usageCard renders the single interactive Usage block: preview and Code Panel
// stacked in the left column, always-visible Controls in a full-height right column.
func (a *storybookApp) usageCard(c *ui.Context, t theme.Tokens, key string, code func() string, reset func(), controls func(), preview func()) {
	pal := t.Palette
	bw := t.Metrics.BorderDefault

	if a.openCode == nil {
		a.openCode = map[string]bool{}
	}
	codeKey := "usage-" + key
	codeOpen := a.openCode[codeKey]

	data.Card(c, func() {
		ui.Row(c).FillWidth().AlignItems(ui.Stretch).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Children(func() {
				ui.Column(c).
					Grow(1).
					FillWidth().
					MinHeight(230).
					Padding(t.Space(5)).
					AlignItems(ui.Center).
					Justify(ui.Center).
					Gap(t.Space(3)).
					Children(preview)

				a.code.panel(c, t, codeKey, code(), codeOpen, func() {
					a.openCode[codeKey] = !codeOpen
				})
			})

			ui.Column(c).
				Width(288).
				Padding(t.Space(4)).
				Gap(t.Space(3)).
				Background(pal.Background).
				BorderWidth(0, 0, 0, bw).
				BorderColor(pal.Border).
				Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, "CONTROLS").
							Font(t.Typography.Mono).
							FontSize(t.Typography.CaptionSize).
							FontWeight(600).
							LetterSpacing(0.8).
							TextColor(pal.TextMuted)
						if actions.Button(c.Key("usage-reset-"+key), tr(c, "Reset", "重置"), actions.ButtonProps{
							Variant: actions.Ghost,
							Compact: true,
							Icon:    lucide.RefreshCcw(),
						}).Clicked() && reset != nil {
							reset()
						}
					})
					if controls != nil {
						controls()
					}
				})
		})
	}, data.CardProps{
		Variant: data.CardFlat,
		Padding: data.Float(0),
		Gap:     data.Float(0),
	})
}

// matrixCard renders the first Example Card as the all-variants Example Matrix.
func (a *storybookApp) matrixCard(c *ui.Context, t theme.Tokens, key, code string, cols int, cells []matrixCell) {
	a.exampleCard(c, t, key, tr(c, "ALL VARIANTS", "全部变体"), code, func() {
		matrixGrid(c, t, cols, cells)
	})
}

// exampleCard renders a read-only use-case card under Examples: preview + collapsible code.
func (a *storybookApp) exampleCard(c *ui.Context, t theme.Tokens, key, title, code string, preview func()) {
	pal := t.Palette

	if a.openCode == nil {
		a.openCode = map[string]bool{}
	}
	codeKey := "example-" + key
	codeOpen := a.openCode[codeKey]

	ui.Column(c).FillWidth().Gap(t.Space(2.5)).Children(func() {
		ui.Text(c, title).Font(t.Typography.Sans).FontSize(t.Typography.SectionSize).FontWeight(600).TextColor(pal.Text)
		data.Card(c, func() {
			ui.Column(c).FillWidth().Children(func() {
				ui.Column(c).
					FillWidth().
					MinHeight(140).
					Padding(t.Space(5)).
					AlignItems(ui.Center).
					Justify(ui.Center).
					Gap(t.Space(3)).
					Children(preview)

				a.code.panel(c, t, codeKey, code, codeOpen, func() {
					a.openCode[codeKey] = !codeOpen
				})
			})
		}, data.CardProps{
			Variant: data.CardFlat,
			Padding: data.Float(0),
			Gap:     data.Float(0),
		})
	})
}

type matrixCell struct {
	Label   string
	Preview func()
}

// matrixGrid lays out matrix cells in an equal-column CSS grid with a mono
// caption under each, so cells stay aligned instead of spilling into neighbours.
func matrixGrid(c *ui.Context, t theme.Tokens, cols int, cells []matrixCell) {
	pal := t.Palette
	if cols < 1 {
		cols = 1
	}
	ui.Grid(c).
		FillWidth().
		Columns(cols).
		Gap(t.Space(5)).
		Children(func() {
			for _, cell := range cells {
				cc := cell
				ui.Column(c).
					FillWidth().
					FillHeight().
					MinWidth(0).
					Gap(t.Space(2)).
					Justify(ui.SpaceBetween).
					AlignItems(ui.Start).
					Children(func() {
						ui.Row(c).FillWidth().MinHeight(48).AlignItems(ui.Center).Children(cc.Preview)
						ui.Text(c, cc.Label).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).TextColor(pal.TextMuted)
					})
			}
		})
}

func main() {
	mygo.App.SetLanguages("en", "zh-Hans")
	app := newStorybookApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "mygo-ink — Component Storybook " + storybookVersion(),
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
