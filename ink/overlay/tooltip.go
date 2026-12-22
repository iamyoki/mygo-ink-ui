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

// TooltipCardProps configures optional properties for TooltipCard.
type TooltipCardProps struct {
	Tokens *theme.Tokens
}

// TooltipCard renders a standalone sharp inverse-ink tooltip chip with ElevationSM IGN Bloom shadow.
func TooltipCard(c *ui.Context, text string, props ...TooltipCardProps) ui.Element {
	var p TooltipCardProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	return ui.Row(c).
		Padding(5, 9).
		Margin(0, 4, 8, 0).
		Draw(func(painter *ui.Painter, r ui.Rect) {
			vfx.DrawElevationShadow(painter, r, theme.ElevationSM, t)
			painter.Fill(r, pal.Inverse, 0)
			painter.Stroke(r, pal.Border, 0, 1)
		}).
		Children(func() {
			ui.Text(c, text).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).SingleLine().TextColor(pal.InverseText)
		})
}
