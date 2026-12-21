package forms

import (
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// ValidationState represents a form field's visual feedback status.
type ValidationState uint8

const (
	StateDefault ValidationState = iota
	StateWarning
	StateError
)

// InputProps configures optional properties for Input.
type InputProps struct {
	Placeholder    string
	Label          string
	Prefix         string
	ShowSearch     bool
	Clearable      bool
	Disabled       bool
	State          ValidationState
	SelectAllFocus bool
	Width          float32
	Tokens         *theme.Tokens
}

// Input creates a sharp 0px text input returning its native ui.Element.
func Input(c *ui.Context, value *string, props ...InputProps) ui.Element {
	var p InputProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	m := t.Metrics

	bg := pal.Surface
	if p.Disabled {
		bg = pal.SurfaceSunken
	}
	box := ui.Row(c).AlignItems(ui.Center).Gap(t.Space(2)).Padding(6, 10).Background(bg)
	if p.Width > 0 {
		box.Width(p.Width)
	} else {
		box.FillWidth()
	}

	border := pal.Border
	bw := m.BorderDefault
	if p.Disabled {
		border = pal.Divider
	} else if p.State == StateError {
		border = pal.Danger
	} else if p.State == StateWarning {
		border = pal.Warning
	} else if pal.Dark {
		border = pal.BorderSubtle
	}
	focused := false

	box.Children(func() {
		if p.ShowSearch {
			ui.Icon(c, lucide.Search()).Size(14, 14).TextColor(pal.TextMuted)
		}
		if p.Prefix != "" {
			ui.Text(c, p.Prefix).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontWeight(600).LetterSpacing(0.6).TextColor(pal.TextMuted)
		}
		a11y := p.Label
		if a11y == "" {
			a11y = p.Placeholder
		}
		if a11y == "" {
			a11y = p.Prefix
		}
		inp := ui.TextInputBase(c, value).
			Grow(1).
			Label(a11y).
			Font(t.Typography.Sans).
			FontSize(t.Typography.ControlSize).
			TextColor(pal.Text).
			Placeholder(p.Placeholder).
			PlaceholderColor(pal.TextMuted).
			Disabled(p.Disabled).
			FocusRing(false)

		if p.SelectAllFocus {
			h := ui.Local(inp, "sel-handle", func() ui.Handle { return ui.Handle{} })
			inp.Bind(h)
			prev := ui.Local(inp, "was-focused", func() bool { return false })
			nowFocused := inp.Focused() && !p.Disabled
			if nowFocused && !*prev {
				h.SelectAll()
			}
			*prev = nowFocused
			focused = nowFocused
		} else {
			focused = inp.Focused() && !p.Disabled
		}

		if p.Clearable && value != nil && *value != "" && !p.Disabled {
			clr := ui.ButtonBase(c.Key("clear")).Role(ui.RoleButton).Label("Clear").Size(18, 18).Center().Cursor(ui.CursorPointer)
			if clr.Hovered() {
				clr.Background(pal.SurfaceHover)
			}
			clr.Draw(func(painter *ui.Painter, r ui.Rect) {
				painter.Icon(lucide.X(), ui.Rect{X: r.X + 2, Y: r.Y + 2, W: r.W - 4, H: r.H - 4}, pal.TextMuted)
			})
			if clr.Clicked() {
				*value = ""
			}
		}
	})

	box.Border(bw, border)
	if focused {
		focusCol := pal.Accent
		if p.State == StateError {
			focusCol = pal.Danger
		} else if p.State == StateWarning {
			focusCol = pal.Warning
		}
		// Paint focus emphasis outside the border box so border width never changes
		// and inner text never shifts/flashes on focus.
		box.DrawOver(func(painter *ui.Painter, r ui.Rect) {
			painter.Stroke(ui.Rect{X: r.X - 1.5, Y: r.Y - 1.5, W: r.W + 3, H: r.H + 3}, focusCol, 0, 1.5)
		})
	}
	return box
}
