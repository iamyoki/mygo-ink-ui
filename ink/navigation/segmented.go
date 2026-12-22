package navigation

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// SegmentedProps configures optional properties for Segmented.
type SegmentedProps struct {
	Tokens *theme.Tokens
}

// Segmented renders a sharp 0px segmented control backed by MyGo's native ui.SegmentedBase.
func Segmented(c *ui.Context, selected *int, labels []string, props ...SegmentedProps) ui.Element {
	var p SegmentedProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	m := t.Metrics

	seg := ui.SegmentedBase(c, selected, len(labels))
	track := seg.Track.
		Background(pal.SurfaceSunken).
		Border(m.BorderDefault, pal.Border).
		AlignItems(ui.Stretch)

	track.Children(func() {
		for i, lbl := range labels {
			active := selected != nil && i == *selected
			var leftBorder float32
			if i > 0 {
				leftBorder = m.BorderDefault
			}
			item := seg.Segment(i).
				Padding(6, 14).
				AlignItems(ui.Center).
				Justify(ui.Center).
				Cursor(ui.CursorPointer).
				BorderWidth(0, 0, 0, leftBorder).
				BorderColor(pal.Border).
				FocusRingColor(pal.Accent)

			if active {
				item.Background(pal.Inverse)
			} else if item.Hovered() {
				item.Background(pal.SurfaceHover)
			}

			fg := pal.TextMuted
			fw := 500
			if active {
				fg = pal.InverseText
				fw = 600
			} else if item.Hovered() {
				fg = pal.Text
			}
			item.Children(func() {
				ui.Text(c, lbl).
					Font(t.Typography.Sans).
					FontSize(t.Typography.ControlSize).
					FontWeight(fw).
					TextColor(fg).
					SingleLine()
			})
		}
	})

	return track
}
