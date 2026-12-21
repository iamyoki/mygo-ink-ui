package overlay

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// Tooltip attaches a native tooltip label to elem using MyGo's native placement.
func Tooltip(elem ui.Element, text string) ui.Element {
	return elem.Tooltip(text)
}

// TooltipCardBuilder configures a standalone sharp inverse-ink tooltip chip.
type TooltipCardBuilder struct {
	el  ui.Element
	tok theme.Tokens
}

// TooltipCard renders a standalone sharp inverse-ink tooltip chip with ElevationSM IGN Bloom shadow.
func TooltipCard(c *ui.Context, text string) *TooltipCardBuilder {
	t := theme.FromUI(c)
	tb := &TooltipCardBuilder{tok: t}
	tb.el = ui.Row(c).
		Padding(5, 9).
		Margin(0, 4, 8, 0).
		Draw(func(p *ui.Painter, r ui.Rect) {
			pal := tb.tok.Palette
			vfx.DrawElevationShadow(p, r, theme.ElevationSM, tb.tok)
			p.Fill(r, pal.Inverse, 0)
			p.Stroke(r, pal.Border, 0, 1)
		}).
		Children(func() {
			ui.Text(c, text).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).SingleLine().TextColor(t.Palette.InverseText)
		})
	return tb
}

func (tb *TooltipCardBuilder) Tokens(t theme.Tokens) *TooltipCardBuilder { tb.tok = t; return tb }
func (tb *TooltipCardBuilder) Element() ui.Element                      { return tb.el }
