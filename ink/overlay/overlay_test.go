package overlay

import (
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestModalAndDrawerClose(t *testing.T) {
	tok := theme.LightPaper()
	openModal := true
	openDrawer := false

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Children(func() {
			Modal(c, &openModal).Title("Confirm").ShowClose().Children(func() {
				ui.Text(c, "Body")
			})
			Drawer(c, &openDrawer).Title("Inspector").Children(func() {
				ui.Text(c, "Side")
			})
		})
	}, 640, 480)
	tt.Frame()

	if err := tt.Click("Close dialog"); err != nil {
		t.Fatalf("close modal: %v", err)
	}
	if openModal {
		t.Fatal("expected modal to close")
	}

	openDrawer = true
	tt.Frame()
	if err := tt.Click("Close drawer"); err != nil {
		t.Fatalf("close drawer: %v", err)
	}
	if openDrawer {
		t.Fatal("expected drawer to close")
	}
}
