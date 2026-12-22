package overlay

import (
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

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
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	el := ui.Row(c).
		Padding(5, 9).
		Margin(0, 4, 8, 0)
	return chrome.ApplyFloating(el, t, chrome.FloatingOptions{
		Elevation:   theme.ElevationSM,
		Fill:        pal.Inverse,
		BorderWidth: 1,
		SkipDarkRim: true,
	}).Children(func() {
		ui.Text(c, text).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).SingleLine().TextColor(pal.InverseText)
	})
}
