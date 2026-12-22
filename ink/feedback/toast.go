package feedback

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// ToastProps configures optional properties for Toast.
type ToastProps struct {
	Code     string
	Tone     Tone
	Closable bool
	OnClose  func()
	Tokens   *theme.Tokens
}

// Toast creates a sharp floating notification toast using ElevationMD shadow.
func Toast(c *ui.Context, message string, props ...ToastProps) ui.Element {
	var p ToastProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette

	accent := pal.Accent
	switch p.Tone {
	case ToneSuccess:
		accent = pal.Success
	case ToneWarning:
		accent = pal.Warning
	case ToneDanger:
		accent = pal.Danger
	}

	el := ui.Row(c).
		Width(340).
		MaxWidthPercent(92).
		Margin(0, 8, 16, 0).
		Padding(t.Space(2.5), t.Space(3.5)).
		Gap(t.Space(2.5)).
		AlignItems(ui.Center).
		Role(ui.RoleStatus)
	return chrome.ApplyFloating(el, t, chrome.FloatingOptions{
		Elevation: theme.ElevationMD,
	}).Children(func() {
			ui.Box(c).Size(7, 7).Background(accent)
			ui.Row(c).Grow(1).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
				if p.Code != "" {
					ui.Text(c, p.Code).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).FontWeight(600).SingleLine().TextColor(accent)
				}
				ui.Text(c, message).Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).TextColor(pal.Text)
			})
			if p.Closable {
				if actions.IconButton(c.Key("toast-close"), lucide.X(), "Close toast", actions.ButtonProps{Variant: actions.Ghost, Tokens: &t}).Clicked() {
					if p.OnClose != nil {
						p.OnClose()
					}
				}
			}
		})
}
