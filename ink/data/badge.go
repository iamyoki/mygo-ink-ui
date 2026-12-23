package data

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// BadgeVariant selects the restrained ink treatment of a compact label chip.
type BadgeVariant uint8

const (
	BadgeTag BadgeVariant = iota
	BadgeInverse
	BadgeStamp
	BadgeSuccess
	BadgeWarning
	BadgeDanger
)

// BadgeProps configures optional properties for Badge.
type BadgeProps struct {
	Variant BadgeVariant
	Tokens  *theme.Tokens
}

// badgeTagChrome is the canonical Badge Tag / TagGroup chip chrome. It is
// shared within ink/data so TagGroup tags and Badge(BadgeTag) never drift.
type badgeTagChrome struct {
	Bg          ui.Color
	Fg          ui.Color
	Border      ui.Color
	BorderWidth float32
}

func resolveBadgeTagChrome(t theme.Tokens) badgeTagChrome {
	pal := t.Palette
	return badgeTagChrome{
		Bg:          pal.Background,
		Fg:          pal.Text,
		Border:      pal.Border,
		BorderWidth: t.Metrics.BorderDefault,
	}
}

// applyBadgeTagText applies the shared Badge Tag monospace caption typography.
func applyBadgeTagText(el ui.Element, t theme.Tokens, fg ui.Color) ui.Element {
	return el.
		Font(t.Typography.Mono).
		FontSize(t.Typography.CaptionSize).
		FontWeight(600).
		FontFeatures("tnum").
		LetterSpacing(0.5).
		SingleLine().
		TextColor(fg)
}

// Badge creates a sharp 0px monospace tag, inverse chip, or proof stamp.
func Badge(c *ui.Context, label string, props ...BadgeProps) ui.Element {
	var p BadgeProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette

	tag := resolveBadgeTagChrome(t)
	bg := tag.Bg
	fg := tag.Fg
	border := tag.Border
	bw := tag.BorderWidth
	dbl := false

	switch p.Variant {
	case BadgeTag:
		// BadgeTag uses the shared tag chrome resolved above.
	case BadgeInverse:
		bg = pal.Inverse
		fg = pal.InverseText
		border = pal.Inverse
	case BadgeStamp:
		bg = ui.Transparent
		fg = pal.Stamp
		border = pal.Stamp
		bw = 1.5
		dbl = true
	case BadgeSuccess:
		bg = pal.Success.Mix(pal.Surface, 0.88)
		fg = pal.Success
		border = pal.Success
	case BadgeWarning:
		bg = pal.Warning.Mix(pal.Surface, 0.88)
		fg = pal.Warning
		border = pal.Warning
	case BadgeDanger:
		bg = pal.Danger.Mix(pal.Surface, 0.88)
		fg = pal.Danger
		border = pal.Danger
	}

	padV, padH := float32(3), float32(7)
	if dbl {
		padV, padH = 4, 9
	}

	return ui.Row(c).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Padding(padV, padH).
		Draw(func(painter *ui.Painter, r ui.Rect) {
			if bg.A > 0 {
				painter.Fill(r, bg, 0)
			}
			painter.Stroke(r, border, 0, bw)
			if p.Variant == BadgeTag && pal.Dark {
				inner := ui.Rect{X: r.X + bw, Y: r.Y + bw, W: max(0, r.W-bw*2), H: max(0, r.H-bw*2)}
				painter.Stroke(inner, pal.BorderSubtle, 0, 1)
			}
			if dbl {
				inner := ui.Rect{X: r.X + 2.5, Y: r.Y + 2.5, W: r.W - 5, H: r.H - 5}
				painter.Stroke(inner, border, 0, 0.75)
			}
		}).
		Children(func() {
			applyBadgeTagText(ui.Text(c, label), t, fg)
		})
}
