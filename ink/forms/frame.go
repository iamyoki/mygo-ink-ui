package forms

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// disabledInk returns the single canonical desaturated ink for disabled form glyphs and icons.
func disabledInk(pal theme.Palette) ui.Color {
	return pal.TextMuted.Mix(pal.SurfaceSunken, 0.35)
}

type fieldChrome struct {
	Bg          ui.Color
	Border      ui.Color
	BorderWidth float32
	Text        ui.Color
	Muted       ui.Color
	Cursor      ui.Cursor
}

func resolveFieldChrome(t theme.Tokens, disabled bool, state ValidationState, focused bool) fieldChrome {
	pal := t.Palette
	fc := fieldChrome{
		Bg:          pal.Surface,
		Border:      pal.Border,
		BorderWidth: t.Metrics.BorderDefault,
		Text:        pal.Text,
		Muted:       pal.TextMuted,
		Cursor:      ui.CursorPointer,
	}
	switch {
	case disabled:
		fc.Bg = pal.SurfaceSunken
		fc.Border = pal.Divider
		fc.Text = disabledInk(pal)
		fc.Muted = disabledInk(pal)
		fc.Cursor = ui.CursorDefault
	case state == StateError:
		fc.Border = pal.Danger
	case state == StateWarning:
		fc.Border = pal.Warning
	case focused:
		fc.Border = pal.Accent
	case pal.Dark:
		fc.Border = pal.BorderSubtle
	}
	return fc
}

func resolveA11yLabel(label, placeholder, fallback string) string {
	if label != "" {
		return label
	}
	if placeholder != "" {
		return placeholder
	}
	return fallback
}
