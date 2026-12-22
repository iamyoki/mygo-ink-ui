package forms

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// CheckboxOption describes one option inside a CheckboxGroup.
type CheckboxOption struct {
	Value    string
	Label    string
	Disabled bool
}

// CheckboxGroupProps configures optional properties for CheckboxGroup.
type CheckboxGroupProps struct {
	Label       string
	Horizontal  bool
	Disabled    bool
	State       ValidationState
	Width       float32
	Description string
	Error       string
	Tokens      *theme.Tokens
}

// CheckboxGroup renders a sharp 0px multi-select group of Checkbox options bound
// to *selected. Group-level Disabled propagates to every option, and Form Frame
// metadata renders Description and Error below the group.
func CheckboxGroup(c *ui.Context, selected *[]string, options []CheckboxOption, props ...CheckboxGroupProps) ui.Element {
	var p CheckboxGroupProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	meta := fieldMeta{Description: p.Description, Error: p.Error, State: p.State, Width: p.Width}

	build := func() ui.Element {
		var group ui.Element
		if p.Horizontal {
			group = ui.Row(c).Role(ui.RoleGroup).Gap(t.Space(4)).Wrap().AlignItems(ui.Center)
		} else {
			group = ui.Column(c).Role(ui.RoleGroup).Gap(t.Space(2))
		}
		a11y := resolveA11yLabel(p.Label, "", "CheckboxGroup")
		group.Label(a11y)
		meta.applyAccessibility(group)
		if p.Width > 0 {
			group.Width(p.Width)
		} else if meta.hasMessages() {
			group.FillWidth()
		}

		state := meta.state()
		group.Children(func() {
			for _, opt := range options {
				o := opt
				dis := p.Disabled || o.Disabled
				on := false
				if selected != nil {
					for _, v := range *selected {
						if v == o.Value {
							on = true
							break
						}
					}
				}
				wasOn := on
				checkboxControl(c.Key("ink-checkboxgroup-"+o.Value), t, o.Label, &on, dis, state)
				if selected != nil && on != wasOn {
					if on {
						*selected = append(*selected, o.Value)
					} else {
						*selected = removeSelectedValue(*selected, o.Value)
					}
				}
			}
		})
		return group
	}

	return fieldFrame(c, t, meta, build)
}

func removeSelectedValue(values []string, target string) []string {
	out := values[:0]
	for _, v := range values {
		if v != target {
			out = append(out, v)
		}
	}
	return out
}
