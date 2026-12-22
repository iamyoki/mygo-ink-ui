package data

import (
	"strconv"

	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// TagGroupProps configures optional properties for TagGroup.
type TagGroupProps struct {
	Label    string // Accessible group label (defaults to "Tags")
	ReadOnly bool   // Renders tags without remove controls
	Disabled bool   // Disables removal and dims the tags
	Tokens   *theme.Tokens
}

// TagGroup renders a focusable collection of removable tags using the Badge Tag
// visual form. Every remove control is a labeled button; Tab enters the group
// once and arrow keys move between tags while the group is focused.
func TagGroup(c *ui.Context, key string, tags *[]string, props ...TagGroupProps) ui.Element {
	var p TagGroupProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics

	a11y := p.Label
	if a11y == "" {
		a11y = "Tags"
	}

	root := ui.Row(c.Key("ink-taggroup-" + key)).
		FillWidth().
		Wrap().
		AlignItems(ui.Center).
		Gap(t.Space(1.5)).
		Role(ui.RoleGroup).
		Label(a11y).
		FocusGroup(ui.Horizontal | ui.Vertical).
		Disabled(p.Disabled).
		DimDisabled(false)

	bg := pal.SurfaceSunken
	border := pal.Border
	if pal.Dark {
		border = pal.BorderSubtle
	}
	fg := pal.Text
	if p.Disabled {
		border = pal.Divider
		fg = pal.TextMuted.Mix(pal.SurfaceSunken, 0.34)
	}

	removeAt := -1
	root.Children(func() {
		if tags == nil {
			return
		}
		for i, tag := range *tags {
			idx := i
			label := tag
			tagEl := ui.Row(c.Key("ink-taggroup-"+key+"-tag-"+strconv.Itoa(idx))).
				AlignItems(ui.Center).
				Padding(3, 7, 3, 3).
				Gap(t.Space(0.75))

			var btn ui.Element
			tagEl.Draw(func(painter *ui.Painter, r ui.Rect) {
				tagBorder := border
				if !p.Disabled && btn.Focused() {
					tagBorder = pal.Accent
				}
				if bg.A > 0 {
					painter.Fill(r, bg, 0)
				}
				painter.Stroke(r, tagBorder, 0, m.BorderThin)
			})

			tagEl.Children(func() {
				ui.Text(c, label).
					Font(t.Typography.Mono).
					FontSize(t.Typography.CaptionSize).
					FontWeight(600).
					FontFeatures("tnum").
					LetterSpacing(0.5).
					SingleLine().
					TextColor(fg)

				if p.ReadOnly {
					return
				}
				btn = ui.ButtonBase(c.Key("ink-taggroup-" + key + "-remove-" + strconv.Itoa(idx))).
					Role(ui.RoleButton).
					Label("Remove " + label).
					Disabled(p.Disabled).
					FocusRing(false).
					FocusRingColor(pal.Accent).
					Cursor(ui.CursorPointer).
					Padding(2).
					AlignItems(ui.Center).
					Justify(ui.Center)
				if p.Disabled {
					btn.Cursor(ui.CursorDefault)
				}
				hov := btn.Hovered() && !p.Disabled
				prs := btn.Pressed() && !p.Disabled
				if prs {
					btn.Translate(0, t.Motion.PressCollapse)
				}
				icColor := pal.TextMuted
				switch {
				case p.Disabled:
					icColor = fg
				case prs:
					icColor = pal.DangerPressed
				case hov:
					icColor = pal.Danger
				case btn.Focused():
					icColor = pal.Accent
				}
				btn.Children(func() {
					ui.Icon(c, lucide.X()).Size(11, 11).TextColor(icColor)
				})
				if !p.Disabled && btn.Clicked() {
					removeAt = idx
				}
			})
		}
	})

	if removeAt >= 0 && tags != nil && removeAt < len(*tags) {
		*tags = append((*tags)[:removeAt], (*tags)[removeAt+1:]...)
	}
	return root
}
