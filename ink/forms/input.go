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
	Suffix         string
	ShowSearch     bool
	Clearable      bool
	Disabled       bool
	State          ValidationState
	SelectAllFocus bool
	Width          float32
	Description    string
	Error          string
	Tokens         *theme.Tokens
}

// Input creates a sharp 0px text input returning its native ui.Element.
func Input(c *ui.Context, value *string, props ...InputProps) ui.Element {
	var p InputProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	meta := fieldMeta{Description: p.Description, Error: p.Error, State: p.State, Width: p.Width}

	build := func() ui.Element {
		fc := resolveFieldChrome(t, p.Disabled, meta.state(), false)

		box := ui.Row(c).AlignItems(ui.Center).Gap(t.Space(2)).Padding(6, 10).Background(fc.Bg)
		if p.Width > 0 {
			box.Width(p.Width)
		} else {
			box.FillWidth()
		}

		focused := false

		box.Children(func() {
			if p.ShowSearch {
				ui.Icon(c, lucide.Search()).Size(14, 14).TextColor(fc.Muted)
			}
			if p.Prefix != "" {
				ui.Text(c, p.Prefix).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).FontWeight(600).LetterSpacing(0.6).TextColor(fc.Muted)
			}
			fallback := p.Prefix
			if fallback == "" {
				fallback = "Input"
			}
			a11y := resolveA11yLabel(p.Label, p.Placeholder, fallback)
			inp := ui.TextInputBase(c, value).
				Grow(1).
				Label(a11y).
				Font(t.Typography.Sans).
				FontSize(t.Typography.BodySize).
				TextColor(fc.Text).
				Placeholder(p.Placeholder).
				PlaceholderColor(fc.Muted).
				Disabled(p.Disabled).
				FocusRing(false)
			meta.applyAccessibility(inp)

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

			if p.Suffix != "" {
				ui.Text(c, p.Suffix).Font(t.Typography.Mono).FontSize(t.Typography.CaptionSize).FontWeight(600).LetterSpacing(0.6).TextColor(fc.Muted)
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

		fc = resolveFieldChrome(t, p.Disabled, meta.state(), focused)
		box.Border(fc.BorderWidth, fc.Border)
		return box
	}

	return fieldFrame(c, t, meta, build)
}
