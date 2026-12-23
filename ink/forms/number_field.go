package forms

import (
	"math"
	"strconv"
	"strings"

	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// NumberFieldProps configures optional properties for NumberField.
type NumberFieldProps struct {
	// Label is the accessible name of the numeric input.
	Label string
	// Description and Error render as Form Frame metadata captions below the field.
	Description string
	Error       string
	// Suffix is a trailing unit shown before the stepper buttons.
	Suffix string
	// Min and Max are optional bounds; nil leaves that side unbounded, so a
	// single-sided bound clamps and rejects values on its own.
	Min *float64
	Max *float64
	// Step is the amount added or removed by the stepper and Up/Down keys. Defaults to 1.
	Step float64
	// Precision is the optional number of decimal places kept and formatted.
	// When nil it is inferred from Step, Min, and Max; a pointer to 0 keeps
	// values as whole numbers even when Step has decimals.
	Precision *int
	Disabled  bool
	State     ValidationState
	Width     float32
	Tokens    *theme.Tokens
}

func numberDecimals(v float64) int {
	s := strconv.FormatFloat(math.Abs(v), 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}

// NumberField creates a sharp 0px numeric field with lucide Minus/Plus stepper
// buttons. The value is kept within bounds, rounded to the configured precision,
// and stepped from the keyboard with Up/Down while focused.
//
// It intentionally hand-rolls the numeric field instead of wrapping MyGo's
// native ui.NumberInput: the native composite uses default MyGo chrome, an
// 80 DIP inner input, and native +/- buttons that do not share ink v2.0's
// 0px field outline, 1.5px structural stepper divider, or Form Frame metadata
// wiring. This is a documented exception to native-primitive-first; clamping,
// stepping, formatting, Up/Down keys, and disabled bounds mirror NumberInput.
func NumberField(c *ui.Context, key string, value *float64, props ...NumberFieldProps) ui.Element {
	var p NumberFieldProps
	if len(props) > 0 {
		p = props[0]
	}
	if value == nil {
		return ui.Box(c)
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics
	meta := newFieldMeta(p.Label, p.Description, p.Error, p.State, p.Width, p.Disabled)

	step := p.Step
	if step <= 0 {
		step = 1
	}
	hasMin := p.Min != nil
	hasMax := p.Max != nil
	precision := 0
	if p.Precision != nil {
		precision = max(0, *p.Precision)
	} else {
		precision = numberDecimals(step)
		if hasMin {
			if d := numberDecimals(*p.Min); d > precision {
				precision = d
			}
		}
		if hasMax {
			if d := numberDecimals(*p.Max); d > precision {
				precision = d
			}
		}
	}
	pow := math.Pow10(precision)
	round := func(v float64) float64 {
		r := math.Round(v*pow) / pow
		if r == 0 {
			return 0
		}
		return r
	}
	clamp := func(v float64) float64 {
		v = round(v)
		if hasMin && v < *p.Min {
			v = round(*p.Min)
		}
		if hasMax && v > *p.Max {
			v = round(*p.Max)
		}
		return v
	}
	inRange := func(v float64) bool {
		if hasMin && v < *p.Min {
			return false
		}
		if hasMax && v > *p.Max {
			return false
		}
		return true
	}
	format := func(v float64) string {
		if v == 0 {
			v = 0
		}
		return strconv.FormatFloat(v, 'f', precision, 64)
	}

	// Keep the bound value legal even when the caller seeded it out of range.
	if next := clamp(*value); next != *value {
		*value = next
	}

	build := func() ui.Element {
		fc := resolveFieldChrome(t, p.Disabled, meta.state(), false)
		box := ui.Row(c.Key("ink-number-" + key)).Background(fc.Bg)
		if p.Width > 0 {
			box.Width(p.Width)
		} else {
			box.FillWidth()
		}

		text := ui.Local(box, "text", func() string { return format(*value) })
		last := ui.Local(box, "last-value", func() float64 { return *value })

		focused := false
		var decBtn, incBtn ui.Element

		box.Children(func() {
			if *last != *value {
				*last = *value
				*text = format(*value)
			}
			a11y := resolveA11yLabel(p.Label, "", "NumberField")
			inp := ui.TextInputBase(c, text).
				Grow(1).
				Shrink(1).
				MinWidth(0).
				Padding(6, 10).
				Label(a11y).
				Font(t.Typography.Mono).
				FontFeatures("tnum").
				FontSize(t.Typography.BodySize).
				TextColor(fc.Text).
				Disabled(p.Disabled).
				FocusRing(false)
			meta.applyAccessibility(inp)

			set := func(v float64) {
				next := clamp(v)
				if next != *value {
					*value = next
				}
				*last = *value
				*text = format(*value)
			}

			if inp.Changed() {
				if parsed, err := strconv.ParseFloat(strings.TrimSpace(*text), 64); err == nil &&
					!math.IsNaN(parsed) && !math.IsInf(parsed, 0) {
					if inRange(parsed) {
						next := clamp(parsed)
						if next != *value {
							*value = next
							*last = next
						}
					}
				}
			}
			if inp.Shortcut(0, ui.KeyUp) {
				set(*value + step)
			}
			if inp.Shortcut(0, ui.KeyDown) {
				set(*value - step)
			}
			if !inp.Focused() || p.Disabled {
				if *text != format(*value) {
					*text = format(*value)
				}
				*last = *value
			}

			if p.Suffix != "" {
				ui.Text(c, p.Suffix).
					Font(t.Typography.Mono).
					FontSize(t.Typography.CaptionSize).
					FontWeight(600).
					LetterSpacing(0.6).
					TextColor(fc.Muted).
					AlignSelf(ui.Center).
					Padding(0, 6)
			}

			atMin := hasMin && *value <= *p.Min
			atMax := hasMax && *value >= *p.Max
			stepper := func(name string, label string, icon *ui.SVG, delta float64, disabled bool) ui.Element {
				btn := ui.ButtonBase(c.Key("ink-number-"+key+"-"+name)).
					Role(ui.RoleButton).
					Label(label).
					Disabled(disabled).
					Width(30).
					Height(34).
					Cursor(func() ui.Cursor {
						if disabled {
							return ui.CursorDefault
						}
						return ui.CursorPointer
					}()).
					BorderWidth(0, 0, 0, m.BorderDefault).
					BorderColor(pal.Border).
					FocusRingColor(pal.Accent).
					FocusRingOffset(2)
				if !disabled && btn.Pressed() {
					btn.Translate(0, t.Motion.PressCollapse)
				}
				btn.Draw(func(painter *ui.Painter, r ui.Rect) {
					if !disabled {
						if btn.Pressed() {
							painter.Fill(r, pal.SurfacePressed, 0)
						} else if btn.Hovered() {
							painter.Fill(r, pal.SurfaceHover, 0)
						}
					}
					iconColor := fc.Text
					if disabled {
						iconColor = fc.Muted
					}
					const iconSize = float32(14)
					painter.Icon(icon, ui.Rect{
						X: r.X + (r.W-iconSize)/2,
						Y: r.Y + (r.H-iconSize)/2,
						W: iconSize,
						H: iconSize,
					}, iconColor)
				})
				if !disabled && btn.Clicked() {
					set(*value + delta)
				}
				return btn
			}

			decBtn = stepper("dec", "Decrease", lucide.Minus(), -step, p.Disabled || atMin)
			incBtn = stepper("inc", "Increase", lucide.Plus(), step, p.Disabled || atMax)
			focused = (inp.Focused() || decBtn.Focused() || incBtn.Focused()) && !p.Disabled
		})

		fc = resolveFieldChrome(t, p.Disabled, meta.state(), focused)
		box.Border(fc.BorderWidth, fc.Border)
		return box
	}

	return fieldFrame(c, t, meta, build)
}
