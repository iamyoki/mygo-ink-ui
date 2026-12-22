package theme

import "github.com/egoist/mygo/ui"

// FromUI derives matching Tokens for a ui.Context by checking the active theme polarity.
// Apps that pass Tokens explicitly to components should prefer that directly so custom
// GrainOpacity and Motion settings are preserved.
func FromUI(c *ui.Context) Tokens {
	if c.Theme().Dark {
		return DarkCarbon()
	}
	return LightPaper()
}

// Resolve returns *override when non-nil, otherwise derives Tokens from c.
func Resolve(c *ui.Context, override *Tokens) Tokens {
	if override != nil {
		return *override
	}
	return FromUI(c)
}

// Apply installs t into the window's active MyGo ui.Theme.
func Apply(c *ui.Context, t Tokens) {
	ut := t.ToUITheme()
	c.SetTheme(&ut)
}

// Scoped applies tokens only to the subtree built inside fn via ui.Themed.
func Scoped(c *ui.Context, t Tokens, fn func()) ui.Element {
	ut := t.ToUITheme()
	return ui.Themed(c, &ut).Children(fn)
}
