package overlay

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// PopoverProps configures optional properties for Popover.
type PopoverProps struct {
	Width  float32
	Tokens *theme.Tokens
}

// Popover attaches a sharp 0px floating panel to anchor using MyGo's native ui.PopoverBase
// with ElevationSM shadow strictly behind the surface.
func Popover(c *ui.Context, anchor ui.Element, open *bool, body func(), props ...PopoverProps) ui.Element {
	var p PopoverProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	m := t.Metrics

	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		if p.Width > 0 {
			panel.Width(p.Width)
		}
		panel.Padding(t.Space(3)).Gap(t.Space(2)).Draw(func(painter *ui.Painter, r ui.Rect) {
			vfx.DrawElevationShadow(painter, r, theme.ElevationSM, t)
			painter.Fill(r, pal.Surface, 0)
			if pal.Dark {
				painter.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, pal.BorderSubtle, 0, 1)
			}
			painter.Stroke(r, pal.Border, 0, m.BorderDefault)
		}).Children(body)
	})
}
