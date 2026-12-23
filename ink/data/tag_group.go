package data

import (
	"strconv"

	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"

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
// once and arrow keys move between tags while the group is focused. Read-only
// tags are themselves focusable with the same accent border focus cue.
func TagGroup(c *ui.Context, key string, tags *[]string, props ...TagGroupProps) ui.Element {
	var p TagGroupProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette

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

	chromeStyle := resolveBadgeTagChrome(t)
	bg := chromeStyle.Bg
	border := chromeStyle.Border
	bw := chromeStyle.BorderWidth
	fg := chromeStyle.Fg
	if p.Disabled {
		border = pal.Divider
		fg = chrome.DisabledInk(pal)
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
				Padding(t.Space(1), 2, t.Space(1), t.Space(1)).
				Gap(t.Space(1))
			if p.ReadOnly && !p.Disabled {
				// Read-only tags have no trailing remove control, so keep the
				// label padding symmetric.
				tagEl.Padding(t.Space(1))
			}
			if p.ReadOnly && !p.Disabled {
				// Read-only tags are the focusable items in the FocusGroup so
				// the collection remains keyboard reachable and arrow-navigable.
				tagEl.Focusable().
					Role(ui.RoleListItem).
					Label(label).
					FocusRing(false)
			}

			var btn ui.Element
			tagEl.Draw(func(painter *ui.Painter, r ui.Rect) {
				focused := tagEl.Focused()
				if !p.ReadOnly {
					focused = btn.Focused()
				}
				tagBorder := border
				if !p.Disabled && focused {
					tagBorder = pal.Accent
				}
				if bg.A > 0 {
					painter.Fill(r, bg, 0)
				}
				painter.Stroke(r, tagBorder, 0, bw)
				if pal.Dark && !p.Disabled && tagBorder == pal.Border {
					inner := ui.Rect{X: r.X + bw, Y: r.Y + bw, W: max(0, r.W-bw*2), H: max(0, r.H-bw*2)}
					painter.Stroke(inner, pal.BorderSubtle, 0, 1)
				}
			})

			tagEl.Children(func() {
				applyBadgeTagText(ui.Text(c, label), t, fg)

				if p.ReadOnly {
					return
				}
				btn = ui.ButtonBase(c.Key("ink-taggroup-"+key+"-remove-"+strconv.Itoa(idx))).
					Role(ui.RoleButton).
					Label("Remove "+label).
					Disabled(p.Disabled).
					// The parent tag border is the focus cue; suppress the nested
					// native ring around the small remove button so no outlined box
					// appears inside the tag.
					FocusRing(false).
					Cursor(ui.CursorPointer).
					Size(24, 24).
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
					ui.Icon(c, lucide.X()).Size(12, 12).TextColor(icColor)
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
