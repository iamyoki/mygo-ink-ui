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
	Tokens      *theme.Tokens
}

// Textarea renders a sharp 0px multi-line text field backed by MyGo's native ui.TextAreaBase.
func Textarea(c *ui.Context, value *string, props ...TextareaProps) ui.Element {
	var p TextareaProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	m := t.Metrics

	minH := p.MinHeight
	if minH <= 0 {
		minH = 96
	}
	bg := pal.Surface
	if p.Disabled {
		bg = pal.SurfaceSunken
	}
	border := pal.Border
	if p.Disabled {
		border = pal.Divider
	} else if p.State == StateError {
		border = pal.Danger
	} else if p.State == StateWarning {
		border = pal.Warning
	} else if pal.Dark {
		border = pal.BorderSubtle
	}

	a11y := p.Label
	if a11y == "" {
		a11y = p.Placeholder
	}
	if a11y == "" {
		a11y = "Textarea"
	}

	box := ui.Box(c).MinHeight(minH).Padding(8, 10).Background(bg)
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
			FontSize(t.Typography.ControlSize).
			LineHeight(1.55).
			TextColor(pal.Text).
			Placeholder(p.Placeholder).
			PlaceholderColor(pal.TextMuted).
			Disabled(p.Disabled).
			FocusRing(false)
		focused = ta.Focused() && !p.Disabled
	})

	if focused && p.State == StateDefault {
		border = pal.Accent
	}
	box.Border(m.BorderDefault, border)
	return box
}
