package data

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// SurfaceProps configures optional properties for Surface.
type SurfaceProps struct {
	// Grain optionally overrides the global paper grain toggle.
	// When nil, Surface follows the active theme's GrainOpacity (enabled by default).
	Grain *bool
	// Opacity optionally overrides the grain opacity when enabled (0 uses token default).
	Opacity float32
	// Background optionally overrides the base fill color (defaults to pal.Background).
	Background *ui.Color
	// Tokens optionally supplies explicit design tokens.
	Tokens *theme.Tokens
}

// Surface is the paper-textured root/section background container for mygo-ink.
// Paper grain is enabled by default via the active theme's GrainOpacity.
func Surface(c *ui.Context, fn func(), props ...SurfaceProps) ui.Element {
	var p SurfaceProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette

	bg := pal.Background
	if p.Background != nil {
		bg = *p.Background
	}

	grainOp := t.GrainOpacity
	if p.Opacity > 0 {
		grainOp = p.Opacity
	}
	showGrain := grainOp > 0.001
	if p.Grain != nil {
		showGrain = *p.Grain && grainOp > 0.001
	}

	el := ui.Column(c).Background(bg)
	if showGrain {
		el.DrawOver(func(painter *ui.Painter, r ui.Rect) {
			vfx.DrawPaperGrain(painter, r, pal.Dark, grainOp)
		})
	}
	if fn != nil {
		el.Children(fn)
	}
	return el
}
