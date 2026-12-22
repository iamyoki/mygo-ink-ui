package overlay

import (
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestModalAndDrawerDismissModes(t *testing.T) {
	tok := theme.LightPaper()
	openModal := true
	openDrawer := false

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Children(func() {
			Modal(c, &openModal, func() {
				ui.Text(c, "Body")
			}, ModalProps{Title: "Confirm", ShowClose: true})
			Drawer(c, &openDrawer, func() {
				ui.Text(c, "Side")
			}, DrawerProps{Title: "Inspector"})
		})
	}, 640, 480)
	tt.Frame()

	// Close button dismiss.
	if err := tt.Click("Close dialog"); err != nil {
		t.Fatalf("close modal: %v", err)
	}
	if openModal {
		t.Fatal("expected modal close button to close")
	}

	// Escape key dismiss.
	openModal = true
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if openModal {
		t.Fatal("expected Escape to close modal")
	}

	// Backdrop scrim click dismiss (top-left corner outside centered 480px modal).
	openModal = true
	tt.Frame()
	tt.ClickAt(10, 10)
	if openModal {
		t.Fatal("expected scrim click to close modal")
	}

	// Drawer close button + Escape + scrim click.
	openDrawer = true
	tt.Frame()
	if err := tt.Click("Close drawer"); err != nil {
		t.Fatalf("close drawer: %v", err)
	}
	if openDrawer {
		t.Fatal("expected drawer close button to close")
	}

	openDrawer = true
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if openDrawer {
		t.Fatal("expected Escape to close drawer")
	}

	openDrawer = true
	tt.Frame()
	tt.ClickAt(20, 20)
	if openDrawer {
		t.Fatal("expected scrim click to close right-docked drawer")
	}
}

func TestMenuPopoverAndTooltipCard(t *testing.T) {
	tok := theme.LightPaper()
	menuOpen := false
	popOpen := false
	copied := false
	popAck := false

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Row(c).Fill().Padding(16).Gap(12).Children(func() {
			Menu(c, &menuOpen, "Actions", []MenuItem{
				{Label: "Duplicate", Shortcut: "⌘D", OnClick: func() { copied = true }},
				{Separator: true},
				{Label: "Delete", Danger: true},
			})
			anchor := actionsBtn(c, "Info", func() { popOpen = !popOpen })
			Popover(c, anchor, &popOpen, func() {
				ui.Text(c, "Popover content")
				actionsBtn(c, "Ack", func() {
					popAck = true
					popOpen = false
				})
			})
			TooltipCard(c, "⌘K")
		})
	}, 480, 260)
	tt.Frame()

	// Menu open + click item.
	if err := tt.Click("Actions"); err != nil {
		t.Fatalf("open menu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Duplicate"); err != nil {
		t.Fatalf("click Duplicate: %v", err)
	}
	if !copied {
		t.Fatal("expected Duplicate callback to fire")
	}

	// Popover open + click button inside floating popup.
	if err := tt.Click("Info"); err != nil {
		t.Fatalf("open popover: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Ack"); err != nil {
		t.Fatalf("click Ack inside open popover: %v", err)
	}
	if !popAck || popOpen {
		t.Fatalf("expected popover Ack to fire and close (popAck=%v popOpen=%v)", popAck, popOpen)
	}
}

func actionsBtn(c *ui.Context, lbl string, onClick func()) ui.Element {
	el := ui.ButtonBase(c).Label(lbl).Padding(6, 12).Children(func() { ui.Text(c, lbl) })
	if el.Clicked() && onClick != nil {
		onClick()
	}
	return el
}
