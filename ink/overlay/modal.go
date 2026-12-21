package overlay

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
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
	if open == nil || !*open {
		return ui.Box(c)
	}
	var p ModalProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	m := t.Metrics
	w := p.Width
	if w <= 0 {
		w = 480
	}
	if c.Shortcut(0, ui.KeyEscape) {
		*open = false
		return ui.Box(c)
	}

	backdrop := ui.Box(c.Key("ink-modal-scrim")).
		Absolute().Top(0).Left(0).Right(0).Bottom(0).
		ZIndex(200).
		Background(pal.Scrim).
		Center()

	backdrop.Children(func() {
		hit := ui.ButtonBase(c.Key("ink-modal-backdrop-hit")).
			Absolute().Top(0).Left(0).Right(0).Bottom(0).
			ZIndex(0).
			Label("Dismiss dialog")
		if hit.Clicked() {
			*open = false
		}

		panel := ui.Column(c.Key("ink-modal-panel")).
			ZIndex(1).
			Width(w).
			MaxWidthPercent(92).
			Role(ui.RoleDialog).
			Label(p.Title).
			Background(pal.Surface).
			Border(m.BorderDefault, pal.Border).
			Draw(func(painter *ui.Painter, r ui.Rect) {
				vfx.DrawElevationShadow(painter, r, theme.ElevationLG, t)
			}).
			DrawOver(func(painter *ui.Painter, r ui.Rect) {
				if pal.Dark {
					painter.Stroke(ui.Rect{X: r.X + m.BorderDefault, Y: r.Y + m.BorderDefault, W: max(0, r.W-m.BorderDefault*2), H: max(0, r.H-m.BorderDefault*2)}, pal.BorderSubtle, 0, 1)
				}
			})

		panel.Children(func() {
			ui.Row(c).
				FillWidth().
				Padding(t.Space(3), t.Space(4)).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				BorderWidth(0, 0, m.BorderDefault, 0).
				BorderColor(pal.Border).
				Draw(func(painter *ui.Painter, r ui.Rect) {
					painter.Clip(r, 0, func() {
						vfx.DrawHalftone(painter, r, vfx.HalftoneOptions{
							Spacing: 3.0,
							Density: 0.10,
							Color:   pal.HalftoneInk,
							Mode:    vfx.HalftoneFadeRight,
						})
					})
				}).
				Children(func() {
					ui.Column(c).Gap(2).Children(func() {
						if p.IndexLabel != "" {
							ui.Text(c, p.IndexLabel).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontWeight(600).LetterSpacing(0.6).TextColor(pal.TextMuted)
						}
						ui.Text(c, p.Title).Font(t.Typography.Sans).FontSize(t.Typography.SectionSize).FontWeight(600).TextColor(pal.Text)
					})
					if p.ShowClose {
						if actions.IconButton(c.Key("modal-close"), lucide.X(), "Close dialog", actions.ButtonProps{Variant: actions.Ghost, Tokens: &t}).Clicked() {
							*open = false
						}
					}
				})

			ui.Column(c).FillWidth().Padding(t.Space(4)).Gap(t.Space(3)).AlignItems(ui.Start).Children(body)

			if p.Footer != nil {
				ui.Row(c).
					FillWidth().
					Padding(t.Space(3), t.Space(4)).
					Justify(ui.End).
					AlignItems(ui.Center).
					Gap(t.Space(2.5)).
					BorderWidth(m.BorderDefault, 0, 0, 0).
					BorderColor(pal.Border).
					Children(p.Footer)
			}
		})
	})

	return backdrop
}
