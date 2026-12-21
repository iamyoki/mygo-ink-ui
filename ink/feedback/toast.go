package feedback

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// ToastBuilder configures a floating notification toast using ElevationMD shadow.
type ToastBuilder struct {
	c       *ui.Context
	tok     theme.Tokens
	tone    Tone
	code    string
	message string
	onClose bool
}

// Toast creates a sharp floating notification toast builder.
func Toast(c *ui.Context, message string) *ToastBuilder {
	return &ToastBuilder{c: c, tok: theme.FromUI(c), tone: ToneInfo, message: message}
}

func (tb *ToastBuilder) Code(s string) *ToastBuilder        { tb.code = s; return tb }
func (tb *ToastBuilder) Tone(t Tone) *ToastBuilder          { tb.tone = t; return tb }
func (tb *ToastBuilder) Info() *ToastBuilder                { tb.tone = ToneInfo; return tb }
func (tb *ToastBuilder) Success() *ToastBuilder             { tb.tone = ToneSuccess; return tb }
func (tb *ToastBuilder) Warning() *ToastBuilder             { tb.tone = ToneWarning; return tb }
func (tb *ToastBuilder) Danger() *ToastBuilder              { tb.tone = ToneDanger; return tb }
func (tb *ToastBuilder) Closable() *ToastBuilder            { tb.onClose = true; return tb }
func (tb *ToastBuilder) Tokens(t theme.Tokens) *ToastBuilder { tb.tok = t; return tb }

// Render emits the toast and returns true if dismissed this frame.
func (tb *ToastBuilder) Render() bool {
	c := tb.c
	t := tb.tok
	pal := t.Palette
	m := t.Metrics

	accent := pal.Accent
	switch tb.tone {
	case ToneSuccess:
		accent = pal.Success
	case ToneWarning:
		accent = pal.Warning
	case ToneDanger:
		accent = pal.Danger
	}

	dismissed := false
	ui.Row(c).
		Width(340).
		MaxWidthPercent(92).
		Margin(0, 8, 16, 0).
		Padding(t.Space(2.5), t.Space(3.5)).
		Gap(t.Space(2.5)).
		AlignItems(ui.Center).
		Role(ui.RoleStatus).
		Draw(func(p *ui.Painter, r ui.Rect) {
			vfx.DrawElevationShadow(p, r, theme.ElevationMD, t)
			p.Fill(r, pal.Surface, 0)
			if pal.Dark {
				p.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, pal.BorderSubtle, 0, 1)
			}
			p.Stroke(r, pal.Border, 0, m.BorderDefault)
		}).
		Children(func() {
			ui.Box(c).Size(7, 7).Background(accent)
			ui.Row(c).Grow(1).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
				if tb.code != "" {
					ui.Text(c, tb.code).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontWeight(600).SingleLine().TextColor(accent)
				}
				ui.Text(c, tb.message).Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).TextColor(pal.Text)
			})
			if tb.onClose {
				if actions.IconButton(c.Key("toast-close"), lucide.X(), "Close toast").Ghost().Tokens(t).Clicked() {
					dismissed = true
				}
			}
		})
	return dismissed
}
