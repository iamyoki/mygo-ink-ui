package feedback

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/icon"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// Tone selects the semantic ink treatment of alerts and toasts.
type Tone uint8

const (
	ToneInfo Tone = iota
	ToneSuccess
	ToneWarning
	ToneDanger
)

// AlertBuilder configures an inline editorial callout banner.
type AlertBuilder struct {
	c           *ui.Context
	tok         theme.Tokens
	tone        Tone
	title       string
	message     string
	dismissible bool
}

// Alert creates a sharp 0px full-border semantic callout builder.
func Alert(c *ui.Context, message string) *AlertBuilder {
	return &AlertBuilder{c: c, tok: theme.FromUI(c), tone: ToneInfo, message: message}
}

func (ab *AlertBuilder) Title(s string) *AlertBuilder       { ab.title = s; return ab }
func (ab *AlertBuilder) Tone(t Tone) *AlertBuilder          { ab.tone = t; return ab }
func (ab *AlertBuilder) Info() *AlertBuilder                { ab.tone = ToneInfo; return ab }
func (ab *AlertBuilder) Success() *AlertBuilder             { ab.tone = ToneSuccess; return ab }
func (ab *AlertBuilder) Warning() *AlertBuilder             { ab.tone = ToneWarning; return ab }
func (ab *AlertBuilder) Danger() *AlertBuilder              { ab.tone = ToneDanger; return ab }
func (ab *AlertBuilder) Dismissible() *AlertBuilder         { ab.dismissible = true; return ab }
func (ab *AlertBuilder) Tokens(t theme.Tokens) *AlertBuilder { ab.tok = t; return ab }

// Render emits the alert and returns true if dismissed this frame.
func (ab *AlertBuilder) Render() bool {
	c := ab.c
	t := ab.tok
	pal := t.Palette
	m := t.Metrics

	accent := pal.Accent
	ic := icon.Info
	switch ab.tone {
	case ToneSuccess:
		accent = pal.Success
	case ToneWarning:
		accent = pal.Warning
		ic = icon.AlertTriangle
	case ToneDanger:
		accent = pal.Danger
		ic = icon.AlertTriangle
	}

	bg := accent.Mix(pal.Surface, 0.90)
	if pal.Dark {
		bg = accent.Mix(pal.Surface, 0.84)
	}

	dismissed := false
	ui.Row(c).
		FillWidth().
		Padding(t.Space(3), t.Space(3.5)).
		Gap(t.Space(3)).
		AlignItems(ui.Start).
		Role(ui.RoleStatus).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, bg, 0)
			p.Stroke(r, accent, 0, m.BorderDefault)
		}).
		Children(func() {
			ui.Box(c).Size(16, 16).Margin(2, 0, 0, 0).Draw(func(p *ui.Painter, r ui.Rect) {
				ic(p, r, 1.5, accent)
			})
			ui.Column(c).Grow(1).Gap(3).Children(func() {
				if ab.title != "" {
					ui.Text(c, ab.title).Font(t.Typography.Sans).FontSize(t.Typography.ControlSize).FontWeight(600).TextColor(pal.Text)
				}
				if ab.message != "" {
					ui.Text(c, ab.message).Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).LineHeight(1.45).TextColor(pal.TextMuted)
				}
			})
			if ab.dismissible {
				if actions.IconButton(c.Key("alert-dismiss"), icon.Close, "Dismiss alert").Ghost().Tokens(t).Clicked() {
					dismissed = true
				}
			}
		})
	return dismissed
}
