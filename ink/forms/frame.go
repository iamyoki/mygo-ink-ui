package forms

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"

	"github.com/egoist/mygo/ui"
)

// disabledInk delegates to the shared chrome helper so form controls and data
// components use the same canonical disabled ink.
func disabledInk(pal theme.Palette) ui.Color {
	return chrome.DisabledInk(pal)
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

// fieldMeta carries optional Form Frame metadata shared across form controls.
// Visible label, description, and error text are rendered by fieldFrame (label
// above the control, description and error below); State and Error feed
// effectiveState so a non-empty Error escalates the control chrome to
// StateError. Disabled dims labels and captions so a disabled field stays
// quiet even when an Error message is present.
type fieldMeta struct {
	Label       string
	Description string
	Error       string
	State       ValidationState
	Width       float32
	Disabled    bool
}

// newFieldMeta builds the Form Frame metadata from a control's props in one
// place so every control wires the same fields.
func newFieldMeta(label, description, errText string, state ValidationState, width float32, disabled bool) fieldMeta {
	return fieldMeta{
		Label:       label,
		Description: description,
		Error:       errText,
		State:       state,
		Width:       width,
		Disabled:    disabled,
	}
}

// effectiveState resolves the Form Frame validation state: a non-empty error
// message implies StateError, overriding Default and Warning. Disabled remains
// higher priority inside resolveFieldChrome.
func effectiveState(state ValidationState, errText string) ValidationState {
	if errText != "" {
		return StateError
	}
	return state
}

func (m fieldMeta) state() ValidationState {
	return effectiveState(m.State, m.Error)
}

func (m fieldMeta) hasChrome() bool {
	return m.Label != "" || m.Description != "" || m.Error != ""
}

// applyAccessibility attaches Form Frame description/error semantics to the
// interactive control without drawing text; fieldFrame draws the visible text.
func (m fieldMeta) applyAccessibility(control ui.Element) {
	if m.Description != "" {
		control.Description(m.Description)
	}
	if m.Error != "" {
		control.Error(m.Error)
	} else if m.State == StateError {
		control.Invalid(true)
	}
}

// fieldFrame builds control inside a Form Frame column when any label or
// metadata is present: Label renders as a visible field label above the
// control, Description as a muted caption, and Error as a Danger caption below
// it. Disabled fields render the label and captions in the canonical quiet
// disabled ink so disabled never reads as an active error state. Width
// constrains the entire frame (label + control + metadata) so all lines share
// the control width; without Width the frame fills the available width. When
// there is no label or metadata, control() is returned directly.
func fieldFrame(c *ui.Context, t theme.Tokens, m fieldMeta, control func() ui.Element) ui.Element {
	if !m.hasChrome() {
		return control()
	}
	pal := t.Palette
	labelColor := pal.Text
	descColor := pal.TextMuted
	errColor := pal.Danger
	if m.Disabled {
		disabled := disabledInk(pal)
		labelColor = disabled
		descColor = disabled
		errColor = disabled
	}
	col := ui.Column(c).Gap(t.Space(1.5))
	if m.Width > 0 {
		col.Width(m.Width)
	} else {
		col.FillWidth()
	}
	col.Children(func() {
		if m.Label != "" {
			ui.Text(c, m.Label).
				Font(t.Typography.Sans).
				FontSize(t.Typography.BodySize).
				FontWeight(500).
				FillWidth().
				TextColor(labelColor)
		}
		control()
		if m.Description != "" {
			ui.Text(c, m.Description).
				Font(t.Typography.Sans).
				FontSize(t.Typography.CaptionSize).
				LineHeight(1.45).
				FillWidth().
				TextColor(descColor)
		}
		if m.Error != "" {
			ui.Text(c, m.Error).
				Font(t.Typography.Sans).
				FontSize(t.Typography.CaptionSize).
				LineHeight(1.45).
				FillWidth().
				TextColor(errColor)
		}
	})
	return col
}
