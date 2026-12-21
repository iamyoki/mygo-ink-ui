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

// InputBuilder configures a recessed 0px paper text input field.
type InputBuilder struct {
	c             *ui.Context
	tok           theme.Tokens
	value         *string
	placeholder   string
	label         string
	prefix        string
	showSearch    bool
	clearable     bool
	disabled      bool
	state         ValidationState
	selectOnFocus bool
	width         float32
}

// Input creates a sharp recessed paper text input builder reading tokens from theme.FromUI(c).
func Input(c *ui.Context, value *string) *InputBuilder {
	return &InputBuilder{c: c, tok: theme.FromUI(c), value: value}
}

func (ib *InputBuilder) Placeholder(s string) *InputBuilder { ib.placeholder = s; return ib }
func (ib *InputBuilder) Label(s string) *InputBuilder       { ib.label = s; return ib }
func (ib *InputBuilder) Prefix(s string) *InputBuilder      { ib.prefix = s; return ib }
func (ib *InputBuilder) ShowSearch() *InputBuilder          { ib.showSearch = true; return ib }
func (ib *InputBuilder) Clearable() *InputBuilder           { ib.clearable = true; return ib }
func (ib *InputBuilder) Disabled(on bool) *InputBuilder     { ib.disabled = on; return ib }
func (ib *InputBuilder) State(s ValidationState) *InputBuilder {
	ib.state = s
	return ib
}
func (ib *InputBuilder) Warning() *InputBuilder             { ib.state = StateWarning; return ib }
func (ib *InputBuilder) Error() *InputBuilder               { ib.state = StateError; return ib }
func (ib *InputBuilder) SelectAllOnFocus() *InputBuilder    { ib.selectOnFocus = true; return ib }
func (ib *InputBuilder) Width(w float32) *InputBuilder      { ib.width = w; return ib }
func (ib *InputBuilder) Tokens(t theme.Tokens) *InputBuilder {
	ib.tok = t
	return ib
}

// Render emits the text input element.
func (ib *InputBuilder) Render() ui.Element {
	c := ib.c
	t := ib.tok
	pal := t.Palette
	m := t.Metrics

	bg := pal.Surface
	if ib.disabled {
		bg = pal.SurfaceSunken
	}
	box := ui.Row(c).AlignItems(ui.Center).Gap(t.Space(2)).Padding(6, 10).Background(bg)
	if ib.width > 0 {
		box.Width(ib.width)
	} else {
		box.FillWidth()
	}

	border := pal.Border
	bw := m.BorderDefault
	if ib.disabled {
		border = pal.Divider
	} else if ib.state == StateError {
		border = pal.Danger
	} else if ib.state == StateWarning {
		border = pal.Warning
	} else if pal.Dark {
		border = pal.BorderSubtle
	}
	focused := false

	box.Children(func() {
		if ib.showSearch {
			ui.Icon(c, lucide.Search()).Size(14, 14).TextColor(pal.TextMuted)
		}
		if ib.prefix != "" {
			ui.Text(c, ib.prefix).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontWeight(600).LetterSpacing(0.6).TextColor(pal.TextMuted)
		}
		a11y := ib.label
		if a11y == "" {
			a11y = ib.placeholder
		}
		if a11y == "" {
			a11y = ib.prefix
		}
		inp := ui.TextInputBase(c, ib.value).
			Grow(1).
			Label(a11y).
			Font(t.Typography.Sans).
			FontSize(t.Typography.ControlSize).
			TextColor(pal.Text).
			Placeholder(ib.placeholder).
			PlaceholderColor(pal.TextMuted).
			Disabled(ib.disabled).
			FocusRing(false)

		if ib.selectOnFocus {
			h := ui.Local(inp, "sel-handle", func() ui.Handle { return ui.Handle{} })
			inp.Bind(h)
			prev := ui.Local(inp, "was-focused", func() bool { return false })
			nowFocused := inp.Focused() && !ib.disabled
			if nowFocused && !*prev {
				h.SelectAll()
			}
			*prev = nowFocused
			focused = nowFocused
		} else {
			focused = inp.Focused() && !ib.disabled
		}

		if ib.clearable && ib.value != nil && *ib.value != "" && !ib.disabled {
			clr := ui.ButtonBase(c.Key("clear")).Role(ui.RoleButton).Label("Clear").Size(18, 18).Center().Cursor(ui.CursorPointer)
			if clr.Hovered() {
				clr.Background(pal.SurfaceHover)
			}
			clr.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Icon(lucide.X(), ui.Rect{X: r.X + 2, Y: r.Y + 2, W: r.W - 4, H: r.H - 4}, pal.TextMuted)
			})
			if clr.Clicked() {
				*ib.value = ""
			}
		}
	})

	if focused {
		focusCol := pal.Accent
		if ib.state == StateError {
			focusCol = pal.Danger
		} else if ib.state == StateWarning {
			focusCol = pal.Warning
		}
		box.Border(m.BorderStrong, focusCol)
	} else {
		box.Border(bw, border)
	}
	return box
}
