package data

import (
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestAccordionToggle(t *testing.T) {
	tok := theme.LightPaper()
	openA, openB := false, true
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		Accordion(c, []AccordionItem{
			{Title: "Section A", Open: &openA, Body: func() { ui.Text(c, "Body A") }},
			{Title: "Section B", Open: &openB, Body: func() { ui.Text(c, "Body B") }},
		})
	}, 400, 260)
	tt.Frame()

	if err := tt.Click("Section A"); err != nil {
		t.Fatalf("click Section A: %v", err)
	}
	if !openA {
		t.Fatal("expected Section A to open")
	}
}
