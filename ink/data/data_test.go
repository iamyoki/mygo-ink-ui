package data

import (
	"bytes"
	"testing"
	"time"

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

func TestProgressScanSchedulesFrames(t *testing.T) {
	tok := theme.LightPaper()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		Progress(c, 0.85, ProgressProps{Label: "Scanning", ShowPercent: true, ShowTicks: true, Scan: true})
	}, 360, 100)
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(500 * time.Millisecond)
	after := tt.Image().Pix
	if bytes.Equal(before, after) {
		t.Fatal("expected animated Progress(Scan: true) to move scan beam pixels after Advance(500ms)")
	}
}

func TestCardBadgeDividerSurfaceAndBanner(t *testing.T) {
	tok := theme.LightPaper()
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		Surface(c, func() {
			ui.Column(c).Fill().Padding(16).Gap(10).Children(func() {
				Card(c, func() {
					ui.Row(c).Gap(8).Children(func() {
						Badge(c, "TAG")
						Badge(c, "PROOFED", BadgeProps{Variant: BadgeStamp})
					})
				}, CardProps{IndexLabel: "DOC-01", Selected: true})
				Card(c, func() { ui.Text(c, "Sunken") }, CardProps{Variant: CardSunken, IndexLabel: "SUNK"})
				Card(c, func() { ui.Text(c, "Accent") }, CardProps{Variant: CardAccent, IndexLabel: "ACC"})
				Divider(c, DividerProps{Style: DividerPerforated, Label: "END"})
				DisplayBanner(c, "BANNER", DisplayBannerProps{
					Subtitle: "Sub",
					Action:   "GO",
					OnAction: func() { clicks++ },
				})
			})
		})
	}, 520, 480)
	tt.Frame()

	if err := tt.Click("GO"); err != nil {
		t.Fatalf("click banner action GO: %v", err)
	}
	if clicks != 1 {
		t.Fatalf("expected banner action clicks=1, got %d", clicks)
	}
}
