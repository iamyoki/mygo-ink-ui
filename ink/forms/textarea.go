package forms

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// TextareaProps configures optional properties for Textarea.
type TextareaProps struct {
	Placeholder string
	Label       string
	Disabled    bool
	State       ValidationState
	MinHeight   float32 // Defaults to 96
	Width       float32
	Description string
	Error       string
	Tokens      *theme.Tokens
}

// Textarea renders a sharp 0px multi-line text field backed by MyGo's native ui.TextAreaBase.
func Textarea(c *ui.Context, value *string, props ...TextareaProps) ui.Element {
	var p TextareaProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	meta := fieldMeta{Description: p.Description, Error: p.Error, State: p.State, Width: p.Width}

	build := func() ui.Element {
		minH := p.MinHeight
		if minH <= 0 {
			minH = 96
		}
		fc := resolveFieldChrome(t, p.Disabled, meta.state(), false)
		a11y := resolveA11yLabel(p.Label, p.Placeholder, "Textarea")

		box := ui.Box(c).MinHeight(minH).Padding(8, 10).Background(fc.Bg)
		if p.Width > 0 {
			box.Width(p.Width)
		} else {
			box.FillWidth()
		}

		focused := false
		box.Children(func() {
			ta := ui.TextAreaBase(c, value).
				FillWidth().
				Grow(1).
				Label(a11y).
				Font(t.Typography.Sans).
				FontSize(t.Typography.BodySize).
				LineHeight(1.55).
				TextColor(fc.Text).
				Placeholder(p.Placeholder).
				PlaceholderColor(fc.Muted).
				Disabled(p.Disabled).
				FocusRing(false)
			meta.applyAccessibility(ta)
			focused = ta.Focused() && !p.Disabled
		})

		fc = resolveFieldChrome(t, p.Disabled, meta.state(), focused)
		box.Border(fc.BorderWidth, fc.Border)
		return box
	}

	return fieldFrame(c, t, meta, build)
}
