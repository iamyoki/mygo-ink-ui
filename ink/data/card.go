package data

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// CardVariant controls surface ink polarity.
type CardVariant uint8

const (
	CardElevated CardVariant = iota
	CardFlat
	CardSunken
	CardAccent
)

// CardBuilder configures a sharp 0px die-cut paper card before emitting children via .Children(fn).
type CardBuilder struct {
	c           *ui.Context
	tok         theme.Tokens
	variant     CardVariant
	elevation   theme.Elevation
	indexLabel  string
	headerNote  string
	headerRight func()
	padding     float32
	bodyPadSet  bool
	bodyPad     float32
	gapSet      bool
	gap         float32
	selected    bool
}

// Card creates a flat 0px paper card builder reading tokens from theme.FromUI(c).
func Card(c *ui.Context) *CardBuilder {
	t := theme.FromUI(c)
	return &CardBuilder{
		c:         c,
		tok:       t,
		variant:   CardElevated,
		elevation: theme.ElevationNone,
		padding:   t.Space(4),
	}
}

func (cb *CardBuilder) Variant(v CardVariant) *CardBuilder { cb.variant = v; return cb }
func (cb *CardBuilder) Elevated() *CardBuilder             { cb.variant = CardElevated; return cb }
func (cb *CardBuilder) Flat() *CardBuilder {
	cb.variant = CardFlat
	cb.elevation = theme.ElevationNone
	return cb
}
func (cb *CardBuilder) Sunken() *CardBuilder {
	cb.variant = CardSunken
	cb.elevation = theme.ElevationNone
	return cb
}
func (cb *CardBuilder) Accent() *CardBuilder                     { cb.variant = CardAccent; return cb }
func (cb *CardBuilder) Elevation(e theme.Elevation) *CardBuilder { cb.elevation = e; return cb }
func (cb *CardBuilder) IndexLabel(s string) *CardBuilder   { cb.indexLabel = s; return cb }
func (cb *CardBuilder) HeaderNote(s string) *CardBuilder   { cb.headerNote = s; return cb }
func (cb *CardBuilder) HeaderRight(fn func()) *CardBuilder { cb.headerRight = fn; return cb }
func (cb *CardBuilder) Padding(p float32) *CardBuilder     { cb.padding = p; return cb }
func (cb *CardBuilder) BodyPadding(p float32) *CardBuilder {
	cb.bodyPadSet = true
	cb.bodyPad = p
	return cb
}
func (cb *CardBuilder) Gap(g float32) *CardBuilder {
	cb.gapSet = true
	cb.gap = g
	return cb
}
func (cb *CardBuilder) Selected(on bool) *CardBuilder      { cb.selected = on; return cb }
func (cb *CardBuilder) Tokens(t theme.Tokens) *CardBuilder       { cb.tok = t; return cb }

// Children renders the card frame, optional inset header band, and body content.
func (cb *CardBuilder) Children(body func()) ui.Element {
	c := cb.c
	t := cb.tok
	pal := t.Palette
	m := t.Metrics

	pad := cb.padding
	if pad <= 0 {
		pad = t.Space(4)
	}
	bg := pal.Surface
	border := pal.Border
	bw := m.BorderDefault
	headerText := pal.Text
	headerMuted := pal.TextMuted
	elev := cb.elevation
	isRisoFill := false
	showSubtleRim := pal.Dark

	switch cb.variant {
	case CardFlat:
		elev = theme.ElevationNone
	case CardSunken:
		bg = pal.SurfaceSunken
		border = pal.Divider
		bw = m.BorderThin
		elev = theme.ElevationNone
		showSubtleRim = false
	case CardAccent:
		bg = pal.Accent
		border = pal.Border
		headerText = pal.AccentText
		headerMuted = pal.AccentText.Mix(pal.Accent, 0.25)
		isRisoFill = true
		showSubtleRim = false
	}
	if cb.selected {
		border = pal.Accent
		bw = m.BorderStrong
		showSubtleRim = false
	}

	card := ui.Column(c).FillWidth().Border(bw, border)
	if elev != theme.ElevationNone {
		dx, dy := t.ShadowOffset(elev)
		card.Margin(0, dx, dy+6, 0)
	}

	if elev != theme.ElevationNone || isRisoFill {
		card.Draw(func(p *ui.Painter, r ui.Rect) {
			if elev != theme.ElevationNone {
				vfx.DrawElevationShadow(p, r, elev, t)
			}
			if isRisoFill {
				vfx.DrawRisographWash(p, r, 0, bg, 0.036, true)
			}
		})
	} else {
		card.Background(bg)
	}
	if showSubtleRim {
		card.DrawOver(func(p *ui.Painter, r ui.Rect) {
			inner := ui.Rect{X: r.X + bw, Y: r.Y + bw, W: max(0, r.W-bw*2), H: max(0, r.H-bw*2)}
			p.Stroke(inner, pal.BorderSubtle, 0, 1)
		})
	}

	card.Children(func() {
		if cb.indexLabel != "" || cb.headerNote != "" || cb.headerRight != nil {
			ruleColor := pal.Border
			if cb.variant == CardAccent {
				ruleColor = pal.AccentText.Mix(pal.Accent, 0.55)
			}
			ui.Row(c).
				FillWidth().
				Height(38).
				Padding(0, pad).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				BorderWidth(0, 0, m.BorderDefault, 0).
				BorderColor(ruleColor).
				Draw(func(p *ui.Painter, r ui.Rect) {
					if !isRisoFill {
						p.Clip(r, 0, func() {
							vfx.DrawHalftone(p, r, vfx.HalftoneOptions{
								Spacing: 3.0,
								Density: 0.10,
								Color:   pal.HalftoneInk,
								Mode:    vfx.HalftoneFadeRight,
							})
						})
					}
				}).
				Children(func() {
					if cb.indexLabel != "" {
						ui.Text(c, cb.indexLabel).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontWeight(600).FontFeatures("tnum").LetterSpacing(0.6).TextColor(headerText)
					} else {
						ui.Box(c)
					}
					if cb.headerRight != nil {
						cb.headerRight()
					} else if cb.headerNote != "" {
						ui.Text(c, cb.headerNote).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontFeatures("tnum").TextColor(headerMuted)
					}
				})
		}

		bp := pad
		if cb.bodyPadSet {
			bp = cb.bodyPad
		}
		gp := t.Space(2.5)
		if cb.gapSet {
			gp = cb.gap
		}
		ui.Column(c).FillWidth().Padding(bp).Gap(gp).AlignItems(ui.Start).Children(body)
	})

	return card
}
