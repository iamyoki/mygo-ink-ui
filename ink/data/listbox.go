package data

import (
	"strconv"

	"github.com/iamyoki/mygo-ink-ui/internal/chrome"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// ListBoxOption defines one selectable row in a ListBox.
type ListBoxOption struct {
	Value       string
	Label       string
	Description string
	Icon        *ui.SVG
	Disabled    bool
}

// ListBoxProps configures optional properties for ListBox.
type ListBoxProps struct {
	// Label is the accessible name of the list box (default "ListBox").
	Label string
	// Multiple enables multi-selection (toggling chosen values) and uses Values.
	Multiple bool
	// Value is the caller-owned single selection. Empty or unmatched means none.
	// When nil, ListBox keeps its single selection internally.
	Value *string
	// Values is the caller-owned multi selection. Used when Multiple is true.
	// When nil, ListBox keeps its multi selection internally.
	Values *[]string
	// Height is the maximum visible height before the list scrolls (default 240).
	Height float32
	// Empty builds custom empty-state content when options is empty,
	// for example by composing EmptyState.
	Empty func()
	// EmptyText is the fallback empty-state caption (default "暂无选项").
	EmptyText string
	// OnChange is called with the current chosen values after user interaction.
	OnChange func(values []string)
	Tokens   *theme.Tokens
}

const (
	listBoxDotSize         float32 = 5
	defaultListBoxHeight   float32 = 240
	defaultListBoxEmptyTxt         = "暂无选项"
)

// ListBox creates a sharp 0px selectable list on a sunken tray. Single and multi
// selection rows lift to a borderless Surface plate marked by a 5px cobalt square
// dot; keyboard navigation moves focus through enabled options with arrow keys,
// Home and End, while Space and Enter activate the focused option.
func ListBox(c *ui.Context, key string, options []ListBoxOption, props ...ListBoxProps) ui.Element {
	var p ListBoxProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics

	a11y := p.Label
	if a11y == "" {
		a11y = "ListBox"
	}

	root := ui.Column(c.Key("ink-listbox-"+key)).
		FillWidth().
		Padding(t.Space(1)).
		Background(pal.SurfaceSunken).
		Border(m.BorderDefault, pal.Border).
		Role(ui.RoleListBox).
		Label(a11y).
		FocusGroup(ui.Vertical)
	if p.Multiple {
		root.Multiselectable(true)
	}
	chrome.ApplyDarkInnerRim(root, t, m.BorderDefault)

	selected := ui.Local(root, "selection", func() []string { return nil })
	prevFocus := ui.Local(root, "focus-row", func() int { return -1 })

	// Sync caller-owned selection into the internal set when it changed externally.
	var ext []string
	hasExt := false
	if p.Multiple {
		if p.Values != nil {
			ext = append([]string(nil), (*p.Values)...)
			hasExt = true
		}
	} else if p.Value != nil {
		hasExt = true
		if *p.Value != "" {
			ext = []string{*p.Value}
		}
	}
	if hasExt && !listBoxSameSet(*selected, ext) {
		*selected = ext
	}

	writeBack := func() {
		ordered := listBoxOrdered(options, *selected)
		*selected = ordered
		if p.Multiple {
			if p.Values != nil {
				*p.Values = append([]string(nil), ordered...)
			}
		} else if p.Value != nil {
			if len(ordered) > 0 {
				*p.Value = ordered[0]
			} else {
				*p.Value = ""
			}
		}
	}

	h := p.Height
	if h <= 0 {
		h = defaultListBoxHeight
	}
	prev := *prevFocus
	focusedNow := -1
	changed := false

	root.Children(func() {
		if len(options) == 0 {
			if p.Empty != nil {
				p.Empty()
				return
			}
			emptyText := p.EmptyText
			if emptyText == "" {
				emptyText = defaultListBoxEmptyTxt
			}
			ui.Column(c).
				FillWidth().
				Padding(t.Space(4)).
				AlignItems(ui.Center).
				Justify(ui.Center).
				Gap(t.Space(1.5)).
				Children(func() {
					ui.Icon(c, lucide.Inbox()).Size(20, 20).TextColor(pal.TextMuted)
					ui.Text(c, emptyText).
						Font(t.Typography.Sans).
						FontSize(t.Typography.CaptionSize).
						TextColor(pal.TextMuted)
				})
			return
		}

		scroll := ui.Scroll(c).FillWidth().MaxHeight(h)
		scroll.Children(func() {
			ui.Column(c).FillWidth().Shrink(0).Gap(t.Space(0.5)).Children(func() {
				for i, opt := range options {
					o := opt
					label := o.Label
					if label == "" {
						label = o.Value
					}
					cursor := ui.CursorPointer
					if o.Disabled {
						cursor = ui.CursorDefault
					}

					row := ui.ButtonBase(c.Key("ink-listbox-"+key+"-row-"+strconv.Itoa(i))).
						Role(ui.RoleOption).
						Label(label).
						Disabled(o.Disabled).
						FillWidth().
						Shrink(0).
						Gap(t.Space(2)).
						Padding(t.Space(2), t.Space(2.5)).
						AlignItems(ui.Center).
						Justify(ui.Start).
						Cursor(cursor).
						FocusRingColor(pal.Accent).
						FocusRingOffset(-2)

					clicked := !o.Disabled && row.Clicked()
					if clicked {
						if p.Multiple {
							if listBoxHas(*selected, o.Value) {
								next := make([]string, 0, len(*selected))
								for _, v := range *selected {
									if v != o.Value {
										next = append(next, v)
									}
								}
								*selected = next
							} else {
								*selected = append(*selected, o.Value)
							}
						} else {
							*selected = []string{o.Value}
						}
						writeBack()
						changed = true
					}

					if row.Focused() {
						focusedNow = i
						// Single selection follows keyboard focus moves inside the list.
						if !p.Multiple && row.FocusVisible() && prev >= 0 && prev != i && !listBoxHas(*selected, o.Value) {
							*selected = []string{o.Value}
							writeBack()
							changed = true
						}
					}

					isSelected := listBoxHas(*selected, o.Value)
					row.Checked(isSelected)

					row.Draw(func(painter *ui.Painter, r ui.Rect) {
						if o.Disabled {
							return
						}
						switch {
						case isSelected:
							painter.Fill(r, pal.Surface, 0)
						case row.Pressed():
							painter.Fill(r, pal.SurfacePressed.Mix(pal.Border, 0.10), 0)
						case row.Hovered():
							painter.Fill(r, pal.SurfaceHover, 0)
						}
					})

					row.Children(func() {
						disabledInk := listBoxDisabledInk(pal)
						dotColor := pal.Accent
						if o.Disabled {
							dotColor = disabledInk
						}
						ui.Box(c).Size(listBoxDotSize, listBoxDotSize).Shrink(0).Draw(func(painter *ui.Painter, r ui.Rect) {
							if isSelected {
								painter.Fill(r, dotColor, 0)
							}
						})

						iconColor := pal.TextMuted
						switch {
						case o.Disabled:
							iconColor = disabledInk
						case isSelected:
							iconColor = pal.Accent
						case row.Hovered():
							iconColor = pal.Text
						}
						if o.Icon != nil {
							ui.Icon(c, o.Icon).Size(16, 16).TextColor(iconColor)
						}

						labelColor := pal.Text
						descColor := pal.TextMuted
						weight := 500
						if o.Disabled {
							labelColor = disabledInk
							descColor = disabledInk
						} else if isSelected {
							weight = 600
						}

						if o.Description != "" {
							ui.Column(c).
								Grow(1).
								MinWidth(0).
								Gap(t.Space(0.5)).
								AlignItems(ui.Start).
								Children(func() {
									ui.Text(c, label).
										Font(t.Typography.Sans).
										FontSize(t.Typography.BodySize).
										FontWeight(weight).
										TextColor(labelColor).
										SingleLine().
										FillWidth().
										MinWidth(0)
									ui.Text(c, o.Description).
										Font(t.Typography.Sans).
										FontSize(t.Typography.CaptionSize).
										TextColor(descColor).
										FillWidth().
										MinWidth(0)
								})
						} else {
							ui.Text(c, label).
								Font(t.Typography.Sans).
								FontSize(t.Typography.BodySize).
								FontWeight(weight).
								TextColor(labelColor).
								SingleLine().
								Grow(1).
								MinWidth(0)
						}
					})
				}
			})
		})
	})

	if focusedNow >= 0 {
		*prevFocus = focusedNow
	} else {
		*prevFocus = -1
	}
	if changed {
		if p.OnChange != nil {
			p.OnChange(append([]string(nil), (*selected)...))
		}
		c.Invalidate()
	}

	return root
}

func listBoxDisabledInk(pal theme.Palette) ui.Color {
	return pal.TextMuted.Mix(pal.SurfaceSunken, 0.35)
}

func listBoxHas(values []string, v string) bool {
	for _, s := range values {
		if s == v {
			return true
		}
	}
	return false
}

func listBoxSameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	counts := make(map[string]int, len(a))
	for _, v := range a {
		counts[v]++
	}
	for _, v := range b {
		counts[v]--
		if counts[v] < 0 {
			return false
		}
	}
	return true
}

func listBoxOrdered(options []ListBoxOption, values []string) []string {
	out := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, o := range options {
		if seen[o.Value] || !listBoxHas(values, o.Value) {
			continue
		}
		seen[o.Value] = true
		out = append(out, o.Value)
	}
	return out
}
