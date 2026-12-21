package navigation

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// TabItem describes one editorial index tab.
type TabItem struct {
	Label string
	Code  string
}

// TabsBuilder configures an editorial index tab strip.
type TabsBuilder struct {
	c        *ui.Context
	tok      theme.Tokens
	items    []TabItem
	selected *int
}

// Tabs creates a sharp 0px editorial index tab strip reading tokens from theme.FromUI(c).
func Tabs(c *ui.Context, items []TabItem, selected *int) *TabsBuilder {
	return &TabsBuilder{c: c, tok: theme.FromUI(c), items: items, selected: selected}
}

func (tb *TabsBuilder) Tokens(t theme.Tokens) *TabsBuilder { tb.tok = t; return tb }

// Render emits the tab strip and returns true if the active tab changed this frame.
func (tb *TabsBuilder) Render() bool {
	c := tb.c
	t := tb.tok
	pal := t.Palette
	m := t.Metrics
	changed := false

	lineCol := pal.Border
	if pal.Dark {
		lineCol = pal.BorderSubtle
	}
	bw := m.BorderDefault
	ui.Row(c).Role(ui.RoleTabList).FillWidth().AlignItems(ui.End).Children(func() {
		for i, item := range tb.items {
			if i > 0 {
				ui.Box(c).Width(t.Space(1.5)).Height(bw).Background(lineCol)
			}
			active := i == *tb.selected
			tab := ui.ButtonBase(c.Key(fmt.Sprintf("tab-%d-%s", i, item.Label))).
				Role(ui.RoleTab).
				Label(item.Label).
				Selected(active).
				Cursor(ui.CursorPointer).
				Padding(8, 14).
				FocusRingColor(pal.Accent).
				FocusRingOffset(1)

			hovered := tab.Hovered() && !active
			if tab.Clicked() && !active {
				*tb.selected = i
				changed = true
				active = true
			}

			if active {
				tab.Background(pal.Surface).
					BorderWidth(bw, bw, 0, bw).
					BorderColor(lineCol).
					Draw(func(p *ui.Painter, r ui.Rect) {
						p.Fill(ui.Rect{X: r.X + bw, Y: r.Y + bw, W: max(0, r.W-bw*2), H: 2.5}, pal.Accent, 0)
					})
			} else {
				tab.Background(pal.SurfaceSunken).
					BorderWidth(m.BorderThin, m.BorderThin, bw, m.BorderThin).
					BorderColor(lineCol)
				if hovered {
					tab.Draw(func(p *ui.Painter, r ui.Rect) {
						vfx.DrawHalftone(p, r, vfx.HalftoneOptions{
							Spacing: 2.8,
							Density: 0.13,
							Color:   pal.HalftoneInk,
							Mode:    vfx.HalftoneUniform,
						})
					})
				}
			}

			tab.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					if item.Code != "" {
						codeColor := pal.TextMuted
						if active {
							codeColor = pal.Accent
						}
						ui.Text(c, item.Code).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontWeight(600).FontFeatures("tnum").SingleLine().TextColor(codeColor)
					}
					labelColor := pal.TextMuted
					weight := 500
					if active {
						labelColor = pal.Text
						weight = 600
					} else if hovered {
						labelColor = pal.Text
					}
					ui.Text(c, item.Label).Font(t.Typography.Sans).FontSize(t.Typography.ControlSize).FontWeight(weight).SingleLine().TextColor(labelColor)
				})
			})
		}
		ui.Box(c).Grow(1).Height(bw).Background(lineCol)
	})

	return changed
}
