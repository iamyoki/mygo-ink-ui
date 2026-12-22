package navigation

import (
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestSegmentedSelect(t *testing.T) {
	tok := theme.LightPaper()
	sel := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		Segmented(c, &sel, []string{"Day", "Week", "Month"})
	}, 360, 100)
	tt.Frame()

	if err := tt.Click("Week"); err != nil {
		t.Fatalf("click Week: %v", err)
	}
	if sel != 1 {
		t.Fatalf("expected sel=1, got %d", sel)
	}
}

func TestTabsSwitch(t *testing.T) {
	tok := theme.LightPaper()
	sel := 0
	items := []TabItem{
		{Label: "Overview", Code: "01"},
		{Label: "Tokens", Code: "02"},
		{Label: "Motion", Code: "03"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		Tabs(c, items, &sel)
	}, 420, 100)
	tt.Frame()

	if err := tt.Click("Tokens"); err != nil {
		t.Fatalf("click Tokens tab: %v", err)
	}
	if sel != 1 {
		t.Fatalf("expected tab index=1, got %d", sel)
	}
}
