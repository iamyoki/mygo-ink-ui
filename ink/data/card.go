package data

import (
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// CardVariant controls surface ink polarity.
type CardVariant uint8

const (
	CardFlat CardVariant = iota
	CardSunken
	CardAccent
)

// CardProps configures optional properties for Card.
type CardProps struct {
	Variant     CardVariant
	IndexLabel  string
	HeaderNote  string
	HeaderRight func()
	Padding     *float32 // Body padding override (allows 0 for flush layouts)
	Gap         *float32 // Body gap override (allows 0)
	Selected    bool
	Tokens      *theme.Tokens
}

// Card renders a sharp 0px flat die-cut paper card with native Border() and fixed 38px header.
func Card(c *ui.Context, body func(), props ...CardProps) ui.Element {
	var p CardProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics

	pad := t.Space(4)
	bodyPad := pad
	if p.Padding != nil {
		bodyPad = *p.Padding
	}
	gp := t.Space(2.5)
	if p.Gap != nil {
		gp = *p.Gap
	}

	bg := pal.Surface
	border := pal.Border
	bw := m.BorderDefault
	headerText := pal.Text
	headerMuted := pal.TextMuted
	isRisoFill := false
	showSubtleRim := pal.Dark

	switch p.Variant {
	case CardSunken:
		bg = pal.SurfaceSunken
		border = pal.Divider
		bw = m.BorderThin
		showSubtleRim = false
	case CardAccent:
		bg = pal.Accent
		border = pal.Border
		headerText = pal.AccentText
		headerMuted = pal.AccentText.Mix(pal.Accent, 0.25)
		isRisoFill = true
		showSubtleRim = false
	}
	if p.Selected {
		border = pal.Accent
		bw = m.BorderStrong
		showSubtleRim = false
	}

	card := ui.Column(c).FillWidth().Border(bw, border)
	if isRisoFill {
		card.Draw(func(painter *ui.Painter, r ui.Rect) {
			vfx.DrawRisographWash(painter, r, 0, bg, 0.036, true)
		})
	} else {
		card.Background(bg)
	}
	if showSubtleRim {
		chrome.ApplyDarkInnerRim(card, t, bw)
	}

	card.Children(func() {
		if p.IndexLabel != "" || p.HeaderNote != "" || p.HeaderRight != nil {
			ruleColor := pal.Border
			if p.Variant == CardAccent {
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
				Draw(func(painter *ui.Painter, r ui.Rect) {
					if !isRisoFill {
						painter.Clip(r, 0, func() {
							vfx.DrawHalftone(painter, r, vfx.HalftoneOptions{
								Spacing: 3.0,
								Density: 0.10,
								Color:   pal.HalftoneInk,
								Mode:    vfx.HalftoneFadeRight,
							})
						})
					}
				}).
				Children(func() {
					if p.IndexLabel != "" {
						ui.Text(c, p.IndexLabel).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).FontWeight(600).FontFeatures("tnum").LetterSpacing(0.6).TextColor(headerText)
					} else {
						ui.Box(c)
					}
					if p.HeaderRight != nil {
						p.HeaderRight()
					} else if p.HeaderNote != "" {
						ui.Text(c, p.HeaderNote).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).FontFeatures("tnum").TextColor(headerMuted)
					}
				})
		}

		ui.Column(c).FillWidth().Padding(bodyPad).Gap(gp).AlignItems(ui.Start).Children(body)
	})

	return card
}

// Float returns a *float32 pointer helper for optional CardProps Padding / Gap.
func Float(v float32) *float32 { return &v }
