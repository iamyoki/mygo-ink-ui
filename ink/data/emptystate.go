package data

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"

	"github.com/egoist/mygo/ui"
)

// EmptyStateProps configures optional properties for EmptyState.
type EmptyStateProps struct {
	Icon        *ui.SVG
	Title       string
	Description string
	ActionLabel string
	OnAction    func()
	Compact     bool
	Tokens      *theme.Tokens
}

// EmptyState creates a centered empty-state block for lists, tables, and overlays.
func EmptyState(c *ui.Context, props ...EmptyStateProps) ui.Element {
	var p EmptyStateProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics

	label := p.Title
	if label == "" {
		label = p.Description
	}
	if label == "" {
		label = "Empty state"
	}

	iconSize := float32(36)
	titleSize := t.Typography.SectionSize
	descSize := t.Typography.BodySize
	descLine := float32(1.55)
	descMax := float32(360)
	gap := t.Space(2.5)

	el := ui.Column(c).
		FillWidth().
		Role(ui.RoleGroup).
		Label(label).
		AlignItems(ui.Center).
		Justify(ui.Center)
	if p.Compact {
		iconSize = 20
		titleSize = t.Typography.BodySize
		descSize = t.Typography.CaptionSize
		descLine = 1.45
		descMax = 240
		gap = t.Space(1.5)
		el.Padding(t.Space(4)).Gap(gap)
	} else {
		el.Background(pal.Surface).
			Border(m.BorderDefault, pal.Border).
			Padding(t.Space(8), t.Space(6)).
			Gap(gap)
		chrome.ApplyDarkInnerRim(el, t, m.BorderDefault)
	}
	if p.Description != "" {
		el.Description(p.Description)
	}
	el.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).Size(iconSize, iconSize).TextColor(pal.TextMuted)
		}
		if p.Title != "" {
			ui.Text(c, p.Title).
				Font(t.Typography.Sans).
				FontSize(titleSize).
				FontWeight(600).
				TextColor(pal.Text).
				TextAlign(ui.Center)
		}
		if p.Description != "" {
			ui.Text(c, p.Description).
				Font(t.Typography.Sans).
				FontSize(descSize).
				LineHeight(descLine).
				TextColor(pal.TextMuted).
				TextAlign(ui.Center).
				MaxWidth(descMax)
		}
		if p.ActionLabel != "" {
			btn := actions.Button(c.Key("empty-state-action"), p.ActionLabel, actions.ButtonProps{
				Variant: actions.Primary,
				Compact: p.Compact,
				Tokens:  &t,
			})
			btn.Margin(t.Space(1), 0, 0, 0)
			if btn.Clicked() && p.OnAction != nil {
				p.OnAction()
			}
		}
	})

	return el
}
