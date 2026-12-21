package feedback

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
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

// AlertProps configures optional properties for Alert.
type AlertProps struct {
	Title       string
	Tone        Tone
	Dismissible bool
	OnDismiss   func()
	Tokens      *theme.Tokens
}

// Alert creates a sharp 0px full-border semantic callout returning its native ui.Element.
func Alert(c *ui.Context, message string, props ...AlertProps) ui.Element {
	var p AlertProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	m := t.Metrics

	accent := pal.Accent
	ic := lucide.Info()
	switch p.Tone {
	case ToneSuccess:
		accent = pal.Success
	case ToneWarning:
		accent = pal.Warning
		ic = lucide.TriangleAlert()
	case ToneDanger:
		accent = pal.Danger
		ic = lucide.TriangleAlert()
	}

	bg := accent.Mix(pal.Surface, 0.90)
	if pal.Dark {
		bg = accent.Mix(pal.Surface, 0.84)
	}

	return ui.Row(c).
		FillWidth().
		Padding(t.Space(3), t.Space(3.5)).
		Gap(t.Space(3)).
		AlignItems(ui.Start).
		Role(ui.RoleStatus).
		Background(bg).
		Border(m.BorderDefault, accent).
		Children(func() {
			ui.Icon(c, ic).Size(16, 16).Margin(2, 0, 0, 0).TextColor(accent)
			ui.Column(c).Grow(1).Gap(3).Children(func() {
				if p.Title != "" {
					ui.Text(c, p.Title).Font(t.Typography.Sans).FontSize(t.Typography.ControlSize).FontWeight(600).TextColor(pal.Text)
				}
				if message != "" {
					ui.Text(c, message).Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).LineHeight(1.45).TextColor(pal.TextMuted)
				}
			})
			if p.Dismissible {
				if actions.IconButton(c.Key("alert-dismiss"), lucide.X(), "Dismiss alert", actions.ButtonProps{Variant: actions.Ghost, Tokens: &t}).Clicked() {
					if p.OnDismiss != nil {
						p.OnDismiss()
					}
				}
			}
		})
}
