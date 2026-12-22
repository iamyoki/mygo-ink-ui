package feedback

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// SkeletonProps configures optional properties for Skeleton.
type SkeletonProps struct {
	Width  float32 // Placeholder width in DIPs; FillWidth when <= 0.
	Height float32 // Line height in DIPs; t.Space(3) when <= 0.
	Lines  int     // Number of stacked lines; 1 when <= 0.
	Label  string  // Accessible status label; "Loading" when empty.
	Tokens *theme.Tokens
}

// Skeleton creates a static sharp 0px loading placeholder returning its native ui.Element.
func Skeleton(c *ui.Context, props ...SkeletonProps) ui.Element {
	var p SkeletonProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette

	height := p.Height
	if height <= 0 {
		height = t.Space(3)
	}
	lines := p.Lines
	if lines <= 0 {
		lines = 1
	}
	label := p.Label
	if label == "" {
		label = "Loading"
	}

	block := func(hidden bool) ui.Element {
		b := ui.Box(c).
			Height(height).
			Background(pal.SurfaceSunken).
			Border(t.Metrics.BorderDefault, pal.BorderSubtle)
		if p.Width > 0 {
			b.Width(p.Width)
		} else {
			b.FillWidth()
		}
		if hidden {
			b.AccessHidden(true)
		}
		return b
	}

	if lines == 1 {
		return block(false).Role(ui.RoleStatus).Label(label).Busy(true)
	}

	root := ui.Column(c).
		Gap(t.Space(2)).
		Role(ui.RoleStatus).
		Label(label).
		Busy(true)
	if p.Width > 0 {
		root.Width(p.Width)
	} else {
		root.FillWidth()
	}
	return root.Children(func() {
		for i := 0; i < lines; i++ {
			block(true)
		}
	})
}
