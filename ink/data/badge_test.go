package data

import (
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"
)

func TestBadgeTagUsesStructuralBorderInBothThemes(t *testing.T) {
	for _, tc := range []struct {
		name string
		tok  theme.Tokens
	}{
		{"light", theme.LightPaper()},
		{"dark", theme.DarkCarbon()},
	} {
		chrome := resolveBadgeTagChrome(tc.tok)
		if chrome.Border != tc.tok.Palette.Border {
			t.Errorf("%s: BadgeTag border = %v, want pal.Border %v", tc.name, chrome.Border, tc.tok.Palette.Border)
		}
		if chrome.BorderWidth != tc.tok.Metrics.BorderDefault {
			t.Errorf("%s: BadgeTag border width = %v, want BorderDefault %v", tc.name, chrome.BorderWidth, tc.tok.Metrics.BorderDefault)
		}
	}
}
