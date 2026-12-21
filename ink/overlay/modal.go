package overlay

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// ModalBuilder configures a centered modal dialog before emitting children via .Children(fn).
type ModalBuilder struct {
	c          *ui.Context
	tok        theme.Tokens
	open       *bool
	title      string
	indexLabel string
	width      float32
	showClose  bool
	footer     func()
}

// Modal creates a centered dialog builder using ElevationLG vertical IGN Bloom shadow.
func Modal(c *ui.Context, open *bool) *ModalBuilder {
	return &ModalBuilder{c: c, tok: theme.FromUI(c), open: open, width: 480}
}

func (mb *ModalBuilder) Title(s string) *ModalBuilder       { mb.title = s; return mb }
func (mb *ModalBuilder) IndexLabel(s string) *ModalBuilder  { mb.indexLabel = s; return mb }
func (mb *ModalBuilder) Width(w float32) *ModalBuilder      { mb.width = w; return mb }
func (mb *ModalBuilder) ShowClose() *ModalBuilder           { mb.showClose = true; return mb }
func (mb *ModalBuilder) Footer(fn func()) *ModalBuilder     { mb.footer = fn; return mb }
func (mb *ModalBuilder) Tokens(t theme.Tokens) *ModalBuilder { mb.tok = t; return mb }

// Children renders the modal when *open is true. Returns true if dismissed this frame.
func (mb *ModalBuilder) Children(body func()) bool {
	if mb.open == nil || !*mb.open {
		return false
	}
	c := mb.c
	t := mb.tok
	pal := t.Palette
	m := t.Metrics
	w := mb.width
	if w <= 0 {
		w = 480
	}
	if c.Shortcut(0, ui.KeyEscape) {
		*mb.open = false
		return true
	}
	dismissed := false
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
			*mb.open = false
			dismissed = true
		}

		panel := ui.Column(c.Key("ink-modal-panel")).
			ZIndex(1).
			Width(w).
			MaxWidthPercent(92).
			Role(ui.RoleDialog).
			Label(mb.title).
			Draw(func(p *ui.Painter, r ui.Rect) {
				vfx.DrawElevationShadow(p, r, theme.ElevationLG, t)
				p.Fill(r, pal.Surface, 0)
				if pal.Dark {
					p.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, pal.BorderSubtle, 0, 1)
				}
				p.Stroke(r, pal.Border, 0, m.BorderDefault)
			})

		panel.Children(func() {
			inset := m.BorderDefault
			if pal.Dark {
				inset = max(m.BorderDefault, 1.5)
			}
			ui.Row(c).
				FillWidth().
				Padding(t.Space(3), t.Space(4)).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				Draw(func(p *ui.Painter, r ui.Rect) {
					inner := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: max(0, r.W-inset*2), H: max(0, r.H-inset)}
					p.Clip(inner, 0, func() {
						vfx.DrawHalftone(p, inner, vfx.HalftoneOptions{
							Spacing: 3.0,
							Density: 0.10,
							Color:   pal.HalftoneInk,
							Mode:    vfx.HalftoneFadeRight,
						})
					})
					ruleCol := pal.Border
					if pal.Dark {
						ruleCol = pal.Divider
					}
					p.Line(r.X+inset, r.Y+r.H-0.5, r.X+r.W-inset, r.Y+r.H-0.5, m.BorderThin, ruleCol)
				}).
				Children(func() {
					ui.Column(c).Gap(2).Children(func() {
						if mb.indexLabel != "" {
							ui.Text(c, mb.indexLabel).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontWeight(600).LetterSpacing(0.6).TextColor(pal.TextMuted)
						}
						ui.Text(c, mb.title).Font(t.Typography.Sans).FontSize(t.Typography.SectionSize).FontWeight(600).TextColor(pal.Text)
					})
					if mb.showClose {
						if actions.IconButton(c.Key("modal-close"), lucide.X(), "Close dialog").Ghost().Tokens(t).Clicked() {
							*mb.open = false
							dismissed = true
						}
					}
				})

			ui.Column(c).FillWidth().Padding(t.Space(4)).Gap(t.Space(3)).AlignItems(ui.Start).Children(body)

			if mb.footer != nil {
				ui.Row(c).
					FillWidth().
					Padding(t.Space(3), t.Space(4)).
					Justify(ui.End).
					AlignItems(ui.Center).
					Gap(t.Space(2.5)).
					Draw(func(p *ui.Painter, r ui.Rect) {
						p.Line(r.X+inset, r.Y+0.5, r.X+r.W-inset, r.Y+0.5, m.BorderThin, pal.Divider)
					}).
					Children(mb.footer)
			}
		})
	})

	return dismissed
}
