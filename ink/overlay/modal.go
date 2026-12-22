package overlay

import (
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// ModalProps configures optional properties for Modal.
type ModalProps struct {
	Title      string
	IndexLabel string
	Width      float32 // Defaults to 480
	ShowClose  bool
	Footer     func()
	Tokens     *theme.Tokens
}

// Modal renders a centered dialog using ElevationLG vertical IGN Bloom shadow when *open is true.
func Modal(c *ui.Context, open *bool, body func(), props ...ModalProps) ui.Element {
	var p ModalProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	w := p.Width
	if w <= 0 {
		w = 480
	}

	return renderDialogShell(c, open, t, dialogShellConfig{
		KeyPrefix:    "ink-modal",
		ZIndex:       200,
		Title:        p.Title,
		IndexLabel:   p.IndexLabel,
		ShowClose:    p.ShowClose,
		CloseLabel:   "Close dialog",
		DismissLabel: "Dismiss dialog",
		HeaderPadV:   t.Space(3),
		HeaderDraw: func(painter *ui.Painter, r ui.Rect) {
			painter.Clip(r, 0, func() {
				vfx.DrawHalftone(painter, r, vfx.HalftoneOptions{
					Spacing: 3.0,
					Density: 0.10,
					Color:   pal.HalftoneInk,
					Mode:    vfx.HalftoneFadeRight,
				})
			})
		},
		ConfigureRoot: func(scrim ui.Element) {
			scrim.Center()
		},
		StylePanel: func(panel ui.Element) {
			panel.Width(w).MaxWidthPercent(92)
			chrome.ApplyFloating(panel, t, chrome.FloatingOptions{
				Elevation: theme.ElevationLG,
			})
		},
		Body:   body,
		Footer: p.Footer,
	})
}
